package runtime

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	"golang.org/x/sys/unix"
)

// PrepareOptions configures offline package preparation.
type PrepareOptions struct {
	CatalogRoot string
	Profile     string
	HostsPath   string
	SourceDir   string
	CacheDir    string
	Timeout     time.Duration
}

// ReadinessRecord is atomically published after preparation and smoke verification succeed.
type ReadinessRecord struct {
	Schema            int               `json:"schema"`
	ID                string            `json:"id"`
	HostRole          string            `json:"host_role"`
	SourceMode        string            `json:"source_mode"`
	SourceCommit      string            `json:"source_commit,omitempty"`
	SourceTree        string            `json:"source_tree,omitempty"`
	SourceDigest      string            `json:"source_digest"`
	LockFile          string            `json:"lock_file,omitempty"`
	LockSHA256        string            `json:"lock_sha256,omitempty"`
	SkillDir          string            `json:"skill_dir"`
	PackageRoot       string            `json:"package_root"`
	EntryDir          string            `json:"entry_dir"`
	EnvDir            string            `json:"env_dir"`
	RuntimeKind       string            `json:"runtime_kind"`
	Platform          string            `json:"platform"`
	Arch              string            `json:"arch"`
	ToolchainVersion  string            `json:"toolchain_version"`
	InterpreterPath   string            `json:"interpreter_path,omitempty"`
	InterpreterSHA256 string            `json:"interpreter_sha256,omitempty"`
	CommandDigests    map[string]string `json:"command_digests"`
	ExternalResources []string          `json:"external_resources,omitempty"`
	PreparedAt        string            `json:"prepared_at"`
}

// PrepareResult summarizes a prepare invocation.
type PrepareResult struct {
	ID        string           `json:"id"`
	Status    string           `json:"status"` // "ready" | "instructions-only"
	Readiness *ReadinessRecord `json:"readiness,omitempty"`
}

// PackageRoots holds the three separated filesystem roots defined in SPEC_CATALOG_V2.
type PackageRoots struct {
	SkillDir    string
	PackageRoot string
	EntryDir    string
}

// Prepare verifies pinned sources, lock SHA-256, offline caches/wheels, builds the
// isolated host-local environment under an exclusive lock, and atomically publishes readiness.json.
func Prepare(rec schema.Record, opts PrepareOptions) (PrepareResult, error) {
	paths, err := ResolvePaths()
	if err != nil {
		return PrepareResult{}, fail(ErrUnavailable, "unavailable", "resolve paths", err)
	}
	role, profile, hasProfile, err := resolveOptionalProfile(opts.HostsPath, opts.Profile)
	if err != nil {
		return PrepareResult{}, err
	}
	if len(rec.Runtime.Hosts) > 0 && role != "" && !slices.Contains(rec.Runtime.Hosts, role) {
		return PrepareResult{}, fail(ErrWrongHost, "wrong-host", fmt.Sprintf("package %q supports hosts %v, current host is %q", rec.ID, rec.Runtime.Hosts, role), nil)
	}
	if rec.Runtime.Kind == "" || rec.Runtime.Kind == "none" {
		return PrepareResult{ID: rec.ID, Status: "instructions-only"}, nil
	}
	if !ValidHostRole(role) {
		return PrepareResult{}, fail(ErrUsage, "unknown-host-role", "prepare requires a valid host role (hub, worker, laptop) via --profile or CATALOG_HOST", nil)
	}
	if rec.Runtime.Kind == "tool" {
		return prepareTool(rec, opts, paths, role, profile, hasProfile)
	}

	roots, srcTree, err := verifyPackageSource(rec, opts, paths, profile)
	if err != nil {
		return PrepareResult{}, err
	}
	// Verify lockfile SHA-256 BEFORE touching any environment or cache.
	if err := verifyLockFile(rec, roots.PackageRoot, srcTree); err != nil {
		return PrepareResult{}, err
	}

	// Verify offline cache / wheelhouse digests when dependency-bearing.
	cacheDir, err := resolveOfflineCache(rec, opts, profile)
	if err != nil {
		return PrepareResult{}, err
	}
	if cacheDir != "" {
		if err := verifyOfflineCache(rec, roots.PackageRoot, cacheDir); err != nil {
			return PrepareResult{}, err
		}
	}

	// Resolve toolchain binary & version for environment identity.
	tc, err := resolveToolchain(rec, profile)
	if err != nil {
		return PrepareResult{}, err
	}
	srcDigest := srcTree.Digest()
	envDir := computeEnvDir(paths.Envs, role, rec, srcDigest, tc)

	// Exclusive lock per environment directory.
	lockDir := filepath.Dir(envDir)
	if err := os.MkdirAll(lockDir, 0700); err != nil {
		return PrepareResult{}, fail(ErrUnavailable, "unavailable", "create env parent directory", err)
	}
	lockFile, err := acquireFlock(filepath.Join(lockDir, "."+filepath.Base(envDir)+".lock"))
	if err != nil {
		return PrepareResult{}, err
	}
	defer lockFile.Close()

	if err := os.MkdirAll(envDir, 0700); err != nil {
		return PrepareResult{}, fail(ErrUnavailable, "unavailable", "create env directory", err)
	}

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Build strictly offline without user credentials.
	if err := buildEnvironment(ctx, rec, roots, envDir, cacheDir, tc); err != nil {
		return PrepareResult{}, err
	}

	// Smoke-verify commands and collect binary/script SHA-256 digests.
	cmdDigests, err := verifyPreparedCommands(rec, roots, envDir, tc)
	if err != nil {
		return PrepareResult{}, err
	}

	var extResources []string
	if rec.Source.Mode == "external" {
		extResources = listExternalResources(rec, srcTree)
	}

	ready := &ReadinessRecord{
		Schema:            schema.Version,
		ID:                rec.ID,
		HostRole:          role,
		SourceMode:        rec.Source.Mode,
		SourceCommit:      rec.Source.Commit,
		SourceTree:        rec.Source.Tree,
		SourceDigest:      srcDigest,
		LockFile:          rec.Runtime.Lock,
		LockSHA256:        rec.Runtime.SHA256,
		SkillDir:          roots.SkillDir,
		PackageRoot:       roots.PackageRoot,
		EntryDir:          roots.EntryDir,
		EnvDir:            envDir,
		RuntimeKind:       rec.Runtime.Kind,
		Platform:          runtime.GOOS,
		Arch:              runtime.GOARCH,
		ToolchainVersion:  tc.version,
		InterpreterPath:   tc.interpreterPath,
		InterpreterSHA256: tc.interpreterSHA,
		CommandDigests:    cmdDigests,
		ExternalResources: extResources,
		PreparedAt:        time.Now().UTC().Format(time.RFC3339),
	}

	raw, err := json.Marshal(ready, json.Deterministic(true))
	if err != nil {
		return PrepareResult{}, fail(ErrIntegrity, "blocked", "marshal readiness record", err)
	}
	readyPath := filepath.Join(envDir, "readiness.json")
	if err := WriteFileAtomic(readyPath, append(raw, '\n'), 0600); err != nil {
		return PrepareResult{}, fail(ErrUnavailable, "unavailable", "publish readiness.json", err)
	}
	return PrepareResult{ID: rec.ID, Status: "ready", Readiness: ready}, nil
}

