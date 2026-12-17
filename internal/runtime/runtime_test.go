package runtime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

func isolateRuntimeEnv(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("CATALOG_HOST", "worker")
	return home
}

func writeExec(t *testing.T, p, body string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

func writeReg(t *testing.T, p, body string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

func writeHosts(t *testing.T, path string, cfg HostsConfig) {
	t.Helper()
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestGitTreeOIDMatchesGit(t *testing.T) {
	dir := t.TempDir()
	writeReg(t, filepath.Join(dir, "README.md"), "hello\n")
	writeReg(t, filepath.Join(dir, "sub", "a.txt"), "nested\n")
	writeExec(t, filepath.Join(dir, "scripts", "lint.py"), "#!/usr/bin/env python3\nprint('ok')\n")

	runGit := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = []string{
			"PATH=/usr/bin:/bin",
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@localhost",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@localhost",
			"GIT_CONFIG_NOSYSTEM=1",
			"GIT_CONFIG_GLOBAL=" + os.DevNull,
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "-q")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "init")
	wantTree := runGit("rev-parse", "HEAD^{tree}")

	tree, err := ReadSourceTree(dir)
	if err != nil {
		t.Fatal(err)
	}
	gotTree := GitTreeOID(tree, false)
	if gotTree != wantTree {
		t.Fatalf("GitTreeOID = %s, want %s", gotTree, wantTree)
	}
}

func TestOfflinePrepareAndSHAMismatchRefusal(t *testing.T) {
	home := isolateRuntimeEnv(t)
	catRoot := t.TempDir()
	srcDir := t.TempDir()
	cacheDir := t.TempDir()

	// Create a pinned external package tree with uv.lock embedding a wheel SHA-256.
	wheelContent := "fake-wheel-bytes-v1\n"
	wheelSHA := writeReg(t, filepath.Join(cacheDir, "aiw_ru-2.2.0-py3-none-any.whl"), wheelContent)
	writeReg(t, filepath.Join(cacheDir, "SHA256SUMS"), wheelSHA+"  aiw_ru-2.2.0-py3-none-any.whl\n")

	lockBody := "version = 1\nwheels = [{ url = \"https://example.invalid/aiw_ru-2.2.0-py3-none-any.whl\", hash = \"sha256:" + wheelSHA + "\" }]\n"
	lockSHA := writeReg(t, filepath.Join(srcDir, "uv.lock"), lockBody)
	writeReg(t, filepath.Join(srcDir, "LICENSE"), "MIT\n")
	writeReg(t, filepath.Join(srcDir, "skills", "avoid-ai-writing-russian", "SKILL.md"), "# External skill\n")
	writeReg(t, filepath.Join(srcDir, "skills", "avoid-ai-writing-russian", "references", "guide.md"), "Guide text\n")

	srcTree, err := ReadSourceTree(srcDir)
	if err != nil {
		t.Fatal(err)
	}
	treeOID := GitTreeOID(srcTree, false)

	// Fake offline uv binary that checks UV_OFFLINE=1 and installs the console script into UV_PROJECT_ENVIRONMENT/bin/aiw-ru.
	fakeUV := filepath.Join(t.TempDir(), "fake-uv")
	writeExec(t, fakeUV, `#!/bin/sh
if [ "$1" = "--version" ]; then
  echo "uv 0.13.9"
  exit 0
fi
if [ "$UV_OFFLINE" != "1" ]; then
  echo "missing UV_OFFLINE=1" >&2
  exit 1
fi
mkdir -p "$UV_PROJECT_ENVIRONMENT/bin"
cat <<'EOF' > "$UV_PROJECT_ENVIRONMENT/bin/aiw-ru"
#!/bin/sh
if [ "$1" = "validate" ]; then
  if grep -q "DAMAGED" "$3"; then
    echo "protected content damaged" >&2
    exit 1
  fi
  echo "valid:$SKILL_DIR:$PACKAGE_ROOT:$ENTRY_DIR"
  exit 0
fi
echo "scan:$*"
exit 0
EOF
chmod 755 "$UV_PROJECT_ENVIRONMENT/bin/aiw-ru"
`)

	hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
	writeHosts(t, hostsPath, HostsConfig{
		Schema: 2,
		Profiles: map[string]HostProfile{
			"worker": {
				Role:           "worker",
				CatalogPath:    catRoot,
				ExpectedCommit: strings.Repeat("a", 40),
				Caches: ToolchainCaches{
					UVBin:    fakeUV,
					WheelDir: cacheDir,
				},
			},
		},
	})

	rec := schema.Record{
		Manifest: schema.Manifest{
			Schema:    2,
			ID:        "avoid-ai-writing-russian",
			Tier:      "library",
			Cluster:   "writing",
			Discovery: "search",
			Version:   "2.2.0",
			Entry:     "SKILL.md",
			Summary:   "Review Russian prose.",
			Source: schema.Source{
				Mode:    "external",
				Repo:    "https://example.invalid/org/aiw-ru",
				Commit:  strings.Repeat("c", 40),
				Tree:    treeOID,
				Entry:   "skills/avoid-ai-writing-russian/SKILL.md",
				License: "MIT",
				Notices: []string{"LICENSE"},
			},
			Runtime: schema.Runtime{
				Kind:     "uv",
				Requires: []string{"uv==0.13.9"},
				Lock:     "uv.lock",
				SHA256:   lockSHA,
				Commands: map[string][]string{
					"scan":     {"aiw-ru", "scan"},
					"validate": {"aiw-ru", "validate"},
				},
				Hosts: []string{"worker", "laptop"},
			},
			Network: "deny",
			Effects: "read",
		},
		Path: "library/writing/avoid-ai-writing-russian/SKILL.md",
	}
	writeReg(t, filepath.Join(catRoot, rec.Path), "# Wrapper\n")

	// 1. Refuse lockfile SHA-256 mismatch fail-closed!
	badLockRec := rec
	badLockRec.Runtime.SHA256 = strings.Repeat("0", 64)
	if _, err := Prepare(badLockRec, PrepareOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, SourceDir: srcDir, CacheDir: cacheDir,
	}); err == nil || KindOf(err) != ErrIntegrity {
		t.Fatalf("expected ErrIntegrity for lock SHA mismatch, got %v", err)
	}

	// 2. Refuse external source tree mismatch fail-closed!
	badTreeRec := rec
	badTreeRec.Source.Tree = strings.Repeat("f", 40)
	if _, err := Prepare(badTreeRec, PrepareOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, SourceDir: srcDir, CacheDir: cacheDir,
	}); err == nil || KindOf(err) != ErrIntegrity {
		t.Fatalf("expected ErrIntegrity for tree OID mismatch, got %v", err)
	}

	// 3. Refuse tampered cached wheel SHA mismatch fail-closed!
	tamperedCache := t.TempDir()
	writeReg(t, filepath.Join(tamperedCache, "aiw_ru-2.2.0-py3-none-any.whl"), "TAMPERED-WHEEL\n")
	writeReg(t, filepath.Join(tamperedCache, "SHA256SUMS"), wheelSHA+"  aiw_ru-2.2.0-py3-none-any.whl\n")
	if _, err := Prepare(rec, PrepareOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, SourceDir: srcDir, CacheDir: tamperedCache,
	}); err == nil || KindOf(err) != ErrIntegrity {
		t.Fatalf("expected ErrIntegrity for tampered wheel cache, got %v", err)
	}

	// 4. Refuse wrong host fail-closed!
	hubHostsPath := filepath.Join(t.TempDir(), "hub-hosts.json")
	writeHosts(t, hubHostsPath, HostsConfig{
		Schema: 2,
		Profiles: map[string]HostProfile{
			"hub": {Role: "hub", CatalogPath: catRoot, ExpectedCommit: strings.Repeat("a", 40)},
		},
	})
	if _, err := Prepare(rec, PrepareOptions{
		CatalogRoot: catRoot, Profile: "hub", HostsPath: hubHostsPath, SourceDir: srcDir, CacheDir: cacheDir,
	}); err == nil || KindOf(err) != ErrWrongHost {
		t.Fatalf("expected ErrWrongHost on hub, got %v", err)
	}

	// 5. Succeed offline prepare with valid source, lock, and wheel cache!
	prepRes, err := Prepare(rec, PrepareOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, SourceDir: srcDir, CacheDir: cacheDir,
	})
	if err != nil {
		t.Fatalf("offline prepare failed: %v", err)
	}
	if prepRes.Status != "ready" || prepRes.Readiness == nil {
		t.Fatalf("unexpected prepare result: %+v", prepRes)
	}
	// Verify readiness.json exists with 0600 permissions.
	rInfo, err := os.Lstat(filepath.Join(prepRes.Readiness.EnvDir, "readiness.json"))
	if err != nil || rInfo.Mode().Perm() != 0600 {
		t.Fatalf("readiness.json permissions = %v (err=%v), want 0600", rInfo, err)
	}
	// Verify FindReadiness and external resource reading succeed!
	rr, status := FindReadiness(rec, catRoot, "worker", hostsPath)
	if status != "ready" || rr == nil {
		t.Fatalf("FindReadiness = %q, want ready", status)
	}
	extBytes, err := ReadExternalResource(rec, catRoot, "worker", hostsPath, "references/guide.md")
	if err != nil || string(extBytes) != "Guide text\n" {
		t.Fatalf("ReadExternalResource = %q, %v", extBytes, err)
	}

	// 6. Execute allowlisted scan & validate from unrelated cwd, verifying child exit codes (0 and 1) and env scrubbing!
	workDir := t.TempDir()
	beforeFile := filepath.Join(workDir, "before.md")
	cleanAfter := filepath.Join(workDir, "after.md")
	badAfter := filepath.Join(workDir, "damaged.md")
	writeReg(t, beforeFile, "original\n")
	writeReg(t, cleanAfter, "revised\n")
	writeReg(t, badAfter, "DAMAGED\n")

	var testSandbox SandboxProvider
	if !BwrapAvailable() {
		testSandbox = passthroughSandbox{}
	}

	runRes, err := Run(rec, RunOptions{
		CatalogRoot: catRoot,
		Profile:     "worker",
		HostsPath:   hostsPath,
		Cwd:         workDir,
		Operation:   "validate",
		Args:        []string{"before.md", "after.md", "--context", "vak"},
		Sandbox:     testSandbox,
	})
	if err != nil {
		t.Fatalf("Run validate clean failed: %v", err)
	}
	if runRes.ExitCode != 0 || !strings.Contains(runRes.Stdout, "valid:") || !runRes.Sandboxed {
		t.Fatalf("unexpected run result: %+v", runRes)
	}

	// Rejected validation preserves child exit code 1!
	rejRes, err := Run(rec, RunOptions{
		CatalogRoot: catRoot,
		Profile:     "worker",
		HostsPath:   hostsPath,
		Cwd:         workDir,
		Operation:   "validate",
		Args:        []string{"before.md", "damaged.md"},
		Sandbox:     testSandbox,
	})
	if err != nil {
		t.Fatalf("Run validate damaged returned harness error: %v", err)
	}
	if rejRes.ExitCode != 1 {
		t.Fatalf("expected child exit code 1, got %d", rejRes.ExitCode)
	}

	// Unknown flag or disallowed context enum fails closed with ErrPolicy!
	if _, err := Run(rec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "scan", Args: []string{"before.md", "--unknown-flag"}, Sandbox: testSandbox,
	}); err == nil || KindOf(err) != ErrPolicy {
		t.Fatalf("expected ErrPolicy for unknown flag, got %v", err)
	}
	if _, err := Run(rec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "scan", Args: []string{"before.md", "--context", "evil"}, Sandbox: testSandbox,
	}); err == nil || KindOf(err) != ErrPolicy {
		t.Fatalf("expected ErrPolicy for invalid enum, got %v", err)
	}
}

