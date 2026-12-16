package runtime

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	"golang.org/x/sys/unix"
)

const (
	defaultRunTimeout = 60 * time.Second
	maxRunTimeout     = 10 * time.Minute
	defaultMaxOutput  = 1 << 20 // 1 MiB per stream
	maxAllowedOutput  = 8 << 20 // 8 MiB hard ceiling
)

// SandboxProvider optionally overrides network-denied sandbox detection for hermetic tests.
// In production this is always nil (fail-closed bwrap / unshare detection).
type SandboxProvider interface {
	WrapNetworkDeny(spec SandboxSpec) (string, []string, error)
}

// SandboxSpec describes the mounts and command to run inside a network-denied sandbox.
type SandboxSpec struct {
	Exe           string
	Args          []string
	ScratchDir    string
	ReadOnlyPaths []string
	WritablePaths []string
}

// RunOptions configures catalog run execution.
type RunOptions struct {
	CatalogRoot     string
	CatalogRevision string
	Profile         string
	HostsPath       string
	Cwd             string
	Operation       string
	Args            []string
	Timeout         time.Duration
	BwrapBin        string          // optional override for bwrap binary path (testing)
	Sandbox         SandboxProvider // nil in production; fail-closed real bwrap/unshare
}

// RunResult captures bounded execution output and child exit status.
type RunResult struct {
	ID         string `json:"id"`
	Operation  string `json:"operation"`
	Readiness  string `json:"readiness"`
	ExitCode   int    `json:"exit_code"`
	TimedOut   bool   `json:"timed_out"`
	Truncated  bool   `json:"truncated"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	Sandboxed  bool   `json:"sandboxed"`
	NetworkPol string `json:"network"`
}

// Run executes a reviewed catalog operation with strict allowlisted argv validation,
// host capability binding checks, credential scrubbing, isolated scratch space,
// bounded timeout/output, and fail-closed network-denied sandboxing by default.
func Run(rec schema.Record, opts RunOptions) (RunResult, error) {
	if rec.Runtime.Kind == "" || rec.Runtime.Kind == "none" {
		return RunResult{}, fail(ErrInstructionsOnly, "instructions-only", fmt.Sprintf("package %q has no executable runtime", rec.ID), nil)
	}

	// 1. Check disabled deploy/publish/upload/plugin-install helpers FIRST, even before checking host/bindings.
	manifestArgv, hasOp := rec.Runtime.Commands[opts.Operation]
	if disabled, reason := IsDisabledHelper(opts.Operation, manifestArgv); disabled {
		return RunResult{}, fail(ErrPolicy, "blocked", reason, nil)
	}
	if !hasOp {
		return RunResult{}, fail(ErrNotFound, "not-found", fmt.Sprintf("operation %q is not defined for package %q", opts.Operation, rec.ID), nil)
	}

	// 2. Resolve host profile from hosts.json.
	role, profile, hasProfile, err := resolveOptionalProfile(opts.HostsPath, opts.Profile)
	if err != nil {
		return RunResult{}, err
	}
	if len(rec.Runtime.Hosts) > 0 {
		if role == "" || !slices.Contains(rec.Runtime.Hosts, role) {
			return RunResult{}, fail(ErrWrongHost, "wrong-host", fmt.Sprintf("package %q requires host in %v (current: %q)", rec.ID, rec.Runtime.Hosts, role), nil)
		}
	}

	// 3. Enforce effects=confirm fail-closed (a CLI flag can never authorize portal changes/deploys/paid jobs).
	if rec.Effects == "confirm" {
		return RunResult{}, fail(ErrPolicy, "blocked", fmt.Sprintf("package %q operation %q has effects=confirm and cannot be authorized by CLI flags", rec.ID, opts.Operation), nil)
	}

	// 4. Require a reviewed local OperationPolicy (missing policy disables execution fail-closed).
	pol, ok := ResolveOperationPolicy(profile, opts.CatalogRevision, rec.ID, opts.Operation)
	if !ok {
		return RunResult{}, fail(ErrPolicy, "blocked", fmt.Sprintf("missing reviewed operation policy for %s:%s", rec.ID, opts.Operation), nil)
	}

	// 5. Validate caller args & resolve caller-relative input paths BEFORE changing directory.
	cwd := opts.Cwd
	if cwd == "" {
		cwd, err = os.Getwd()
		if err != nil {
			return RunResult{}, fail(ErrUnavailable, "unavailable", "determine working directory", err)
		}
	}
	validated, err := ValidateCallerArgs(pol, rec.Manifest, cwd, opts.Args)
	if err != nil {
		return RunResult{}, err
	}

	// 6. Resolve execution target, bindings, and readiness.
	var (
		execBin        string
		execArgs       []string
		roots          PackageRoots
		envDir         string
		extraRO        []string
		serializeLock  string
		maxRuntimeSec  = pol.MaxRuntimeSec
		maxOutputBytes = pol.MaxOutputBytes
	)

	if rec.Runtime.Kind == "tool" {
		if !hasProfile {
			return RunResult{}, fail(ErrNeedsBinding, "needs-binding", fmt.Sprintf("package %q requires host tool binding in hosts.json", rec.ID), nil)
		}
		b, found := profile.LookupBinding(rec.ID, opts.Operation, manifestArgv[0])
		if !found {
			return RunResult{}, fail(ErrNeedsBinding, "needs-binding", fmt.Sprintf("missing host capability binding for %s:%s (%s)", rec.ID, opts.Operation, manifestArgv[0]), nil)
		}
		if !b.AllowsOperation(rec.ID, opts.Operation) {
			return RunResult{}, fail(ErrPolicy, "blocked", fmt.Sprintf("binding for %s does not allow operation %q", rec.ID, opts.Operation), nil)
		}
		if err := VerifyBinding(b); err != nil {
			return RunResult{}, err
		}
		if rec.Network == "explicit" && len(b.AllowedEndpoints) == 0 {
			return RunResult{}, fail(ErrPolicy, "blocked", fmt.Sprintf("network=explicit operation %s:%s requires scoped allowed_endpoints in binding", rec.ID, opts.Operation), nil)
		}
		skillDir := filepath.Join(opts.CatalogRoot, filepath.Dir(rec.Path))
		roots = PackageRoots{SkillDir: skillDir, PackageRoot: skillDir, EntryDir: skillDir}
		if rec.Source.Mode == "vendor" {
			roots.PackageRoot = filepath.Join(skillDir, "vendor")
			roots.EntryDir = filepath.Join(roots.PackageRoot, filepath.Dir(rec.Source.Entry))
		}
		expanded := expandRoots(manifestArgv, roots)
		if b.Interpreter != nil {
			execBin = b.Interpreter.Path
			execArgs = append([]string{b.Path}, expanded[1:]...)
			extraRO = append(extraRO, b.Interpreter.Path, b.Path)
		} else {
			execBin = b.Path
			execArgs = append([]string(nil), expanded[1:]...)
			extraRO = append(extraRO, b.Path)
		}
		execArgs = append(execArgs, validated.Argv...)
		serializeLock = b.SerializeLock
		if b.MaxRuntimeSec > 0 && (maxRuntimeSec == 0 || b.MaxRuntimeSec < maxRuntimeSec) {
			maxRuntimeSec = b.MaxRuntimeSec
		}
		if b.MaxOutputBytes > 0 && (maxOutputBytes == 0 || b.MaxOutputBytes < maxOutputBytes) {
			maxOutputBytes = b.MaxOutputBytes
		}
	} else {
		rr, status := FindReadiness(rec, opts.CatalogRoot, role, opts.HostsPath)
		if rr == nil || status != "ready" {
			return RunResult{}, fail(ErrNeedsPrepare, status, fmt.Sprintf("package %q is not prepared (%s); run catalog prepare %s", rec.ID, status, rec.ID), nil)
		}
		roots = PackageRoots{SkillDir: rr.SkillDir, PackageRoot: rr.PackageRoot, EntryDir: rr.EntryDir}
		envDir = rr.EnvDir
		expanded := expandRoots(manifestArgv, roots)
		target, err := resolveRuntimeTarget(rec.Runtime.Kind, expanded, roots, envDir, rr.InterpreterPath)
		if err != nil {
			return RunResult{}, err
		}
		wantSHA, pinned := rr.CommandDigests[target]
		if !pinned {
			return RunResult{}, fail(ErrIntegrity, "blocked", fmt.Sprintf("command target %q was not verified during prepare", target), nil)
		}
		gotSHA, _, err := FileSHA256(target)
		if err != nil || gotSHA != wantSHA {
			return RunResult{}, fail(ErrIntegrity, "blocked", fmt.Sprintf("prepared command %q sha256 drift detected", target), err)
		}
		switch rec.Runtime.Kind {
		case "uv", "go":
			execBin = target
			execArgs = append(append([]string(nil), expanded[1:]...), validated.Argv...)
		case "python":
			if expanded[0] == "python" || expanded[0] == "python3" {
				execBin = rr.InterpreterPath
				execArgs = append([]string{"-I", "-B", target}, expanded[2:]...)
				execArgs = append(execArgs, validated.Argv...)
				extraRO = append(extraRO, rr.InterpreterPath)
			} else {
				execBin = target
				execArgs = append(append([]string(nil), expanded[1:]...), validated.Argv...)
			}
		case "node":
			execBin = rr.InterpreterPath
			start := 1
			if expanded[0] == "node" {
				start = 2
			}
			execArgs = append([]string{target}, expanded[start:]...)
			execArgs = append(execArgs, validated.Argv...)
			extraRO = append(extraRO, rr.InterpreterPath)
		}
	}

	// Optional serialized execution lock (e.g. TeX cache for manimgl-3b1b).
	if serializeLock != "" {
		if !schema.ValidID(serializeLock) {
			return RunResult{}, fail(ErrIntegrity, "blocked", fmt.Sprintf("invalid serialize_lock %q", serializeLock), nil)
		}
		paths, err := ResolvePaths()
		if err != nil {
			return RunResult{}, fail(ErrUnavailable, "unavailable", "resolve paths for serialize lock", err)
		}
		lockDir := filepath.Join(paths.StateDir, "locks")
		if err := os.MkdirAll(lockDir, 0700); err != nil {
			return RunResult{}, fail(ErrUnavailable, "unavailable", "create lock dir", err)
		}
		lf, err := acquireFlock(filepath.Join(lockDir, serializeLock+".lock"))
		if err != nil {
			return RunResult{}, err
		}
		defer lf.Close()
	}

	// 7. Create isolated scratch workspace.
	scratchDir, err := os.MkdirTemp("", "catalog-run-*")
	if err != nil {
		return RunResult{}, fail(ErrUnavailable, "unavailable", "create isolated scratch space", err)
	}
	defer os.RemoveAll(scratchDir)
	scratchHome := filepath.Join(scratchDir, "home")
	_ = os.MkdirAll(scratchHome, 0700)

	// Ensure workspace output directories exist if effects=workspace.
	for _, outDir := range validated.WritableOut {
		if err := os.MkdirAll(outDir, 0755); err != nil {
			return RunResult{}, fail(ErrUnavailable, "unavailable", fmt.Sprintf("create output dir %s", outDir), err)
		}
	}

	// 8. Enforce network-denied sandbox by default (network == "deny").
	finalBin := execBin
	finalArgs := execArgs
	sandboxed := false
	if rec.Network == "deny" {
		roPaths := dedupPaths(append([]string{roots.SkillDir, roots.PackageRoot, roots.EntryDir, envDir}, append(extraRO, validated.ReadOnlyIn...)...))
		spec := SandboxSpec{
			Exe:           execBin,
			Args:          execArgs,
			ScratchDir:    scratchDir,
			ReadOnlyPaths: roPaths,
			WritablePaths: dedupPaths(validated.WritableOut),
		}
		if opts.Sandbox != nil {
			finalBin, finalArgs, err = opts.Sandbox.WrapNetworkDeny(spec)
		} else {
			finalBin, finalArgs, err = wrapLinuxNetworkDeny(opts.BwrapBin, spec)
		}
		if err != nil {
			return RunResult{}, fail(ErrUnavailable, "blocked", "network-denied sandbox unavailable", err)
		}
		sandboxed = true
	}

	// 9. Determine bounded timeout and output cap.
	timeout := opts.Timeout
	if timeout <= 0 {
		if maxRuntimeSec > 0 {
			timeout = time.Duration(maxRuntimeSec) * time.Second
		} else {
			timeout = defaultRunTimeout
		}
	}
	if timeout > maxRunTimeout {
		timeout = maxRunTimeout
	}
	if maxOutputBytes <= 0 {
		maxOutputBytes = defaultMaxOutput
	}
	if maxOutputBytes > maxAllowedOutput {
		maxOutputBytes = maxAllowedOutput
	}

	// 10. Construct scrubbed environment with explicit root variables and restricted PATH.
	pathVal := "/usr/bin:/bin"
	if envDir != "" {
		pathVal = filepath.Join(envDir, "bin") + ":" + pathVal
	}
	env := []string{
		"PATH=" + pathVal,
		"HOME=" + scratchHome,
		"TMPDIR=" + scratchDir,
		"XDG_CACHE_HOME=" + filepath.Join(scratchDir, "cache"),
		"XDG_CONFIG_HOME=" + filepath.Join(scratchDir, "config"),
		"XDG_STATE_HOME=" + filepath.Join(scratchDir, "state"),
		"SKILL_DIR=" + roots.SkillDir,
		"PACKAGE_ROOT=" + roots.PackageRoot,
		"ENTRY_DIR=" + roots.EntryDir,
		"PYTHONDONTWRITEBYTECODE=1",
		"PYTHONNOUSERSITE=1",
		"LANG=C.UTF-8",
		"LC_ALL=C.UTF-8",
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, finalBin, finalArgs...)
	cmd.Dir = scratchDir
	cmd.Env = env
	stdoutBuf := &limitedBuffer{limit: maxOutputBytes}
	stderrBuf := &limitedBuffer{limit: maxOutputBytes}
	cmd.Stdout = stdoutBuf
	cmd.Stderr = stderrBuf

	runErr := cmd.Run()
	res := RunResult{
		ID:         rec.ID,
		Operation:  opts.Operation,
		Readiness:  "ready",
		ExitCode:   0,
		TimedOut:   errors.Is(ctx.Err(), context.DeadlineExceeded),
		Truncated:  stdoutBuf.truncated || stderrBuf.truncated,
		Stdout:     stdoutBuf.buf.String(),
		Stderr:     stderrBuf.buf.String(),
		Sandboxed:  sandboxed,
		NetworkPol: rec.Network,
	}
	if res.TimedOut {
		res.ExitCode = 124
		return res, nil
	}
	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
			return res, nil
		}
		return res, fail(ErrUnavailable, "blocked", "subprocess execution failed", runErr)
	}
	return res, nil
}

func wrapLinuxNetworkDeny(bwrapOverride string, spec SandboxSpec) (string, []string, error) {
	bwrapBin := bwrapOverride
	if bwrapBin == "" {
		var err error
		bwrapBin, err = exec.LookPath("bwrap")
		if err != nil {
			bwrapBin = ""
		}
	}
	if bwrapBin != "" {
		if probeBwrap(bwrapBin) == nil {
			args := []string{
				"--die-with-parent",
				"--new-session",
				"--unshare-net",
				"--ro-bind", "/", "/",
				"--dev", "/dev",
				"--proc", "/proc",
				"--tmpfs", "/tmp",
			}
			for _, ro := range spec.ReadOnlyPaths {
				args = append(args, "--ro-bind", ro, ro)
			}
			args = append(args, "--bind", spec.ScratchDir, spec.ScratchDir)
			for _, rw := range spec.WritablePaths {
				args = append(args, "--bind", rw, rw)
			}
			args = append(args, "--chdir", spec.ScratchDir, "--", spec.Exe)
			args = append(args, spec.Args...)
			return bwrapBin, args, nil
		}
	}
	// Fallback probe: unshare -rn if user namespaces allow it.
	if bwrapOverride == "" {
		if unshareBin, err := exec.LookPath("unshare"); err == nil {
			probe := exec.Command(unshareBin, "-rn", "/bin/true")
			probe.Env = []string{"PATH=/usr/bin:/bin"}
			if probe.Run() == nil {
				args := append([]string{"-rn", "--", spec.Exe}, spec.Args...)
				return unshareBin, args, nil
			}
		}
	}
	return "", nil, errors.New("neither bwrap --unshare-net nor unshare -rn is available")
}

func probeBwrap(bwrapBin string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bwrapBin, "--unshare-net", "--ro-bind", "/", "/", "--", "/bin/true")
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	return cmd.Run()
}

// BwrapAvailable reports whether real Linux bwrap --unshare-net works on this host.
func BwrapAvailable() bool {
	b, err := exec.LookPath("bwrap")
	if err != nil {
		return false
	}
	return probeBwrap(b) == nil
}

func dedupPaths(paths []string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, p := range paths {
		if p == "" {
			continue
		}
		clean := filepath.Clean(p)
		if !filepath.IsAbs(clean) || seen[clean] {
			continue
		}
		if _, err := os.Lstat(clean); err != nil {
			continue
		}
		seen[clean] = true
		out = append(out, clean)
	}
	slices.Sort(out)
	return out
}

type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	rem := b.limit - b.buf.Len()
	if rem <= 0 {
		b.truncated = true
		return len(p), nil
	}
	if len(p) > rem {
		b.buf.Write(p[:rem])
		b.truncated = true
		return len(p), nil
	}
	return b.buf.Write(p)
}

// Force reference to unix so package compiles cleanly across files.
var _ = unix.LOCK_EX