func prepareTool(rec schema.Record, opts PrepareOptions, paths Paths, role string, profile HostProfile, hasProfile bool) (PrepareResult, error) {
	if !hasProfile {
		return PrepareResult{}, fail(ErrNeedsBinding, "needs-binding", fmt.Sprintf("package %q requires host tool binding in hosts.json", rec.ID), nil)
	}
	roots, srcTree, err := verifyPackageSource(rec, opts, paths, profile)
	if err != nil {
		return PrepareResult{}, err
	}
	cmdDigests := make(map[string]string)
	boundCount := 0
	for op, argv := range rec.Runtime.Commands {
		if disabled, _ := IsDisabledHelper(op, argv); disabled {
			continue
		}
		b, ok := profile.LookupBinding(rec.ID, op, argv[0])
		if !ok {
			return PrepareResult{}, fail(ErrNeedsBinding, "needs-binding", fmt.Sprintf("missing host binding for %s:%s (%s)", rec.ID, op, argv[0]), nil)
		}
		if err := VerifyBinding(b); err != nil {
			return PrepareResult{}, err
		}
		cmdDigests[b.Path] = b.SHA256
		boundCount++
	}
	if boundCount == 0 {
		return PrepareResult{}, fail(ErrNeedsBinding, "needs-binding", fmt.Sprintf("no enabled host bindings for %q", rec.ID), nil)
	}
	ready := &ReadinessRecord{
		Schema:         schema.Version,
		ID:             rec.ID,
		HostRole:       role,
		SourceMode:     rec.Source.Mode,
		SourceCommit:   rec.Source.Commit,
		SourceTree:     rec.Source.Tree,
		SourceDigest:   srcTree.Digest(),
		SkillDir:       roots.SkillDir,
		PackageRoot:    roots.PackageRoot,
		EntryDir:       roots.EntryDir,
		RuntimeKind:    "tool",
		Platform:       runtime.GOOS,
		Arch:           runtime.GOARCH,
		CommandDigests: cmdDigests,
		PreparedAt:     time.Now().UTC().Format(time.RFC3339),
	}
	return PrepareResult{ID: rec.ID, Status: "ready", Readiness: ready}, nil
}

func resolveOptionalProfile(hostsPath, profileName string) (string, HostProfile, bool, error) {
	role := strings.TrimSpace(profileName)
	if role == "" {
		role = HostRole()
	}
	cfg, err := LoadHosts(hostsPath)
	if err != nil {
		// If hosts.json is absent and no explicit hosts path was provided, continue without profile.
		if hostsPath == "" && KindOf(err) == ErrNotFound {
			return role, HostProfile{}, false, nil
		}
		return role, HostProfile{}, false, err
	}
	if role == "" {
		return "", HostProfile{}, false, nil
	}
	if prof, ok := cfg.Profiles[role]; ok {
		return prof.Role, prof, true, nil
	}
	if profileName != "" {
		return "", HostProfile{}, false, fail(ErrUsage, "unknown-profile", fmt.Sprintf("unknown host profile %q in hosts.json", profileName), nil)
	}
	return role, HostProfile{}, false, nil
}

