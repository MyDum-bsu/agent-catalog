package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MyDum-bsu/agent-catalog/internal/doctor"
	"github.com/MyDum-bsu/agent-catalog/internal/runtime"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	catsync "github.com/MyDum-bsu/agent-catalog/internal/sync"
)

func TestCLIRuntimePrepareAndRun(t *testing.T) {
	root := testRoot(t)
	home := os.Getenv("HOME")
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("CATALOG_HOST", "worker")

	// Configure a tool package (bsu-cabinet) in the test catalog root.
	pkgDir := filepath.Join(root, "library", "academic", "bsu-cabinet")
	m := schema.Manifest{
		Schema:    2,
		ID:        "bsu-cabinet",
		Tier:      "library",
		Cluster:   "academic",
		Discovery: "search",
		Version:   "1.0.0",
		Entry:     "SKILL.md",
		Summary:   "BSU teacher portal.",
		Aliases:   []string{"bsu"},
		Tags:      schema.Tags{EN: []string{"bsu portal"}, RU: []string{"бгу кабинет"}},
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
	}
	rawM, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(pkgDir, "catalog.json"), string(rawM))
	write(t, filepath.Join(pkgDir, "SKILL.md"), "---\nname: bsu-cabinet\ndescription: BSU teacher portal.\n---\n# BSU\n")
	write(t, filepath.Join(pkgDir, "INDEX.md"), "# bsu-cabinet\n- [SKILL.md](SKILL.md)\n- [catalog.json](catalog.json)\n")
	write(t, filepath.Join(root, "library", "academic", "INDEX.md"),
		read(t, filepath.Join(root, "library", "academic", "INDEX.md"))+"- [bsu-cabinet](bsu-cabinet/INDEX.md)\n")

	sample := filepath.Join(t.TempDir(), "table.html")
	write(t, sample, "<table></table>\n")

	// 1. Missing binding -> fail closed exit 4 (unavailable) with needs-binding!
	out := invoke(t, unavailable, "", "run", "bsu-cabinet", "parse", "--", sample)
	if !strings.Contains(out, "needs-binding") {
		t.Fatalf("expected needs-binding, got %s", out)
	}

	// 2. Disabled deploy helper -> fail closed exit 5 (integrity/policy)!
	out = invoke(t, integrity, "", "run", "bsu-cabinet", "deploy")
	if !strings.Contains(out, "disabled") {
		t.Fatalf("expected disabled deploy helper refusal, got %s", out)
	}

	// 3. Provision hosts.json binding -> prepare succeeds and show reports ready!
	toolBin := filepath.Join(t.TempDir(), "bsu-dump")
	toolBody := "#!/bin/sh\necho ok:$1:$2\n"
	if err := os.WriteFile(toolBin, []byte(toolBody), 0755); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(toolBody))
	hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
	cfg := runtime.HostsConfig{
		Schema: 2,
		Profiles: map[string]runtime.HostProfile{
			"worker": {
				Role:           "worker",
				CatalogPath:    root,
				ExpectedCommit: strings.Repeat("a", 40),
				Bindings: map[string]runtime.Binding{
					"bsu-cabinet": {
						Path:              toolBin,
						Version:           "0.2.0",
						SHA256:            hex.EncodeToString(sum[:]),
						AllowedOperations: []string{"parse"},
					},
				},
			},
		},
	}
	rawCfg, _ := json.Marshal(cfg)
	write(t, hostsPath, string(rawCfg))
	_ = os.Chmod(hostsPath, 0600)

	prepOut := invoke(t, 0, "", "prepare", "bsu-cabinet", "--profile", "worker", "--json")
	if !strings.Contains(prepOut, `"status":"ready"`) {
		t.Fatalf("prepare output: %s", prepOut)
	}
	showOut := invoke(t, 0, "", "show", "bsu-cabinet")
	if !strings.Contains(showOut, "Readiness: ready") {
		t.Fatalf("show did not report ready after binding: %s", showOut)
	}

	// 4. Disallowed flag policy check runs unconditionally on ALL hosts (before sandbox)!
	invoke(t, integrity, "", "run", "bsu-cabinet", "parse", "--profile", "worker", "--", "--evil", sample)

	// 5. Execute through CLI with real bwrap (when available on Linux host)!
	if runtime.BwrapAvailable() {
		runOut := invoke(t, 0, "", "run", "bsu-cabinet", "parse", "--profile", "worker", "--json", "--", sample)
		var res runtime.RunResult
		if err := json.Unmarshal([]byte(runOut), &res); err != nil {
			t.Fatalf("decode run JSON: %v\n%s", err, runOut)
		}
		if res.ExitCode != 0 || !res.Sandboxed || !strings.Contains(res.Stdout, "ok:parse:"+sample) {
			t.Fatalf("unexpected CLI run result: %+v", res)
		}
	}
}