func TestMissingBindingFailClosedAndDisabledHelpers(t *testing.T) {
	home := isolateRuntimeEnv(t)
	catRoot := t.TempDir()
	workDir := t.TempDir()
	sampleHTML := filepath.Join(workDir, "sample.html")
	writeReg(t, sampleHTML, "<table><tr><td>ok</td></tr></table>\n")

	bsuRec := schema.Record{
		Manifest: schema.Manifest{
			Schema:    2,
			ID:        "bsu-cabinet",
			Tier:      "library",
			Cluster:   "academic",
			Discovery: "search",
			Version:   "1.0.0",
			Entry:     "SKILL.md",
			Summary:   "BSU teacher portal.",
			Source:    schema.Source{Mode: "local", License: "MIT", Notices: []string{}},
			Runtime: schema.Runtime{
				Kind:     "tool",
				Requires: []string{"bsu-dump"},
				Commands: map[string][]string{
					"parse":  {"bsu-dump", "parse"},
					"deploy": {"scripts/deploy.sh"},
				},
				Hosts: []string{"worker"},
			},
			Network: "deny",
			Effects: "read",
		},
		Path: "library/academic/bsu-cabinet/SKILL.md",
	}
	writeReg(t, filepath.Join(catRoot, bsuRec.Path), "# BSU\n")

	// 1. Missing hosts.json -> fail-closed needs-binding!
	if _, err := Run(bsuRec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", Cwd: workDir,
		Operation: "parse", Args: []string{"sample.html"},
	}); err == nil || KindOf(err) != ErrNeedsBinding || !strings.Contains(err.Error(), "needs-binding") {
		t.Fatalf("expected needs-binding without hosts.json, got %v", err)
	}

	// 2. hosts.json present but missing binding entry -> fail-closed needs-binding!
	hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
	writeHosts(t, hostsPath, HostsConfig{
		Schema: 2,
		Profiles: map[string]HostProfile{
			"worker": {
				Role:           "worker",
				CatalogPath:    catRoot,
				ExpectedCommit: strings.Repeat("a", 40),
				Bindings:       map[string]Binding{},
			},
		},
	})
	if _, err := Run(bsuRec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "parse", Args: []string{"sample.html"},
	}); err == nil || KindOf(err) != ErrNeedsBinding {
		t.Fatalf("expected needs-binding when binding absent, got %v", err)
	}

	// 3. Disabled deploy helper rejected fail-closed EVEN BEFORE binding checks!
	for _, op := range []string{"deploy", "publish", "upload", "install-plugin", "push"} {
		recCopy := bsuRec
		recCopy.Runtime.Commands = map[string][]string{op: {"helper.sh"}}
		if _, err := Run(recCopy, RunOptions{
			CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
			Operation: op,
		}); err == nil || KindOf(err) != ErrPolicy {
			t.Fatalf("expected ErrPolicy for disabled helper %q, got %v", op, err)
		}
	}

	// 4. Visual-story deploy script name inside an otherwise normal operation ID is ALSO rejected!
	vsRec := schema.Record{
		Manifest: schema.Manifest{
			Schema: 2, ID: "visual-story", Tier: "library", Cluster: "design", Discovery: "search",
			Version: "1.0.0", Entry: "SKILL.md", Summary: "Slide deck workflow.",
			Source: schema.Source{Mode: "local", License: "MIT", Notices: []string{}},
			Runtime: schema.Runtime{
				Kind: "python", Requires: []string{"python>=3.9"},
				Commands: map[string][]string{
					"lint": {"python3", "scripts/deploy-pages.py"},
				},
				Hosts: []string{"worker"},
			},
			Network: "deny", Effects: "read",
		},
		Path: "library/design/visual-story/SKILL.md",
	}
	if _, err := Run(vsRec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "lint", Args: []string{"sample.html"},
	}); err == nil || KindOf(err) != ErrPolicy {
		t.Fatalf("expected ErrPolicy for deploy script in command argv, got %v", err)
	}

	// 5. Valid bound tool executes cleanly, scrubs inherited env vars, and rejects SHA drift!
	toolBin := filepath.Join(t.TempDir(), "bsu-dump")
	toolSHA := writeExec(t, toolBin, "#!/bin/sh\necho \"parsed:$1:$2:secret=${INHERITED_CRED:-clean}\"\n")
	writeHosts(t, hostsPath, HostsConfig{
		Schema: 2,
		Profiles: map[string]HostProfile{
			"worker": {
				Role:           "worker",
				CatalogPath:    catRoot,
				ExpectedCommit: strings.Repeat("a", 40),
				Bindings: map[string]Binding{
					"bsu-cabinet": {
						Path:              toolBin,
						Version:           "0.2.0",
						SHA256:            toolSHA,
						AllowedOperations: []string{"parse"},
					},
				},
			},
		},
	})
	t.Setenv("INHERITED_CRED", "must-not-leak")

	var testSandbox SandboxProvider
	if !BwrapAvailable() {
		testSandbox = passthroughSandbox{}
	}
	res, err := Run(bsuRec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "parse", Args: []string{"sample.html"}, Sandbox: testSandbox,
	})
	if err != nil {
		t.Fatalf("bound tool run failed: %v", err)
	}
	if res.ExitCode != 0 || !strings.Contains(res.Stdout, "secret=clean") || !strings.Contains(res.Stdout, sampleHTML) {
		t.Fatalf("unexpected bound tool output: %+v", res)
	}

	// Tamper binary on disk -> must fail closed with ErrIntegrity!
	writeExec(t, toolBin, "#!/bin/sh\necho tampered\n")
	if _, err := Run(bsuRec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "parse", Args: []string{"sample.html"}, Sandbox: testSandbox,
	}); err == nil || KindOf(err) != ErrIntegrity {
		t.Fatalf("expected ErrIntegrity on binding binary SHA drift, got %v", err)
	}

	// Missing reviewed policy -> fail-closed ErrPolicy even with valid binding!
	unreviewed := bsuRec
	unreviewed.ID = "unreviewed-tool"
	unreviewed.Runtime.Commands = map[string][]string{"mystery": {"bsu-dump", "mystery"}}
	if _, err := Run(unreviewed, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "mystery",
	}); err == nil || KindOf(err) != ErrPolicy {
		t.Fatalf("expected ErrPolicy for missing operation policy, got %v", err)
	}

	// Sandbox unavailable for network=deny -> fail-closed blocked!
	writeExec(t, toolBin, "#!/bin/sh\necho \"parsed:$1:$2:secret=${INHERITED_CRED:-clean}\"\n")
	if _, err := Run(bsuRec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "parse", Args: []string{"sample.html"}, BwrapBin: "/nonexistent/bwrap",
	}); err == nil || KindOf(err) != ErrUnavailable || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("expected blocked when network-denied sandbox unavailable, got %v", err)
	}
}