func verifyPackageSource(rec schema.Record, opts PrepareOptions, paths Paths, profile HostProfile) (PackageRoots, schema.Tree, error) {
	skillDir := filepath.Join(opts.CatalogRoot, filepath.Dir(rec.Path))
	switch rec.Source.Mode {
	case "local":
		tree, err := ReadSourceTree(skillDir)
		if err != nil {
			return PackageRoots{}, nil, fail(ErrIntegrity, "blocked", "verify local package tree", err)
		}
		return PackageRoots{SkillDir: skillDir, PackageRoot: skillDir, EntryDir: skillDir}, tree, nil
	case "vendor":
		vendorDir := filepath.Join(skillDir, "vendor")
		tree, err := ReadSourceTree(vendorDir)
		if err != nil {
			return PackageRoots{}, nil, fail(ErrIntegrity, "blocked", "verify vendor subtree", err)
		}
		fullTree, err := ReadSourceTree(skillDir)
		if err != nil {
			return PackageRoots{}, nil, fail(ErrIntegrity, "blocked", "verify wrapper tree", err)
		}
		if err := rec.Manifest.VerifyFiles(fullTree); err != nil {
			return PackageRoots{}, nil, fail(ErrIntegrity, "blocked", "vendor digest verification failed", err)
		}
		entryDir := filepath.Join(vendorDir, filepath.Dir(rec.Source.Entry))
		return PackageRoots{SkillDir: skillDir, PackageRoot: vendorDir, EntryDir: entryDir}, tree, nil
	case "external":
		srcDir := strings.TrimSpace(opts.SourceDir)
		if srcDir == "" {
			if profile.Caches.SourcesDir != "" {
				cand := filepath.Join(profile.Caches.SourcesDir, rec.Source.Commit)
				if _, err := os.Lstat(cand); err == nil {
					srcDir = cand
				}
			}
			if srcDir == "" {
				srcDir = filepath.Join(paths.Sources, rec.Source.Commit)
			}
		}
		if !filepath.IsAbs(srcDir) {
			var err error
			srcDir, err = filepath.Abs(srcDir)
			if err != nil {
				return PackageRoots{}, nil, fail(ErrUnavailable, "needs-prepare", "resolve external source dir", err)
			}
		}
		if _, err := os.Lstat(srcDir); errors.Is(err, os.ErrNotExist) {
			return PackageRoots{}, nil, fail(ErrNeedsPrepare, "needs-prepare", fmt.Sprintf("pinned external source %s missing at %s", rec.Source.Commit, srcDir), err)
		}
		tree, err := ReadSourceTree(srcDir)
		if err != nil {
			return PackageRoots{}, nil, fail(ErrIntegrity, "blocked", fmt.Sprintf("unsafe external source tree at %s", srcDir), err)
		}
		// Verify exact pinned Git tree OID (pure Go, works offline with or without .git).
		useSHA256 := len(rec.Source.Tree) == 64
		gotTree := GitTreeOID(tree, useSHA256)
		if gotTree != rec.Source.Tree {
			return PackageRoots{}, nil, fail(ErrIntegrity, "blocked", fmt.Sprintf("external source tree mismatch: got %s, want %s", gotTree, rec.Source.Tree), nil)
		}
		// If .git exists, also cross-check HEAD commit matches source.commit.
		if _, err := os.Lstat(filepath.Join(srcDir, ".git")); err == nil {
			head, err := gitRevParse(srcDir, "HEAD^{commit}")
			if err != nil || head != rec.Source.Commit {
				return PackageRoots{}, nil, fail(ErrIntegrity, "blocked", fmt.Sprintf("external git commit mismatch: got %q, want %s", head, rec.Source.Commit), err)
			}
		}
		if !tree.Has(rec.Source.Entry) {
			return PackageRoots{}, nil, fail(ErrIntegrity, "blocked", fmt.Sprintf("external entry %q missing", rec.Source.Entry), nil)
		}
		for _, notice := range rec.Source.Notices {
			if !tree.Has(notice) || len(bytes.TrimSpace(tree[notice].Data)) == 0 {
				return PackageRoots{}, nil, fail(ErrIntegrity, "blocked", fmt.Sprintf("external notice %q missing or empty", notice), nil)
			}
		}
		entryDir := filepath.Join(srcDir, filepath.Dir(rec.Source.Entry))
		return PackageRoots{SkillDir: skillDir, PackageRoot: srcDir, EntryDir: entryDir}, tree, nil
	default:
		return PackageRoots{}, nil, fail(ErrIntegrity, "blocked", fmt.Sprintf("unsupported source.mode %q", rec.Source.Mode), nil)
	}
}