func TestCLISyncReleasePromoteAndDoctorJSON(t *testing.T) {
	root := gitFixture(t)
	home := os.Getenv("HOME")
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("CATALOG_HOST", "worker")

	head := gitTest(t, root, "rev-parse", "HEAD")

	// Generate ephemeral release signing keypair & fake binary.
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	privFile := filepath.Join(t.TempDir(), "priv.key")
	pubFile := filepath.Join(t.TempDir(), "pub.ed25519")
	if err := os.WriteFile(privFile, []byte(base64.StdEncoding.EncodeToString(priv.Seed())+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pubFile, []byte(base64.StdEncoding.EncodeToString(pub)+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cliBin := filepath.Join(t.TempDir(), "catalog-bin")
	if err := os.WriteFile(cliBin, []byte("#!/bin/sh\necho ok\n"), 0755); err != nil {
		t.Fatal(err)
	}

	descPath := filepath.Join(home, ".local", "state", "darkfactory", "releases", "agent-catalog-latest.json")
	stageDir := filepath.Join(home, ".local", "share", "agent-catalog", "releases")

	// 1. catalog release promote --json
	promOut := invoke(t, 0, "", "release", "promote",
		"--root", root,
		"--binary", cliBin,
		"--key-file", privFile,
		"--pubkey-file", pubFile,
		"--descriptor", descPath,
		"--stage-dir", stageDir,
		"--json",
	)
	var prom catsync.PromoteResult
	if err := json.Unmarshal([]byte(promOut), &prom); err != nil {
		t.Fatalf("decode promote JSON: %v\n%s", err, promOut)
	}
	if prom.Descriptor.ReleaseSeq != 1 || prom.Descriptor.Commit != head {
		t.Fatalf("unexpected promote result: %+v", prom)
	}

	// Write hosts.json pointing to the signed release descriptor.
	hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
	cfg := runtime.HostsConfig{
		Schema: 2,
		Profiles: map[string]runtime.HostProfile{
			"worker": {
				Role:                  "worker",
				CatalogPath:           root,
				ExpectedCommit:        head,
				ReleaseDescriptorPath: descPath,
				TrustedPubkeyPath:     pubFile,
				Clients: []runtime.ClientProfile{
					{Client: "agy", Enabled: true, LiveVerified: true, Build: "1.0"},
				},
			},
		},
	}
	rawCfg, _ := json.Marshal(cfg)
	write(t, hostsPath, string(rawCfg))
	_ = os.Chmod(hostsPath, 0600)

	// 2. catalog sync --auto-update --profile worker --json (even from unrelated cwd!)
	t.Chdir(t.TempDir())
	t.Setenv("CATALOG_ROOT", "")
	auOut := invoke(t, 0, "", "sync", "--auto-update", "--profile", "worker", "--hosts", hostsPath, "--json")
	var au catsync.AutoUpdateResult
	if err := json.Unmarshal([]byte(auOut), &au); err != nil {
		t.Fatalf("decode auto-update JSON: %v\n%s", err, auOut)
	}
	if au.Status != "updated" || au.InstalledRevision != head || au.TxID == "" {
		t.Fatalf("unexpected auto-update result: %+v", au)
	}

	// 3. catalog sync --verify --profile worker --json
	verOut := invoke(t, 0, "", "sync", "--verify", "--profile", "worker", "--hosts", hostsPath, "--json")
	var vr catsync.VerifyResult
	if err := json.Unmarshal([]byte(verOut), &vr); err != nil || !vr.OK {
		t.Fatalf("verify failed: %s (err=%v)", verOut, err)
	}

	// 4. catalog doctor --profile worker --json (must report all 21 cells & healthy=true!)
	docOut := invoke(t, 0, "", "doctor", "--root", root, "--profile", "worker", "--hosts", hostsPath, "--json")
	var dr doctor.Report
	if err := json.Unmarshal([]byte(docOut), &dr); err != nil {
		t.Fatalf("decode doctor JSON: %v\n%s", err, docOut)
	}
	if !dr.Healthy || len(dr.Matrix) != 21 || !dr.BudgetOK {
		t.Fatalf("unexpected doctor report: healthy=%v cells=%d budget=%d/%d", dr.Healthy, len(dr.Matrix), dr.StartupTokens, dr.StartupBudget)
	}

	// 5. catalog sync --rollback <txID> --json
	rbOut := invoke(t, 0, "", "sync", "--rollback", au.TxID, "--json")
	var rb catsync.RollbackResult
	if err := json.Unmarshal([]byte(rbOut), &rb); err != nil || rb.Status != "rolled_back" {
		t.Fatalf("rollback failed: %s err=%v", rbOut, err)
	}

	// 6. Reject unknown host profile fail-closed!
	invoke(t, usageError, "", "sync", "--plan", "--profile", "mars", "--hosts", hostsPath)
}