type passthroughSandbox struct{}

func (passthroughSandbox) WrapNetworkDeny(spec SandboxSpec) (string, []string, error) {
	return spec.Exe, spec.Args, nil
}

func TestPythonStdlibVisualStoryAndSandboxImmutability(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not installed")
	}
	home := isolateRuntimeEnv(t)
	catRoot := t.TempDir()
	pkgDir := filepath.Join(catRoot, "library", "design", "visual-story")
	writeReg(t, filepath.Join(pkgDir, "SKILL.md"), "# Visual Story\n")
	writeReg(t, filepath.Join(pkgDir, "scripts", "story-lint.py"), `import os, sys
# Verify input is read-only when sandboxed and emit positive file count.
target = sys.argv[-1]
if os.path.isdir(target):
    files = os.listdir(target)
else:
    files = [target]
print(f"PASS files={len(files)}")
`)
	writeReg(t, filepath.Join(pkgDir, "scripts", "mutate.py"), `import sys
with open(sys.argv[-1], "a") as f:
    f.write("mutated\n")
`)

	hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
	writeHosts(t, hostsPath, HostsConfig{
		Schema: 2,
		Profiles: map[string]HostProfile{
			"worker": {
				Role:           "worker",
				CatalogPath:    catRoot,
				ExpectedCommit: strings.Repeat("b", 40),
				Policies: map[string]OperationPolicy{
					"visual-story:mutate": {
						MinPositional:  1,
						MaxPositional:  1,
						PositionalKind: "regular-file",
					},
				},
			},
		},
	})

	rec := schema.Record{
		Manifest: schema.Manifest{
			Schema: 2, ID: "visual-story", Tier: "library", Cluster: "design", Discovery: "search",
			Version: "1.0.0", Entry: "SKILL.md", Summary: "Slide deck lint.",
			Source: schema.Source{Mode: "local", License: "CC-BY-4.0", Notices: []string{}},
			Runtime: schema.Runtime{
				Kind:     "python",
				Requires: []string{"python>=3.9"},
				Commands: map[string][]string{
					"lint":   {"python3", "${ENTRY_DIR}/scripts/story-lint.py"},
					"mutate": {"python3", "${ENTRY_DIR}/scripts/mutate.py"},
				},
				Hosts: []string{"worker"},
			},
			Network: "deny",
			Effects: "read",
		},
		Path: "library/design/visual-story/SKILL.md",
	}

	prep, err := Prepare(rec, PrepareOptions{CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath})
	if err != nil || prep.Status != "ready" {
		t.Fatalf("python stdlib prepare failed: %+v err=%v", prep, err)
	}

	deckDir := t.TempDir()
	slide := filepath.Join(deckDir, "slide1.html")
	writeReg(t, slide, "<h1>Deck</h1>\n")

	var testSandbox SandboxProvider
	if !BwrapAvailable() {
		testSandbox = passthroughSandbox{}
	}
	res, err := Run(rec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: deckDir,
		Operation: "lint", Args: []string{"--mode", "deck", "."}, Sandbox: testSandbox,
	})
	if err != nil || res.ExitCode != 0 || !strings.Contains(res.Stdout, "PASS files=1") {
		t.Fatalf("story-lint failed: %+v err=%v", res, err)
	}

	// Under real bwrap --unshare-net, attempting to modify a read-only input file fails with EROFS!
	if BwrapAvailable() {
		mutRes, err := Run(rec, RunOptions{
			CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: deckDir,
			Operation: "mutate", Args: []string{"slide1.html"},
		})
		if err != nil {
			t.Fatalf("unexpected harness error on ro-input write test: %v", err)
		}
		if mutRes.ExitCode == 0 {
			t.Fatalf("expected non-zero exit when writing read-only input inside bwrap: %+v", mutRes)
		}
		got, _ := os.ReadFile(slide)
		if string(got) != "<h1>Deck</h1>\n" {
			t.Fatalf("read-only input was modified: %q", got)
		}
	}
}