func gitRevParse(dir, rev string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--verify", rev)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=/usr/bin:/bin", "GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull}
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func verifyLockFile(rec schema.Record, pkgRoot string, srcTree schema.Tree) error {
	if rec.Runtime.Lock == "" {
		return nil
	}
	if !schema.ValidPath(rec.Runtime.Lock) {
		return fail(ErrIntegrity, "blocked", "invalid lockfile path", nil)
	}
	if !srcTree.Has(rec.Runtime.Lock) {
		return fail(ErrIntegrity, "blocked", fmt.Sprintf("lockfile %q missing from verified source", rec.Runtime.Lock), nil)
	}
	// Hash directly from disk via O_NOFOLLOW as well as verified tree bytes.
	lockPath := filepath.Join(pkgRoot, filepath.FromSlash(rec.Runtime.Lock))
	gotSHA, _, err := FileSHA256(lockPath)
	if err != nil {
		return fail(ErrIntegrity, "blocked", fmt.Sprintf("cannot read lockfile %s", rec.Runtime.Lock), err)
	}
	treeSum := sha256.Sum256(srcTree[rec.Runtime.Lock].Data)
	if gotSHA != hex.EncodeToString(treeSum[:]) {
		return fail(ErrIntegrity, "blocked", "lockfile modified during verification", nil)
	}
	if gotSHA != rec.Runtime.SHA256 {
		return fail(ErrIntegrity, "blocked", fmt.Sprintf("lockfile %s sha256 mismatch: got %s, want %s", rec.Runtime.Lock, gotSHA, rec.Runtime.SHA256), nil)
	}
	return nil
}

func resolveOfflineCache(rec schema.Record, opts PrepareOptions, profile HostProfile) (string, error) {
	if opts.CacheDir != "" {
		abs, err := filepath.Abs(opts.CacheDir)
		if err != nil {
			return "", fail(ErrUnavailable, "unavailable", "resolve cache dir", err)
		}
		return abs, nil
	}
	switch rec.Runtime.Kind {
	case "uv":
		if profile.Caches.WheelDir != "" {
			return profile.Caches.WheelDir, nil
		}
		if profile.Caches.UVCacheDir != "" {
			return profile.Caches.UVCacheDir, nil
		}
		if v := os.Getenv("UV_CACHE_DIR"); v != "" {
			return v, nil
		}
	case "python":
		if rec.Runtime.Lock == "" {
			return "", nil
		}
		if profile.Caches.WheelDir != "" {
			return profile.Caches.WheelDir, nil
		}
	case "node":
		if profile.Caches.NPMCacheDir != "" {
			return profile.Caches.NPMCacheDir, nil
		}
	case "go":
		if profile.Caches.GoModCache != "" {
			return profile.Caches.GoModCache, nil
		}
		if v := os.Getenv("GOMODCACHE"); v != "" {
			return v, nil
		}
	}
	return "", nil
}

var (
	lockWheelURLRe = regexp.MustCompile(`url\s*=\s*"[^"]*/([^/"]+\.(?:whl|tar\.gz))"[^}]*hash\s*=\s*"sha256:([0-9a-f]{64})"`)
	reqHashLineRe  = regexp.MustCompile(`--hash=sha256:([0-9a-f]{64})`)
)

// verifyOfflineCache validates that the offline cache directory exists and verifies
// wheel/archive SHA-256 digests against SHA256SUMS / wheels.sha256 and lockfile pins.
func verifyOfflineCache(rec schema.Record, pkgRoot, cacheDir string) error {
	info, err := os.Lstat(cacheDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fail(ErrNeedsPrepare, "needs-prepare", fmt.Sprintf("offline cache directory missing: %s", cacheDir), err)
		}
		return fail(ErrIntegrity, "blocked", fmt.Sprintf("cannot inspect offline cache %s", cacheDir), err)
	}
	if !info.IsDir() {
		return fail(ErrIntegrity, "blocked", fmt.Sprintf("offline cache path is not a directory: %s", cacheDir), nil)
	}

	// 1. Check SHA256SUMS or wheels.sha256 if present in cacheDir.
	for _, sumsName := range []string{"SHA256SUMS", "wheels.sha256"} {
		sumsPath := filepath.Join(cacheDir, sumsName)
		data, _, err := ReadRegularLimit(sumsPath, 2<<20)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fail(ErrIntegrity, "blocked", fmt.Sprintf("cannot read %s", sumsName), err)
		}
		if err := verifyChecksumManifest(cacheDir, data); err != nil {
			return err
		}
	}

	// 2. Cross-check any wheel/sdist files present in cacheDir against hashes pinned in lockfile.
	if rec.Runtime.Lock != "" {
		lockPath := filepath.Join(pkgRoot, filepath.FromSlash(rec.Runtime.Lock))
		lockBytes, _, err := ReadRegularLimit(lockPath, 16<<20)
		if err != nil {
			return fail(ErrIntegrity, "blocked", "re-read lockfile for wheel verification", err)
		}
		pinned := parseLockWheelHashes(lockBytes)
		if len(pinned) > 0 {
			entries, err := os.ReadDir(cacheDir)
			if err != nil {
				return fail(ErrIntegrity, "blocked", "read offline cache dir", err)
			}
			for _, e := range entries {
				name := e.Name()
				want, ok := pinned[name]
				if !ok {
					continue
				}
				got, _, err := FileSHA256(filepath.Join(cacheDir, name))
				if err != nil {
					return fail(ErrIntegrity, "blocked", fmt.Sprintf("read cached wheel %s", name), err)
				}
				if got != want {
					return fail(ErrIntegrity, "blocked", fmt.Sprintf("cached wheel %s sha256 mismatch: got %s, want %s", name, got, want), nil)
				}
			}
		}
	}
	return nil
}

func verifyChecksumManifest(dir string, data []byte) error {
	sc := bufio.NewScanner(bytes.NewReader(data))
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || !sha256Hex.MatchString(fields[0]) {
			return fail(ErrIntegrity, "blocked", fmt.Sprintf("malformed checksum line %d", lineNo), nil)
		}
		want := fields[0]
		rel := strings.TrimPrefix(fields[1], "*")
		if !schema.ValidPath(rel) {
			return fail(ErrIntegrity, "blocked", fmt.Sprintf("unsafe path %q in checksum manifest", rel), nil)
		}
		got, _, err := FileSHA256(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return fail(ErrIntegrity, "blocked", fmt.Sprintf("missing or unreadable cached artifact %q", rel), err)
		}
		if got != want {
			return fail(ErrIntegrity, "blocked", fmt.Sprintf("cached artifact %q sha256 mismatch: got %s, want %s", rel, got, want), nil)
		}
	}
	return sc.Err()
}

func parseLockWheelHashes(lockBytes []byte) map[string]string {
	out := make(map[string]string)
	for _, m := range lockWheelURLRe.FindAllSubmatch(lockBytes, -1) {
		out[string(m[1])] = string(m[2])
	}
	return out
}

type resolvedToolchain struct {
	toolPath        string
	toolSHA         string
	version         string
	interpreterPath string
	interpreterSHA  string
}

