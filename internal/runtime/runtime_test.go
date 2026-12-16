package runtime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