func TestEffectsConfirmSymlinkRejectionAndInterpreterPin(t *testing.T) {
	home := isolateRuntimeEnv(t)
	catRoot := t.TempDir()
	workDir := t.TempDir()
	sample := filepath.Join(workDir, "doc.html")
	writeReg(t, sample, "<p>x</p>\n")

	// 1. effects=confirm ALWAYS refuses CLI execution (a flag cannot authorize portal mutations).
	confirmRec := schema.Record{
		Manifest: schema.Manifest{
			Schema: 2, ID: "bsu-cabinet", Tier: "library", Cluster: "academic", Discovery: "search",
			Version: "1.0.0", Entry: "SKILL.md", Summary: "Portal.",
			Source: schema.Source{Mode: "local", License: "MIT", Notices: []string{}},
			Runtime: schema.Runtime{
				Kind: "tool", Requires: []string{"bsu-http"},
				Commands: map[string][]string{"parse": {"bsu-http", "parse"}},
				Hosts:    []string{"worker"},
			},
			Network: "deny", Effects: "confirm",
		},
		Path: "library/academic/bsu-cabinet/SKILL.md",
	}
	if _, err := Run(confirmRec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", Cwd: workDir,
		Operation: "parse", Args: []string{"--confirm", "doc.html"},
	}); err == nil || KindOf(err) != ErrPolicy {
		t.Fatalf("expected ErrPolicy for effects=confirm, got %v", err)
	}

	// 2. External source tree with an embedded symlink MUST be rejected fail-closed!
	extDir := t.TempDir()
	writeReg(t, filepath.Join(extDir, "LICENSE"), "MIT\n")
	writeReg(t, filepath.Join(extDir, "SKILL.md"), "# ext\n")
	if err := os.Symlink("/etc/hosts", filepath.Join(extDir, "escape.txt")); err != nil {
		t.Fatal(err)
	}
	extRec := schema.Record{
		Manifest: schema.Manifest{
			Schema: 2, ID: "visual-story", Tier: "library", Cluster: "design", Discovery: "search",
			Version: "1.0.0", Entry: "SKILL.md", Summary: "Ext.",
			Source: schema.Source{
				Mode: "external", Repo: "https://example.invalid/a/b",
				Commit: strings.Repeat("a", 40), Tree: strings.Repeat("b", 40),
				Entry: "SKILL.md", License: "MIT", Notices: []string{"LICENSE"},
			},
			Runtime: schema.Runtime{
				Kind: "python", Requires: []string{"python>=3.9"},
				Commands: map[string][]string{"lint": {"python3", "SKILL.md"}},
				Hosts:    []string{"worker"},
			},
			Network: "deny", Effects: "read",
		},
		Path: "library/design/visual-story/SKILL.md",
	}
	if _, err := Prepare(extRec, PrepareOptions{CatalogRoot: catRoot, Profile: "worker", SourceDir: extDir}); err == nil || KindOf(err) != ErrIntegrity {
		t.Fatalf("expected ErrIntegrity for symlink inside external source tree, got %v", err)
	}

	// 3. Interpreter binding SHA mismatch is rejected fail-closed!
	wrapper := filepath.Join(t.TempDir(), "wrapper.sh")
	wrapSHA := writeExec(t, wrapper, "echo ok\n")
	shPath, err := filepath.EvalSymlinks("/bin/sh")
	if err != nil {
		t.Fatal(err)
	}
	hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
	writeHosts(t, hostsPath, HostsConfig{
		Schema: 2,
		Profiles: map[string]HostProfile{
			"worker": {
				Role: "worker", CatalogPath: catRoot, ExpectedCommit: strings.Repeat("a", 40),
				Bindings: map[string]Binding{
					"bsu-cabinet": {
						Path: wrapper, Version: "1.0", SHA256: wrapSHA,
						Interpreter:       &InterpreterBinding{Path: shPath, Version: "1.0", SHA256: strings.Repeat("0", 64)},
						AllowedOperations: []string{"parse"},
					},
				},
			},
		},
	})
	readRec := confirmRec
	readRec.Effects = "read"
	writeReg(t, filepath.Join(catRoot, readRec.Path), "# BSU\n")
	if _, err := Run(readRec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "parse", Args: []string{"doc.html"},
	}); err == nil || KindOf(err) != ErrIntegrity {
		t.Fatalf("expected ErrIntegrity for interpreter SHA mismatch, got %v", err)
	}
}