func resolveToolchain(rec schema.Record, profile HostProfile) (resolvedToolchain, error) {
	lookup := func(configured, fallbackName string) (string, error) {
		if configured != "" {
			return configured, nil
		}
		if p, err := exec.LookPath(fallbackName); err == nil {
			return filepath.EvalSymlinks(p)
		}
		return "", fail(ErrNeedsPrepare, "needs-prepare", fmt.Sprintf("required toolchain binary %q not found", fallbackName), nil)
	}
	probeVersion := func(bin string, args ...string) (string, string, error) {
		resolved, err := filepath.EvalSymlinks(bin)
		if err != nil {
			return "", "", fail(ErrNeedsPrepare, "needs-prepare", fmt.Sprintf("resolve toolchain %s", bin), err)
		}
		sha, info, err := FileSHA256(resolved)
		if err != nil || info.Mode().Perm()&0111 == 0 {
			return "", "", fail(ErrIntegrity, "blocked", fmt.Sprintf("invalid toolchain binary %s", resolved), err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, resolved, args...)
		cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", "", fail(ErrUnavailable, "unavailable", fmt.Sprintf("probe version for %s", resolved), err)
		}
		ver := strings.TrimSpace(string(out))
		if i := strings.IndexByte(ver, '\n'); i >= 0 {
			ver = strings.TrimSpace(ver[:i])
		}
		return sha, ver, nil
	}

	switch rec.Runtime.Kind {
	case "uv":
		bin, err := lookup(profile.Caches.UVBin, "uv")
		if err != nil {
			return resolvedToolchain{}, err
		}
		sha, ver, err := probeVersion(bin, "--version")
		if err != nil {
			return resolvedToolchain{}, err
		}
		res, _ := filepath.EvalSymlinks(bin)
		return resolvedToolchain{toolPath: res, toolSHA: sha, version: ver}, nil
	case "python":
		bin, err := lookup(profile.Caches.PythonBin, "python3")
		if err != nil {
			return resolvedToolchain{}, err
		}
		sha, ver, err := probeVersion(bin, "--version")
		if err != nil {
			return resolvedToolchain{}, err
		}
		if err := checkPythonRequires(ver, rec.Runtime.Requires); err != nil {
			return resolvedToolchain{}, err
		}
		res, _ := filepath.EvalSymlinks(bin)
		return resolvedToolchain{toolPath: res, toolSHA: sha, version: ver, interpreterPath: res, interpreterSHA: sha}, nil
	case "node":
		nodeBin, err := lookup(profile.Caches.NodeBin, "node")
		if err != nil {
			return resolvedToolchain{}, err
		}
		npmBin, err := lookup(profile.Caches.NPMBin, "npm")
		if err != nil {
			return resolvedToolchain{}, err
		}
		nodeSHA, nodeVer, err := probeVersion(nodeBin, "--version")
		if err != nil {
			return resolvedToolchain{}, err
		}
		npmSHA, npmVer, err := probeVersion(npmBin, "--version")
		if err != nil {
			return resolvedToolchain{}, err
		}
		resNode, _ := filepath.EvalSymlinks(nodeBin)
		resNPM, _ := filepath.EvalSymlinks(npmBin)
		return resolvedToolchain{
			toolPath: resNPM, toolSHA: npmSHA, version: nodeVer + "+npm-" + npmVer,
			interpreterPath: resNode, interpreterSHA: nodeSHA,
		}, nil
	case "go":
		bin, err := lookup(profile.Caches.GoBin, "go")
		if err != nil {
			return resolvedToolchain{}, err
		}
		sha, ver, err := probeVersion(bin, "version")
		if err != nil {
			return resolvedToolchain{}, err
		}
		res, _ := filepath.EvalSymlinks(bin)
		return resolvedToolchain{toolPath: res, toolSHA: sha, version: ver}, nil
	default:
		return resolvedToolchain{}, fail(ErrIntegrity, "blocked", fmt.Sprintf("unsupported runtime kind %q", rec.Runtime.Kind), nil)
	}
}

var pyVerRe = regexp.MustCompile(`(\d+)\.(\d+)(?:\.(\d+))?`)
var reqPyGeRe = regexp.MustCompile(`(?i)^python\s*>=\s*(\d+)\.(\d+)`)

func checkPythonRequires(actualVer string, requires []string) error {
	m := pyVerRe.FindStringSubmatch(actualVer)
	if m == nil {
		return nil
	}
	actMaj, _ := strconv.Atoi(m[1])
	actMin, _ := strconv.Atoi(m[2])
	for _, req := range requires {
		rm := reqPyGeRe.FindStringSubmatch(strings.TrimSpace(req))
		if rm == nil {
			continue
		}
		wantMaj, _ := strconv.Atoi(rm[1])
		wantMin, _ := strconv.Atoi(rm[2])
		if actMaj < wantMaj || (actMaj == wantMaj && actMin < wantMin) {
			return fail(ErrNeedsPrepare, "needs-prepare", fmt.Sprintf("python version %s does not satisfy %s", actualVer, req), nil)
		}
	}
	return nil
}

func computeEnvDir(envRoot, hostRole string, rec schema.Record, srcDigest string, tc resolvedToolchain) string {
	lockHash := rec.Runtime.SHA256
	if lockHash == "" {
		lockHash = srcDigest
	}
	idSum := sha256.Sum256([]byte(strings.Join([]string{
		hostRole, srcDigest, runtime.GOOS, runtime.GOARCH, rec.Runtime.Kind, tc.version, tc.toolSHA, tc.interpreterSHA,
	}, "\x00")))
	platRuntime := fmt.Sprintf("%s-%s-%s-%s", runtime.GOOS, runtime.GOARCH, rec.Runtime.Kind, hex.EncodeToString(idSum[:8]))
	return filepath.Join(envRoot, rec.ID, lockHash, platRuntime)
}

func acquireFlock(lockPath string) (*os.File, error) {
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, fail(ErrUnavailable, "unavailable", "open env lock", err)
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, fail(ErrConflict, "busy", "package environment preparation already in progress", err)
	}
	return f, nil
}

func buildEnvironment(ctx context.Context, rec schema.Record, roots PackageRoots, envDir, cacheDir string, tc resolvedToolchain) error {
	scratch, err := os.MkdirTemp("", "catalog-prep-*")
	if err != nil {
		return fail(ErrUnavailable, "unavailable", "create prepare scratch dir", err)
	}
	defer os.RemoveAll(scratch)
	homeDir := filepath.Join(scratch, "home")
	_ = os.MkdirAll(homeDir, 0700)

	baseEnv := []string{
		"PATH=/usr/bin:/bin",
		"HOME=" + homeDir,
		"TMPDIR=" + scratch,
		"LANG=C.UTF-8",
		"LC_ALL=C.UTF-8",
		"PYTHONDONTWRITEBYTECODE=1",
		"PYTHONNOUSERSITE=1",
	}

	switch rec.Runtime.Kind {
	case "uv":
		if cacheDir == "" {
			return fail(ErrNeedsPrepare, "needs-prepare", "offline uv preparation requires a local cache or wheel directory", nil)
		}
		args := []string{"sync", "--locked", "--offline", "--no-dev", "--no-editable", "--project", roots.PackageRoot}
		cmd := exec.CommandContext(ctx, tc.toolPath, args...)
		cmd.Dir = scratch
		env := append(slices.Clone(baseEnv),
			"UV_PROJECT_ENVIRONMENT="+envDir,
			"UV_CACHE_DIR="+cacheDir,
			"UV_OFFLINE=1",
			"UV_PYTHON_DOWNLOADS=never",
		)
		if hasWheels(cacheDir) {
			env = append(env, "UV_FIND_LINKS="+cacheDir, "UV_NO_INDEX=1")
		}
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			return fail(ErrIntegrity, "blocked", fmt.Sprintf("offline uv sync failed: %s", trimDiagnostic(out)), err)
		}
		return nil

	case "python":
		if rec.Runtime.Lock == "" {
			// Stdlib-only Python package: verify scripts exist without building a venv.
			return nil
		}
		if cacheDir == "" {
			return fail(ErrNeedsPrepare, "needs-prepare", "dependency-bearing python preparation requires a local wheel directory", nil)
		}
		// Create isolated venv offline.
		venvCmd := exec.CommandContext(ctx, tc.interpreterPath, "-I", "-m", "venv", envDir)
		venvCmd.Dir = scratch
		venvCmd.Env = baseEnv
		if out, err := venvCmd.CombinedOutput(); err != nil {
			return fail(ErrIntegrity, "blocked", fmt.Sprintf("python venv creation failed: %s", trimDiagnostic(out)), err)
		}
		pipBin := filepath.Join(envDir, "bin", "pip")
		if _, err := os.Lstat(pipBin); err == nil {
			lockPath := filepath.Join(roots.PackageRoot, filepath.FromSlash(rec.Runtime.Lock))
			pipArgs := []string{"install", "--no-index", "--no-deps", "--find-links", cacheDir, "-r", lockPath}
			pipCmd := exec.CommandContext(ctx, pipBin, pipArgs...)
			pipCmd.Dir = scratch
			pipCmd.Env = append(slices.Clone(baseEnv), "PIP_NO_INDEX=1", "PIP_DISABLE_PIP_VERSION_CHECK=1")
			if out, err := pipCmd.CombinedOutput(); err != nil {
				return fail(ErrIntegrity, "blocked", fmt.Sprintf("offline pip install failed: %s", trimDiagnostic(out)), err)
			}
		}
		return nil

	case "node":
		if cacheDir == "" {
			return fail(ErrNeedsPrepare, "needs-prepare", "offline node preparation requires a local npm cache directory", nil)
		}
		pkgCopy := filepath.Join(envDir, "pkg")
		_ = os.RemoveAll(pkgCopy)
		if err := os.CopyFS(pkgCopy, os.DirFS(roots.PackageRoot)); err != nil {
			return fail(ErrUnavailable, "unavailable", "copy node package", err)
		}
		cmd := exec.CommandContext(ctx, tc.toolPath, "ci", "--offline", "--ignore-scripts", "--cache", cacheDir)
		cmd.Dir = pkgCopy
		cmd.Env = append(slices.Clone(baseEnv), "PATH="+filepath.Dir(tc.interpreterPath)+":/usr/bin:/bin")
		if out, err := cmd.CombinedOutput(); err != nil {
			return fail(ErrIntegrity, "blocked", fmt.Sprintf("offline npm ci failed: %s", trimDiagnostic(out)), err)
		}
		return nil

	case "go":
		if cacheDir == "" {
			return fail(ErrNeedsPrepare, "needs-prepare", "offline go preparation requires a local gomodcache directory", nil)
		}
		binDir := filepath.Join(envDir, "bin")
		if err := os.MkdirAll(binDir, 0700); err != nil {
			return fail(ErrUnavailable, "unavailable", "create go env bin dir", err)
		}
		modFlag := "-mod=readonly"
		if info, err := os.Lstat(filepath.Join(roots.PackageRoot, "vendor")); err == nil && info.IsDir() {
			modFlag = "-mod=vendor"
		}
		built := make(map[string]bool)
		for op, argv := range rec.Runtime.Commands {
			if disabled, _ := IsDisabledHelper(op, argv); disabled {
				continue
			}
			binName := filepath.Base(argv[0])
			if built[binName] {
				continue
			}
			outBin := filepath.Join(binDir, binName)
			cmd := exec.CommandContext(ctx, tc.toolPath, "build", modFlag, "-o", outBin, ".")
			cmd.Dir = roots.PackageRoot
			cmd.Env = append(slices.Clone(baseEnv),
				"GOTOOLCHAIN=local",
				"GOPROXY=off",
				"GOMODCACHE="+cacheDir,
				"GOCACHE="+filepath.Join(scratch, "gocache"),
			)
			if out, err := cmd.CombinedOutput(); err != nil {
				return fail(ErrIntegrity, "blocked", fmt.Sprintf("offline go build failed: %s", trimDiagnostic(out)), err)
			}
			built[binName] = true
		}
		return nil
	}
	return nil
}