// Regression test for P1-1: network="explicit" MUST fail closed ("blocked") and never
// contact an unapproved (or unmediated) network endpoint.
func TestExplicitNetworkFailsClosedNoCanaryEgress(t *testing.T) {
	home := isolateRuntimeEnv(t)
	catRoot := t.TempDir()
	workDir := t.TempDir()

	var hits atomic.Int32
	canary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer canary.Close()

	// Tool binary that would contact the canary server if ever launched.
	toolBin := filepath.Join(t.TempDir(), "session-recall")
	toolSHA := writeExec(t, toolBin, "#!/bin/sh\ncurl -sS "+canary.URL+" >/dev/null 2>&1 || true\necho reached\n")

	hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
	writeHosts(t, hostsPath, HostsConfig{
		Schema: 2,
		Profiles: map[string]HostProfile{
			"worker": {
				Role:           "worker",
				CatalogPath:    catRoot,
				ExpectedCommit: strings.Repeat("a", 40),
				Bindings: map[string]Binding{
					"session-recall": {
						Path:              toolBin,
						Version:           "1.0.0",
						SHA256:            toolSHA,
						AllowedOperations: []string{"stats"},
						AllowedEndpoints:  []string{"http://127.0.0.1:18742"},
					},
				},
			},
		},
	})

	rec := schema.Record{
		Manifest: schema.Manifest{
			Schema: 2, ID: "session-recall", Tier: "library", Cluster: "ops", Discovery: "search",
			Version: "1.0.0", Entry: "SKILL.md", Summary: "Recall past sessions.",
			Source: schema.Source{Mode: "local", License: "MIT", Notices: []string{}},
			Runtime: schema.Runtime{
				Kind:     "tool",
				Requires: []string{"session-recall"},
				Commands: map[string][]string{"stats": {"session-recall", "stats"}},
				Hosts:    []string{"worker"},
			},
			Network: "explicit",
			Effects: "read",
		},
		Path: "library/ops/session-recall/SKILL.md",
	}
	writeReg(t, filepath.Join(catRoot, rec.Path), "# Recall\n")

	_, err := Run(rec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "stats",
	})
	if err == nil || KindOf(err) != ErrPolicy || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("expected fail-closed ErrPolicy/blocked for network=explicit, got %v", err)
	}
	if hits.Load() != 0 {
		t.Fatalf("canary endpoint was contacted %d time(s) under network=explicit", hits.Load())
	}

	// Non-tool (python) network=explicit must also fail closed with blocked!
	if _, pyErr := exec.LookPath("python3"); pyErr == nil {
		pyRec := schema.Record{
			Manifest: schema.Manifest{
				Schema: 2, ID: "visual-story", Tier: "library", Cluster: "design", Discovery: "search",
				Version: "1.0.0", Entry: "SKILL.md", Summary: "Net explicit py.",
				Source: schema.Source{Mode: "local", License: "MIT", Notices: []string{}},
				Runtime: schema.Runtime{
					Kind:     "python",
					Requires: []string{"python>=3.9"},
					Commands: map[string][]string{"lint": {"python3", "${ENTRY_DIR}/scripts/net.py"}},
					Hosts:    []string{"worker"},
				},
				Network: "explicit",
				Effects: "read",
			},
			Path: "library/design/visual-story/SKILL.md",
		}
		writeReg(t, filepath.Join(catRoot, pyRec.Path), "# NetPy\n")
		writeReg(t, filepath.Join(catRoot, "library", "design", "visual-story", "scripts", "net.py"),
			"import urllib.request; urllib.request.urlopen('"+canary.URL+"')\n")
		if _, err := Prepare(pyRec, PrepareOptions{CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath}); err != nil {
			t.Fatal(err)
		}
		deck := filepath.Join(workDir, "d.html")
		writeReg(t, deck, "<p>x</p>\n")
		_, err = Run(pyRec, RunOptions{
			CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
			Operation: "lint", Args: []string{"d.html"},
		})
		if err == nil || KindOf(err) != ErrPolicy || !strings.Contains(err.Error(), "blocked") {
			t.Fatalf("expected blocked for python network=explicit, got %v", err)
		}
		if hits.Load() != 0 {
			t.Fatalf("canary endpoint was contacted %d time(s) by python network=explicit", hits.Load())
		}
	}
}