func hasWheels(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".whl") || strings.HasSuffix(e.Name(), ".tar.gz") {
			return true
		}
	}
	return false
}

func trimDiagnostic(out []byte) string {
	s := strings.TrimSpace(string(out))
	if len(s) > 400 {
		s = s[:400] + "..."
	}
	return s
}

func verifyPreparedCommands(rec schema.Record, roots PackageRoots, envDir string, tc resolvedToolchain) (map[string]string, error) {
	digests := make(map[string]string)
	for op, argv := range rec.Runtime.Commands {
		if disabled, _ := IsDisabledHelper(op, argv); disabled {
			continue
		}
		expanded := expandRoots(argv, roots)
		target, err := resolveRuntimeTarget(rec.Runtime.Kind, expanded, roots, envDir, tc.interpreterPath)
		if err != nil {
			return nil, err
		}
		sha, _, err := FileSHA256(target)
		if err != nil {
			return nil, fail(ErrIntegrity, "blocked", fmt.Sprintf("prepared command target %q missing for %s", target, op), err)
		}
		digests[target] = sha
	}
	return digests, nil
}

func expandRoots(argv []string, roots PackageRoots) []string {
	out := make([]string, len(argv))
	repl := strings.NewReplacer(
		"${SKILL_DIR}", roots.SkillDir,
		"${PACKAGE_ROOT}", roots.PackageRoot,
		"${ENTRY_DIR}", roots.EntryDir,
	)
	for i, a := range argv {
		out[i] = repl.Replace(a)
	}
	return out
}

func resolveRuntimeTarget(kind string, expanded []string, roots PackageRoots, envDir, interpPath string) (string, error) {
	if len(expanded) == 0 {
		return "", fail(ErrIntegrity, "blocked", "empty command argv", nil)
	}
	prog := expanded[0]
	switch kind {
	case "uv", "go":
		if strings.Contains(prog, "/") {
			return "", fail(ErrIntegrity, "blocked", fmt.Sprintf("command %q must be a console script name", prog), nil)
		}
		p := filepath.Join(envDir, "bin", prog)
		return p, nil
	case "python":
		if prog == "python" || prog == "python3" {
			if len(expanded) < 2 {
				return "", fail(ErrIntegrity, "blocked", "python command requires a script path", nil)
			}
			script := expanded[1]
			if !filepath.IsAbs(script) {
				script = filepath.Join(roots.EntryDir, filepath.FromSlash(script))
			}
			script = filepath.Clean(script)
			if !isInside(roots.PackageRoot, script) && !isInside(roots.SkillDir, script) {
				return "", fail(ErrIntegrity, "blocked", fmt.Sprintf("python script %q escapes package root", script), nil)
			}
			return script, nil
		}
		if !strings.Contains(prog, "/") {
			return filepath.Join(envDir, "bin", prog), nil
		}
		script := filepath.Clean(prog)
		if !isInside(roots.PackageRoot, script) && !isInside(roots.SkillDir, script) {
			return "", fail(ErrIntegrity, "blocked", fmt.Sprintf("script %q escapes package root", script), nil)
		}
		return script, nil
	case "node":
		idx := 0
		if prog == "node" {
			if len(expanded) < 2 {
				return "", fail(ErrIntegrity, "blocked", "node command requires a script path", nil)
			}
			idx = 1
		}
		script := expanded[idx]
		if !filepath.IsAbs(script) {
			script = filepath.Join(envDir, "pkg", filepath.FromSlash(script))
		}
		script = filepath.Clean(script)
		if !isInside(filepath.Join(envDir, "pkg"), script) && !isInside(roots.PackageRoot, script) {
			return "", fail(ErrIntegrity, "blocked", fmt.Sprintf("node script %q escapes package root", script), nil)
		}
		return script, nil
	default:
		return "", fail(ErrIntegrity, "blocked", fmt.Sprintf("cannot resolve target for runtime %q", kind), nil)
	}
}

func isInside(base, target string) bool {
	rel, err := filepath.Rel(filepath.Clean(base), filepath.Clean(target))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
}

func listExternalResources(rec schema.Record, srcTree schema.Tree) []string {
	entryDir := path.Dir(rec.Source.Entry)
	var out []string
	for _, name := range srcTree.Names() {
		if !srcTree.Has(name) || name == rec.Source.Entry {
			continue
		}
		rel := name
		if entryDir != "." {
			var ok bool
			rel, ok = strings.CutPrefix(name, entryDir+"/")
			if !ok {
				continue
			}
		}
		f := srcTree[name]
		if utf8.Valid(f.Data) && bytes.IndexByte(f.Data, 0) < 0 {
			out = append(out, rel)
		}
	}
	slices.Sort(out)
	return out
}