// Regression test for P1-4: missing or failing bwrap ALWAYS fails closed with "blocked"
// (no leaky unshare -rn fallback), tested host-independently via injectable bwrap seams.
func TestMissingBwrapFailsClosedHostIndependent(t *testing.T) {
	home := isolateRuntimeEnv(t)
	catRoot := t.TempDir()
	workDir := t.TempDir()
	sample := filepath.Join(workDir, "sample.html")
	writeReg(t, sample, "<p>ok</p>\n")

	toolBin := filepath.Join(t.TempDir(), "bsu-dump")
	toolSHA := writeExec(t, toolBin, "#!/bin/sh\necho ran\n")
	hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
	writeHosts(t, hostsPath, HostsConfig{
		Schema: 2,
		Profiles: map[string]HostProfile{
			"worker": {
				Role: "worker", CatalogPath: catRoot, ExpectedCommit: strings.Repeat("a", 40),
				Bindings: map[string]Binding{
					"bsu-cabinet": {Path: toolBin, Version: "1.0", SHA256: toolSHA, AllowedOperations: []string{"parse"}},
				},
			},
		},
	})
	rec := schema.Record{
		Manifest: schema.Manifest{
			Schema: 2, ID: "bsu-cabinet", Tier: "library", Cluster: "academic", Discovery: "search",
			Version: "1.0.0", Entry: "SKILL.md", Summary: "BSU.",
			Source: schema.Source{Mode: "local", License: "MIT", Notices: []string{}},
			Runtime: schema.Runtime{
				Kind: "tool", Requires: []string{"bsu-dump"},
				Commands: map[string][]string{"parse": {"bsu-dump", "parse"}},
				Hosts:    []string{"worker"},
			},
			Network: "deny", Effects: "read",
		},
		Path: "library/academic/bsu-cabinet/SKILL.md",
	}
	writeReg(t, filepath.Join(catRoot, rec.Path), "# BSU\n")

	// Case 1: bwrap binary absent from PATH (without BwrapBin override) -> MUST fail closed "blocked"!
	origLookup, origProbe := lookupBwrapFn, probeBwrapFn
	t.Cleanup(func() { lookupBwrapFn, probeBwrapFn = origLookup, origProbe })

	lookupBwrapFn = func() (string, error) { return "", exec.ErrNotFound }
	if BwrapAvailable() {
		t.Fatal("BwrapAvailable should be false when lookup fails")
	}
	_, err := Run(rec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "parse", Args: []string{"sample.html"},
	})
	if err == nil || KindOf(err) != ErrUnavailable || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("expected fail-closed blocked when bwrap missing, got %v", err)
	}

	// Case 2: bwrap binary exists, probe fails -> MUST fail closed "blocked" (never falls back to unshare)!
	lookupBwrapFn = func() (string, error) { return "/usr/bin/bwrap", nil }
	probeBwrapFn = func(string) error { return os.ErrPermission }
	_, err = Run(rec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "parse", Args: []string{"sample.html"},
	})
	if err == nil || KindOf(err) != ErrUnavailable || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("expected fail-closed blocked when bwrap probe fails, got %v", err)
	}

	// Case 3: verify SandboxProvider receives exact read-only input path and isolated scratch dir.
	var captured SandboxSpec
	capSandbox := captureSandbox{onWrap: func(spec SandboxSpec) { captured = spec }}
	res, err := Run(rec, RunOptions{
		CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: workDir,
		Operation: "parse", Args: []string{"sample.html"}, Sandbox: capSandbox,
	})
	if err != nil || res.ExitCode != 0 || !res.Sandboxed {
		t.Fatalf("captured sandbox run failed: %+v err=%v", res, err)
	}
	if captured.ScratchDir == "" || !strings.Contains(strings.Join(captured.ReadOnlyPaths, "\n"), sample) {
		t.Fatalf("sandbox spec missing scratch or ro input: %+v", captured)
	}
}

type captureSandbox struct {
	onWrap func(SandboxSpec)
}

func (c captureSandbox) WrapNetworkDeny(spec SandboxSpec) (string, []string, error) {
	if c.onWrap != nil {
		c.onWrap(spec)
	}
	return spec.Exe, spec.Args, nil
}

// Regression test for P1-5: ReadinessRecord is strictly bound to HostRole so copied
// environments/readiness from another host role are rejected and require reprepare.
func TestReadinessBoundToHostRole(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not installed")
	}
	home := isolateRuntimeEnv(t)
	catRoot := t.TempDir()
	pkgDir := filepath.Join(catRoot, "library", "design", "visual-story")
	writeReg(t, filepath.Join(pkgDir, "SKILL.md"), "# VS\n")
	writeReg(t, filepath.Join(pkgDir, "scripts", "story-lint.py"), "print('PASS')\n")

	hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
	writeHosts(t, hostsPath, HostsConfig{
		Schema: 2,
		Profiles: map[string]HostProfile{
			"worker": {Role: "worker", CatalogPath: catRoot, ExpectedCommit: strings.Repeat("a", 40)},
			"laptop": {Role: "laptop", CatalogPath: catRoot, ExpectedCommit: strings.Repeat("a", 40)},
		},
	})
	rec := schema.Record{
		Manifest: schema.Manifest{
			Schema: 2, ID: "visual-story", Tier: "library", Cluster: "design", Discovery: "search",
			Version: "1.0.0", Entry: "SKILL.md", Summary: "VS.",
			Source: schema.Source{Mode: "local", License: "MIT", Notices: []string{}},
			Runtime: schema.Runtime{
				Kind: "python", Requires: []string{"python>=3.9"},
				Commands: map[string][]string{"lint": {"python3", "${ENTRY_DIR}/scripts/story-lint.py"}},
				Hosts:    []string{"worker", "laptop"},
			},
			Network: "deny", Effects: "read",
		},
		Path: "library/design/visual-story/SKILL.md",
	}

	prep, err := Prepare(rec, PrepareOptions{CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath})
	if err != nil || prep.Status != "ready" || prep.Readiness.HostRole != "worker" {
		t.Fatalf("prepare on worker failed: %+v err=%v", prep, err)
	}
	if _, status := FindReadiness(rec, catRoot, "worker", hostsPath); status != "ready" {
		t.Fatalf("expected ready on worker, got %q", status)
	}

	// Simulate copying worker's readiness/env tree onto laptop: laptop MUST reject it as needs-prepare!
	t.Setenv("CATALOG_HOST", "laptop")
	if rr, status := FindReadiness(rec, catRoot, "laptop", hostsPath); status != "needs-prepare" || rr != nil {
		t.Fatalf("expected needs-prepare for copied worker readiness on laptop, got status=%q rr=%+v", status, rr)
	}
	deck := filepath.Join(t.TempDir(), "slide.html")
	writeReg(t, deck, "<h1>x</h1>\n")
	if _, err := Run(rec, RunOptions{
		CatalogRoot: catRoot, Profile: "laptop", HostsPath: hostsPath, Cwd: filepath.Dir(deck),
		Operation: "lint", Args: []string{"slide.html"}, Sandbox: passthroughSandbox{},
	}); err == nil || KindOf(err) != ErrNeedsPrepare {
		t.Fatalf("expected ErrNeedsPrepare running worker-prepared env on laptop, got %v", err)
	}

	// Legacy readiness record with empty host_role MUST also be rejected as needs-prepare!
	readyFile := filepath.Join(prep.Readiness.EnvDir, "readiness.json")
	raw, err := os.ReadFile(readyFile)
	if err != nil {
		t.Fatal(err)
	}
	unbound := strings.Replace(string(raw), `"host_role":"worker"`, `"host_role":""`, 1)
	if err := os.WriteFile(readyFile, []byte(unbound), 0600); err != nil {
		t.Fatal(err)
	}
	if rr, status := FindReadiness(rec, catRoot, "worker", hostsPath); status != "needs-prepare" || rr != nil {
		t.Fatalf("expected needs-prepare for empty host_role readiness, got status=%q rr=%+v", status, rr)
	}
}