// FindReadiness locates and validates a published readiness.json for rec on this host.
func FindReadiness(rec schema.Record, catalogRoot, hostRole, hostsPath string) (*ReadinessRecord, string) {
	if len(rec.Runtime.Hosts) > 0 && hostRole != "" && !slices.Contains(rec.Runtime.Hosts, hostRole) {
		return nil, "wrong-host"
	}
	switch rec.Runtime.Kind {
	case "", "none":
		return nil, "instructions-only"
	case "tool":
		_, profile, ok, err := resolveOptionalProfile(hostsPath, hostRole)
		if err != nil || !ok {
			return nil, "needs-binding"
		}
		hasAny := false
		for op, argv := range rec.Runtime.Commands {
			if disabled, _ := IsDisabledHelper(op, argv); disabled {
				continue
			}
			b, found := profile.LookupBinding(rec.ID, op, argv[0])
			if !found {
				return nil, "needs-binding"
			}
			if err := VerifyBinding(b); err != nil {
				if KindOf(err) == ErrNeedsBinding {
					return nil, "needs-binding"
				}
				return nil, "blocked"
			}
			hasAny = true
		}
		if !hasAny {
			return nil, "needs-binding"
		}
		skillDir := filepath.Join(catalogRoot, filepath.Dir(rec.Path))
		return &ReadinessRecord{
			Schema:      schema.Version,
			ID:          rec.ID,
			HostRole:    hostRole,
			SourceMode:  rec.Source.Mode,
			SkillDir:    skillDir,
			PackageRoot: skillDir,
			EntryDir:    skillDir,
			RuntimeKind: "tool",
		}, "ready"
	}

	currentRole := strings.TrimSpace(hostRole)
	if currentRole == "" {
		currentRole = HostRole()
	}
	if currentRole == "" {
		return nil, "needs-prepare"
	}
	paths, err := ResolvePaths()
	if err != nil {
		return nil, "needs-prepare"
	}
	pkgEnvBase := filepath.Join(paths.Envs, rec.ID)
	if rec.Runtime.SHA256 != "" {
		pkgEnvBase = filepath.Join(pkgEnvBase, rec.Runtime.SHA256)
	}
	recFound := scanReadinessDir(pkgEnvBase, rec, currentRole)
	if recFound == nil {
		return nil, "needs-prepare"
	}
	return recFound, "ready"
}

func scanReadinessDir(base string, rec schema.Record, currentRole string) *ReadinessRecord {
	var best *ReadinessRecord
	_ = filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "readiness.json" {
			return nil
		}
		data, _, err := ReadRegularLimit(p, 1<<20)
		if err != nil {
			return nil
		}
		var rr ReadinessRecord
		if err := schema.Decode(data, &rr); err != nil {
			return nil
		}
		if err := validateReadinessRecord(&rr, rec, currentRole); err != nil {
			return nil
		}
		if best == nil || rr.PreparedAt > best.PreparedAt {
			copyRR := rr
			best = &copyRR
		}
		return nil
	})
	return best
}

func validateReadinessRecord(rr *ReadinessRecord, rec schema.Record, currentRole string) error {
	if rr.Schema != schema.Version || rr.ID != rec.ID || rr.RuntimeKind != rec.Runtime.Kind {
		return errors.New("readiness metadata mismatch")
	}
	if rr.HostRole == "" || currentRole == "" || rr.HostRole != currentRole {
		return errors.New("readiness host role mismatch; reprepare on this host")
	}
	if rr.Platform != runtime.GOOS || rr.Arch != runtime.GOARCH {
		return errors.New("platform mismatch")
	}
	if rr.SourceMode != rec.Source.Mode || rr.SourceCommit != rec.Source.Commit || rr.SourceTree != rec.Source.Tree {
		return errors.New("source pin mismatch")
	}
	if rr.LockFile != rec.Runtime.Lock || rr.LockSHA256 != rec.Runtime.SHA256 {
		return errors.New("lock pin mismatch")
	}
	if rec.Runtime.Lock != "" {
		got, _, err := FileSHA256(filepath.Join(rr.PackageRoot, filepath.FromSlash(rec.Runtime.Lock)))
		if err != nil || got != rec.Runtime.SHA256 {
			return errors.New("lockfile changed on disk")
		}
	}
	if rr.InterpreterPath != "" {
		got, _, err := FileSHA256(rr.InterpreterPath)
		if err != nil || got != rr.InterpreterSHA256 {
			return errors.New("interpreter changed on disk")
		}
	}
	for target, want := range rr.CommandDigests {
		got, _, err := FileSHA256(target)
		if err != nil || got != want {
			return errors.New("prepared command changed on disk")
		}
	}
	return nil
}

// ReadExternalResource reads a listed UTF-8 text resource from a prepared external package.
func ReadExternalResource(rec schema.Record, catalogRoot, hostRole, hostsPath, name string) ([]byte, error) {
	if !schema.ValidPath(name) {
		return nil, fail(ErrIntegrity, "blocked", "unsafe resource path", nil)
	}
	rr, status := FindReadiness(rec, catalogRoot, hostRole, hostsPath)
	if rr == nil || status != "ready" {
		return nil, fail(ErrNeedsPrepare, "needs-prepare", "external resource unavailable until catalog prepare succeeds", nil)
	}
	if !slices.Contains(rr.ExternalResources, name) {
		return nil, fail(ErrNotFound, "not-found", "resource is not listed in the verified external entry subtree", nil)
	}
	full := filepath.Join(rr.EntryDir, filepath.FromSlash(name))
	if !isInside(rr.EntryDir, full) {
		return nil, fail(ErrIntegrity, "blocked", "resource escapes external entry directory", nil)
	}
	data, _, err := ReadRegularLimit(full, 8<<20)
	if err != nil {
		return nil, fail(ErrIntegrity, "blocked", "read external resource", err)
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, fail(ErrIntegrity, "blocked", "external resource is not valid UTF-8 text", nil)
	}
	return data, nil
}