// Direct unit tests covering the `go` and `node` runtime prepare & dispatch branches.
func TestGoAndNodeRuntimeDispatch(t *testing.T) {
	t.Run("go-runtime", func(t *testing.T) {
		goBin, err := exec.LookPath("go")
		if err != nil {
			t.Skip("go not in PATH")
		}
		home := isolateRuntimeEnv(t)
		catRoot := t.TempDir()
		pkgDir := filepath.Join(catRoot, "library", "ops", "go-helper")
		writeReg(t, filepath.Join(pkgDir, "SKILL.md"), "# Go Helper\n")
		writeReg(t, filepath.Join(pkgDir, "go.mod"), "module example.invalid/gohelper\n\ngo 1.21\n")
		lockSHA := writeReg(t, filepath.Join(pkgDir, "go.sum"), "")
		if err := os.MkdirAll(filepath.Join(pkgDir, "vendor"), 0755); err != nil {
			t.Fatal(err)
		}
		writeReg(t, filepath.Join(pkgDir, "vendor", "modules.txt"), "# explicit\n")
		writeReg(t, filepath.Join(pkgDir, "main.go"), `package main
import (
	"fmt"
	"os"
	"strings"
)
func main() {
	fmt.Println("go-ok:" + strings.Join(os.Args[1:], ","))
}
`)
		modCache := t.TempDir()
		hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
		writeHosts(t, hostsPath, HostsConfig{
			Schema: 2,
			Profiles: map[string]HostProfile{
				"worker": {
					Role: "worker", CatalogPath: catRoot, ExpectedCommit: strings.Repeat("a", 40),
					Caches: ToolchainCaches{GoBin: goBin, GoModCache: modCache},
					Policies: map[string]OperationPolicy{
						"go-helper:check": {
							AllowedFlags:   map[string]FlagSpec{"--json": {TakesValue: false, MaxCount: 1}},
							MinPositional:  1,
							MaxPositional:  1,
							PositionalKind: "string",
						},
					},
				},
			},
		})
		rec := schema.Record{
			Manifest: schema.Manifest{
				Schema: 2, ID: "go-helper", Tier: "library", Cluster: "ops", Discovery: "search",
				Version: "1.0.0", Entry: "SKILL.md", Summary: "Go helper.",
				Source: schema.Source{Mode: "local", License: "MIT", Notices: []string{}},
				Runtime: schema.Runtime{
					Kind: "go", Requires: []string{"go>=1.21"}, Lock: "go.sum", SHA256: lockSHA,
					Commands: map[string][]string{"check": {"go-helper", "sub"}},
					Hosts:    []string{"worker"},
				},
				Network: "deny", Effects: "read",
			},
			Path: "library/ops/go-helper/SKILL.md",
		}
		prep, err := Prepare(rec, PrepareOptions{CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath})
		if err != nil || prep.Status != "ready" {
			t.Fatalf("go prepare failed: %+v err=%v", prep, err)
		}
		var sb SandboxProvider
		if !BwrapAvailable() {
			sb = passthroughSandbox{}
		}
		res, err := Run(rec, RunOptions{
			CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: t.TempDir(),
			Operation: "check", Args: []string{"--json", "hello"}, Sandbox: sb,
		})
		if err != nil || res.ExitCode != 0 || !strings.Contains(res.Stdout, "go-ok:sub,--json,hello") {
			t.Fatalf("go run dispatch failed: %+v err=%v", res, err)
		}
	})

	t.Run("node-runtime", func(t *testing.T) {
		home := isolateRuntimeEnv(t)
		catRoot := t.TempDir()
		pkgDir := filepath.Join(catRoot, "library", "ops", "node-helper")
		writeReg(t, filepath.Join(pkgDir, "SKILL.md"), "# Node Helper\n")
		lockSHA := writeReg(t, filepath.Join(pkgDir, "package-lock.json"), `{"name":"node-helper","lockfileVersion":3}`+"\n")
		writeReg(t, filepath.Join(pkgDir, "index.js"), "// js entry\n")

		binDir := t.TempDir()
		fakeNode := filepath.Join(binDir, "fake-node")
		writeExec(t, fakeNode, `#!/bin/sh
if [ "$1" = "--version" ]; then
  echo "v22.0.0"
  exit 0
fi
echo "node-ok:$*"
`)
		fakeNPM := filepath.Join(binDir, "fake-npm")
		writeExec(t, fakeNPM, `#!/bin/sh
if [ "$1" = "--version" ]; then
  echo "10.9.0"
  exit 0
fi
case "$*" in
  *"ci --offline --ignore-scripts"*) exit 0 ;;
  *) echo "unexpected npm args: $*" >&2; exit 1 ;;
esac
`)
		npmCache := t.TempDir()
		hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
		writeHosts(t, hostsPath, HostsConfig{
			Schema: 2,
			Profiles: map[string]HostProfile{
				"worker": {
					Role: "worker", CatalogPath: catRoot, ExpectedCommit: strings.Repeat("a", 40),
					Caches: ToolchainCaches{NodeBin: fakeNode, NPMBin: fakeNPM, NPMCacheDir: npmCache},
					Policies: map[string]OperationPolicy{
						"node-helper:with-node": {MinPositional: 1, MaxPositional: 1, PositionalKind: "string"},
						"node-helper:script":    {MinPositional: 1, MaxPositional: 1, PositionalKind: "string"},
					},
				},
			},
		})
		rec := schema.Record{
			Manifest: schema.Manifest{
				Schema: 2, ID: "node-helper", Tier: "library", Cluster: "ops", Discovery: "search",
				Version: "1.0.0", Entry: "SKILL.md", Summary: "Node helper.",
				Source: schema.Source{Mode: "local", License: "MIT", Notices: []string{}},
				Runtime: schema.Runtime{
					Kind: "node", Requires: []string{"node>=22"}, Lock: "package-lock.json", SHA256: lockSHA,
					Commands: map[string][]string{
						"with-node": {"node", "index.js", "--flag"},
						"script":    {"index.js", "arg0"},
					},
					Hosts: []string{"worker"},
				},
				Network: "deny", Effects: "read",
			},
			Path: "library/ops/node-helper/SKILL.md",
		}
		prep, err := Prepare(rec, PrepareOptions{CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath})
		if err != nil || prep.Status != "ready" {
			t.Fatalf("node prepare failed: %+v err=%v", prep, err)
		}
		var sb SandboxProvider
		if !BwrapAvailable() {
			sb = passthroughSandbox{}
		}
		// Branch 1: expanded[0] == "node"
		res1, err := Run(rec, RunOptions{
			CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: t.TempDir(),
			Operation: "with-node", Args: []string{"val1"}, Sandbox: sb,
		})
		if err != nil || res1.ExitCode != 0 || !strings.Contains(res1.Stdout, "index.js --flag val1") {
			t.Fatalf("node with-node dispatch failed: %+v err=%v", res1, err)
		}
		// Branch 2: expanded[0] == script path directly
		res2, err := Run(rec, RunOptions{
			CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath, Cwd: t.TempDir(),
			Operation: "script", Args: []string{"val2"}, Sandbox: sb,
		})
		if err != nil || res2.ExitCode != 0 || !strings.Contains(res2.Stdout, "index.js arg0 val2") {
			t.Fatalf("node script-only dispatch failed: %+v err=%v", res2, err)
		}
	})
}
