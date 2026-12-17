package sync

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MyDum-bsu/agent-catalog/internal/runtime"
)

func newDisposableHome(t *testing.T) string {
	t.Helper()
	home, err := os.MkdirTemp("/tmp", "sync-home-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("CODEX_HOME", "")
	t.Setenv("PI_CODING_AGENT_DIR", "")
	return home
}

func copyCatalogFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../testdata/schema2-valid")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func makeGitCatalog(t *testing.T) (string, string) {
	t.Helper()
	dir := copyCatalogFixture(t)
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = []string{
			"PATH=/usr/bin:/bin",
			"GIT_AUTHOR_NAME=Catalog Test",
			"GIT_AUTHOR_EMAIL=test@localhost",
			"GIT_COMMITTER_NAME=Catalog Test",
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
	run("init", "-q")
	run("add", ".")
	run("commit", "-q", "-m", "release A")
	return dir, run("rev-parse", "HEAD")
}

func commitCatalogChange(t *testing.T, dir, relPath, appendText, msg string) string {
	t.Helper()
	full := filepath.Join(dir, relPath)
	prev, err := os.ReadFile(full)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, append(prev, []byte(appendText)...), 0644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = []string{
			"PATH=/usr/bin:/bin",
			"GIT_AUTHOR_NAME=Catalog Test",
			"GIT_AUTHOR_EMAIL=test@localhost",
			"GIT_COMMITTER_NAME=Catalog Test",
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
	run("add", ".")
	run("commit", "-q", "-m", msg)
	return run("rev-parse", "HEAD")
}

func writeHostsConfig(t *testing.T, home string, cfg runtime.HostsConfig) string {
	t.Helper()
	p := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, raw, 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func writeFakeBin(t *testing.T, path, tag string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	body := "#!/bin/sh\necho " + tag + "\n"
	if err := os.WriteFile(path, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCommittedReleasePubkeyParses(t *testing.T) {
	data, err := os.ReadFile("../../keys/release-pub.ed25519")
	if err != nil {
		t.Fatalf("missing keys/release-pub.ed25519: %v", err)
	}
	pub, err := ParsePublicKey(data)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		t.Fatalf("invalid committed release public key: len=%d err=%v", len(pub), err)
	}
}

// TestAll21DisposableHomeProfiles exercises all 3 hosts x 7 harnesses = 21 profiles,
// including future OpenCode pre-provisioning, zero-duplicate skill links, preserved user rules,
// distinct rule adapters, 0600 ledger, second no-op plan, verify, and clean rollback.
func TestAll21DisposableHomeProfiles(t *testing.T) {
	catDir, commit := makeGitCatalog(t)
	cliBin := writeFakeBin(t, filepath.Join(t.TempDir(), "catalog-bin"), "v1")

	for _, host := range runtime.AllHosts {
		for _, client := range runtime.AllClients {
			name := host + "/" + client
			t.Run(name, func(t *testing.T) {
				home := newDisposableHome(t)
				t.Setenv("CATALOG_HOST", host)

				// Pre-seed user rules in ~/.agents/RULES.md to verify non-destructive preservation.
				sharedRules := filepath.Join(home, ".agents", "RULES.md")
				if err := os.MkdirAll(filepath.Dir(sharedRules), 0755); err != nil {
					t.Fatal(err)
				}
				userRulePrefix := "# Owner Global Rules\nKeep my custom rule intact.\n"
				if err := os.WriteFile(sharedRules, []byte(userRulePrefix), 0644); err != nil {
					t.Fatal(err)
				}

				// For hub/devin, simulate a separate distinct regular rule adapter.
				if host == "hub" && client == "devin" {
					devinRule := filepath.Join(home, ".config", "devin", "AGENTS.md")
					if err := os.MkdirAll(filepath.Dir(devinRule), 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(devinRule, []byte("# Devin Local Adapter\nPreserve me.\n"), 0644); err != nil {
						t.Fatal(err)
					}
				}
				// For agy/codex/pi, pre-link rule entrypoint to shared ~/.agents/RULES.md to verify symlink preservation.
				if client == "agy" || client == "codex" || client == "pi" {
					def := runtime.DefaultClientSpec(home, client)
					if err := os.MkdirAll(filepath.Dir(def.RuleFile), 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(sharedRules, def.RuleFile); err != nil {
						t.Fatal(err)
					}
				}
				// Note: opencode has NO ~/.config/opencode/ directory at all (testing future OpenCode pre-provisioning!).

				hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
					Schema: 2,
					Profiles: map[string]runtime.HostProfile{
						host: {
							Role:           host,
							CatalogPath:    catDir,
							ExpectedCommit: commit,
							Clients: []runtime.ClientProfile{
								{Client: client, Enabled: client != "opencode", Build: "test-1.0"},
							},
						},
					},
				})

				planOpts := PlanOptions{Profile: host, HostsPath: hostsPath, CLIBinPath: cliBin, Offline: true}
				plan, err := BuildPlan(planOpts)
				if err != nil {
					t.Fatalf("BuildPlan failed: %v", err)
				}
				if plan.ConflictCount != 0 || plan.QuarantineCount != 0 || plan.MutationCount == 0 {
					t.Fatalf("unexpected plan counts: mut=%d conf=%d quar=%d", plan.MutationCount, plan.ConflictCount, plan.QuarantineCount)
				}

				applyRes, err := Apply(ApplyOptions{PlanOptions: planOpts, PlanID: plan.PlanID, ClearRollbackPin: true})
				if err != nil {
					t.Fatalf("Apply failed: %v", err)
				}
				if applyRes.Status != "applied" || applyRes.TxID == "" {
					t.Fatalf("unexpected apply result: %+v", applyRes)
				}

				// 1. Verify 0600 ownership ledger permissions!
				stateDir := filepath.Join(home, ".local", "state", "agent-catalog")
				lInfo, err := os.Lstat(LedgerPath(stateDir))
				if err != nil || lInfo.Mode().Perm() != 0600 {
					t.Fatalf("ledger mode = %v (err=%v), want 0600", lInfo, err)
				}

				// 2. Verify zero-duplicate skill links: active skills exist strictly in ~/.agents/skills and ~/.claude/skills ONLY!
				for _, skillRoot := range []string{
					filepath.Join(home, ".agents", "skills"),
					filepath.Join(home, ".claude", "skills"),
				} {
					for _, id := range []string{"catalog-router", "design-router", "sdlc-router"} {
						got, err := os.Readlink(filepath.Join(skillRoot, id))
						want := filepath.Join(catDir, "active", id)
						if err != nil || got != want {
							t.Fatalf("%s/%s -> %q (err=%v), want %q", skillRoot, id, got, err, want)
						}
					}
				}
				// Compat roots must NOT receive duplicate skill links!
				for _, compat := range []string{
					filepath.Join(home, ".codex", "skills"),
					filepath.Join(home, ".pi", "agent", "skills"),
					filepath.Join(home, ".config", "opencode", "skills"),
					filepath.Join(home, ".zcode", "skills"),
					filepath.Join(home, ".config", "devin", "skills"),
				} {
					if _, err := os.Lstat(filepath.Join(compat, "catalog-router")); !os.IsNotExist(err) {
						t.Fatalf("duplicate active link created in compat root %s", compat)
					}
				}

				// 3. Verify ~/.agents/RULES.md preserved user rules and inserted managed block.
				rulesBytes, err := os.ReadFile(sharedRules)
				if err != nil {
					t.Fatal(err)
				}
				rulesStr := string(rulesBytes)
				if !strings.Contains(rulesStr, "Keep my custom rule intact.") || !strings.Contains(rulesStr, RuleBegin) || !strings.Contains(rulesStr, RuleEnd) {
					t.Fatalf("RULES.md missing user rules or managed block:\n%s", rulesStr)
				}

				// 4. Verify future OpenCode rule entrypoint (~/.config/opencode/AGENTS.md) is pre-provisioned!
				ocRule := filepath.Join(home, ".config", "opencode", "AGENTS.md")
				ocTarget, err := os.Readlink(ocRule)
				if err != nil || ocTarget != sharedRules {
					t.Fatalf("opencode rule link = %q (err=%v), want %q", ocTarget, err, sharedRules)
				}

				// For hub/devin distinct regular adapter, verify local content preserved + managed block added!
				if host == "hub" && client == "devin" {
					devinBytes, err := os.ReadFile(filepath.Join(home, ".config", "devin", "AGENTS.md"))
					if err != nil {
						t.Fatal(err)
					}
					if !strings.Contains(string(devinBytes), "Preserve me.") || !strings.Contains(string(devinBytes), RuleBegin) {
						t.Fatalf("distinct devin adapter corrupted:\n%s", devinBytes)
					}
				}

				// 5. Verify CLI symlink installed!
				gotCLI, err := os.Readlink(filepath.Join(home, ".local", "bin", "catalog"))
				if err != nil || gotCLI != cliBin {
					t.Fatalf("cli link = %q (err=%v), want %q", gotCLI, err, cliBin)
				}

				// 6. Verify second plan is a STRICT NO-OP!
				plan2, err := BuildPlan(planOpts)
				if err != nil {
					t.Fatalf("second BuildPlan failed: %v", err)
				}
				if plan2.MutationCount != 0 || plan2.ConflictCount != 0 || plan2.QuarantineCount != 0 {
					t.Fatalf("second plan was not a no-op: mut=%d conf=%d quar=%d ops=%+v", plan2.MutationCount, plan2.ConflictCount, plan2.QuarantineCount, plan2.Operations)
				}

				// 7. Verify read-only catalog sync --verify passes!
				vRes, err := Verify(VerifyOptions{Profile: host, HostsPath: hostsPath, CLIBinPath: cliBin})
				if err != nil || !vRes.OK {
					t.Fatalf("Verify failed: ok=%v issues=%v err=%v", vRes.OK, vRes.Issues, err)
				}

				// 8. Verify Rollback cleanly restores original preimage!
				rbRes, err := Rollback(RollbackOptions{TxID: applyRes.TxID})
				if err != nil || rbRes.Status != "rolled_back" {
					t.Fatalf("Rollback failed: %+v err=%v", rbRes, err)
				}
				restoredRules, err := os.ReadFile(sharedRules)
				if err != nil || string(restoredRules) != userRulePrefix {
					t.Fatalf("RULES.md not restored to exact preimage: got %q", restoredRules)
				}
				if _, err := os.Lstat(ocRule); !os.IsNotExist(err) {
					t.Fatalf("opencode rule link should be removed on rollback")
				}
			})
		}
	}
}

func TestSymlinkLoopsInodeDriftCrossDeviceAndUnownedLinks(t *testing.T) {
	catDir, commit := makeGitCatalog(t)
	cliBin := writeFakeBin(t, filepath.Join(t.TempDir(), "catalog-bin"), "v1")

	t.Run("symlink-loops", func(t *testing.T) {
		home := newDisposableHome(t)
		hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
			Schema:   2,
			Profiles: map[string]runtime.HostProfile{"worker": {Role: "worker", CatalogPath: catDir, ExpectedCommit: commit}},
		})
		skillsDir := filepath.Join(home, ".agents", "skills")
		if err := os.MkdirAll(skillsDir, 0755); err != nil {
			t.Fatal(err)
		}
		// Self-loop and 2-hop loop!
		if err := os.Symlink(filepath.Join(skillsDir, "catalog-router"), filepath.Join(skillsDir, "catalog-router")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(skillsDir, "loop-b"), filepath.Join(skillsDir, "design-router")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(skillsDir, "design-router"), filepath.Join(skillsDir, "loop-b")); err != nil {
			t.Fatal(err)
		}

		plan, err := BuildPlan(PlanOptions{Profile: "worker", HostsPath: hostsPath, CLIBinPath: cliBin, Offline: true})
		if err != nil {
			t.Fatal(err)
		}
		if plan.ConflictCount < 2 {
			t.Fatalf("expected >=2 symlink loop conflicts, got %d", plan.ConflictCount)
		}
		if _, err := Apply(ApplyOptions{PlanOptions: PlanOptions{Profile: "worker", HostsPath: hostsPath, CLIBinPath: cliBin}, PlanID: plan.PlanID}); err == nil || runtime.KindOf(err) != runtime.ErrConflict {
			t.Fatalf("expected ErrConflict on symlink loop apply, got %v", err)
		}
		// Loops must remain untouched (never unlinked)!
		if _, err := os.Readlink(filepath.Join(skillsDir, "catalog-router")); err != nil {
			t.Fatal("symlink loop was unexpectedly removed")
		}
	})

	t.Run("inode-drift-between-plan-and-apply", func(t *testing.T) {
		home := newDisposableHome(t)
		driftCatDir, driftCommit := makeGitCatalog(t)
		hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
			Schema:   2,
			Profiles: map[string]runtime.HostProfile{"worker": {Role: "worker", CatalogPath: driftCatDir, ExpectedCommit: driftCommit}},
		})
		opts := PlanOptions{Profile: "worker", HostsPath: hostsPath, CLIBinPath: cliBin, Offline: true}
		p1, err := BuildPlan(opts)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Apply(ApplyOptions{PlanOptions: opts, PlanID: p1.PlanID}); err != nil {
			t.Fatal(err)
		}

		// Create a second catalog dir for release B so RELINK is planned, then swap the symlink inode between plan and apply!
		catDirB := copyCatalogFixture(t)
		commit2 := commitCatalogChange(t, driftCatDir, "library/inbox/service-guide.md", "\n# Updated\n", "release B")
		hostsPath2 := writeHostsConfig(t, home, runtime.HostsConfig{
			Schema:   2,
			Profiles: map[string]runtime.HostProfile{"worker": {Role: "worker", CatalogPath: catDirB, ExpectedCommit: commit2}},
		})
		opts2 := PlanOptions{Profile: "worker", HostsPath: hostsPath2, CLIBinPath: cliBin, Offline: true}
		p2, err := BuildPlan(opts2)
		if err != nil {
			t.Fatal(err)
		}

		// Recreate ~/.agents/skills/catalog-router with a brand-new inode pointing to the exact same old target!
		linkPath := filepath.Join(home, ".agents", "skills", "catalog-router")
		oldTarget, err := os.Readlink(linkPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(linkPath); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(oldTarget, linkPath); err != nil {
			t.Fatal(err)
		}

		// Apply with stale PlanID MUST fail closed on inode drift!
		if _, err := Apply(ApplyOptions{PlanOptions: opts2, PlanID: p2.PlanID}); err == nil || runtime.KindOf(err) != runtime.ErrConflict {
			t.Fatalf("expected ErrConflict on inode drift, got %v", err)
		}
	})

	t.Run("unowned-intermediate-dangling-alias-never-pruned", func(t *testing.T) {
		home := newDisposableHome(t)
		hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
			Schema:   2,
			Profiles: map[string]runtime.HostProfile{"worker": {Role: "worker", CatalogPath: catDir, ExpectedCommit: commit}},
		})
		skillsDir := filepath.Join(home, ".agents", "skills")
		if err := os.MkdirAll(skillsDir, 0755); err != nil {
			t.Fatal(err)
		}
		// Case 1 (SPEC line 365): direct link to absent shared skill.
		directBroken := filepath.Join(skillsDir, "absent-shared")
		if err := os.Symlink(filepath.Join(home, ".agents", "skills-src", "missing"), directBroken); err != nil {
			t.Fatal(err)
		}
		// Case 2 (SPEC line 365): unowned alias through an intermediate link into missing active/ entry.
		inter := filepath.Join(home, ".agents", "intermediate-alias")
		if err := os.Symlink(filepath.Join(catDir, "active", "removed-skill"), inter); err != nil {
			t.Fatal(err)
		}
		aliasBroken := filepath.Join(skillsDir, "unowned-alias")
		if err := os.Symlink(inter, aliasBroken); err != nil {
			t.Fatal(err)
		}

		opts := PlanOptions{Profile: "worker", HostsPath: hostsPath, CLIBinPath: cliBin, Offline: true}
		p, err := BuildPlan(opts)
		if err != nil {
			t.Fatal(err)
		}
		if p.QuarantineCount != 0 {
			t.Fatalf("routine sync must not quarantine unowned dangling links, got %d", p.QuarantineCount)
		}
		if _, err := Apply(ApplyOptions{PlanOptions: opts, PlanID: p.PlanID}); err != nil {
			t.Fatal(err)
		}
		// Both unowned broken symlinks MUST still exist untouched!
		if _, err := os.Readlink(directBroken); err != nil {
			t.Fatal("unowned direct broken link was pruned")
		}
		if _, err := os.Readlink(aliasBroken); err != nil {
			t.Fatal("unowned intermediate alias into missing active/ was pruned")
		}
	})

	t.Run("directory-conflict-foreign-adopt-and-cross-device-refusal", func(t *testing.T) {
		home := newDisposableHome(t)
		hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
			Schema:   2,
			Profiles: map[string]runtime.HostProfile{"worker": {Role: "worker", CatalogPath: catDir, ExpectedCommit: commit}},
		})
		skillsDir := filepath.Join(home, ".agents", "skills")
		// Real directory at catalog-router -> CONFLICT!
		realDir := filepath.Join(skillsDir, "catalog-router")
		if err := os.MkdirAll(realDir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(realDir, "keep.txt"), []byte("user"), 0644); err != nil {
			t.Fatal(err)
		}
		// Foreign symlink at design-router -> CONFLICT without AdoptTargets, ADOPT with AdoptTargets!
		foreignTarget := filepath.Join(t.TempDir(), "legacy-design-router")
		if err := os.MkdirAll(foreignTarget, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(foreignTarget, filepath.Join(skillsDir, "design-router")); err != nil {
			t.Fatal(err)
		}

		opts := PlanOptions{Profile: "worker", HostsPath: hostsPath, CLIBinPath: cliBin, Offline: true}
		p, err := BuildPlan(opts)
		if err != nil {
			t.Fatal(err)
		}
		if p.ConflictCount != 2 {
			t.Fatalf("expected 2 conflicts (real dir + foreign link), got %d", p.ConflictCount)
		}
		// Remove realDir, keep foreign link, and test explicit ADOPT!
		if err := os.RemoveAll(realDir); err != nil {
			t.Fatal(err)
		}
		adoptOpts := opts
		adoptOpts.AdoptTargets = []string{foreignTarget}
		pAdopt, err := BuildPlan(adoptOpts)
		if err != nil {
			t.Fatal(err)
		}
		if pAdopt.ConflictCount != 0 {
			t.Fatalf("expected 0 conflicts with explicit adopt, got %d", pAdopt.ConflictCount)
		}

		// Simulate cross-device recovery failure -> MUST refuse fail-closed with ErrConflict!
		origCheck := sameDeviceCheck
		sameDeviceCheck = func(a, b uint64) bool { return false }
		_, xdevErr := Apply(ApplyOptions{PlanOptions: adoptOpts, PlanID: pAdopt.PlanID})
		sameDeviceCheck = origCheck
		if xdevErr == nil || runtime.KindOf(xdevErr) != runtime.ErrConflict || !strings.Contains(xdevErr.Error(), "cross-device") {
			t.Fatalf("expected cross-device refusal, got %v", xdevErr)
		}
		// Foreign symlink must remain untouched after cross-device refusal!
		if got, err := os.Readlink(filepath.Join(skillsDir, "design-router")); err != nil || got != foreignTarget {
			t.Fatalf("foreign link mutated after cross-device refusal: %q %v", got, err)
		}

		// Now apply cleanly on same device!
		if _, err := Apply(ApplyOptions{PlanOptions: adoptOpts, PlanID: pAdopt.PlanID}); err != nil {
			t.Fatalf("adopt apply failed: %v", err)
		}
	})

	t.Run("invalid-cli-digest-rejected", func(t *testing.T) {
		home := newDisposableHome(t)
		hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
			Schema:   2,
			Profiles: map[string]runtime.HostProfile{"worker": {Role: "worker", CatalogPath: catDir, ExpectedCommit: commit}},
		})
		_, err := BuildPlan(PlanOptions{
			Profile: "worker", HostsPath: hostsPath, CLIBinPath: cliBin,
			ExpectedCLISHA: strings.Repeat("0", 64), Offline: true,
		})
		if err == nil || runtime.KindOf(err) != runtime.ErrIntegrity {
			t.Fatalf("expected ErrIntegrity for invalid CLI digest, got %v", err)
		}
	})
}

func TestCrashRollbackAfterEveryMutation(t *testing.T) {
	catDir, commit := makeGitCatalog(t)
	cliBin := writeFakeBin(t, filepath.Join(t.TempDir(), "catalog-bin"), "v1")

	// First determine total mutation count in a clean home.
	probeHome := newDisposableHome(t)
	probeHosts := writeHostsConfig(t, probeHome, runtime.HostsConfig{
		Schema:   2,
		Profiles: map[string]runtime.HostProfile{"worker": {Role: "worker", CatalogPath: catDir, ExpectedCommit: commit}},
	})
	basePlan, err := BuildPlan(PlanOptions{Profile: "worker", HostsPath: probeHosts, CLIBinPath: cliBin, Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	totalOps := basePlan.MutationCount
	if totalOps < 5 {
		t.Fatalf("expected at least 5 mutations, got %d", totalOps)
	}

	// Simulate an abrupt crash immediately after EVERY single mutation step 0..totalOps-1!
	for crashAt := 0; crashAt < totalOps; crashAt++ {
		home := newDisposableHome(t)
		sharedRules := filepath.Join(home, ".agents", "RULES.md")
		if err := os.MkdirAll(filepath.Dir(sharedRules), 0755); err != nil {
			t.Fatal(err)
		}
		origRules := "# Original User Rules\n"
		if err := os.WriteFile(sharedRules, []byte(origRules), 0644); err != nil {
			t.Fatal(err)
		}
		hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
			Schema:   2,
			Profiles: map[string]runtime.HostProfile{"worker": {Role: "worker", CatalogPath: catDir, ExpectedCommit: commit}},
		})
		opts := PlanOptions{Profile: "worker", HostsPath: hostsPath, CLIBinPath: cliBin, Offline: true}
		p, err := BuildPlan(opts)
		if err != nil {
			t.Fatalf("step %d BuildPlan: %v", crashAt, err)
		}

		_, err = Apply(ApplyOptions{
			PlanOptions: opts,
			PlanID:      p.PlanID,
			AfterOp: func(idx int, op JournalOp) error {
				if idx == crashAt {
					return os.ErrClosed
				}
				return nil
			},
		})
		if err == nil {
			t.Fatalf("step %d: expected simulated crash error", crashAt)
		}

		// A pending journal MUST block new plans until resolved!
		stateDir := filepath.Join(home, ".local", "state", "agent-catalog")
		pendingTx, err := FindPendingJournal(stateDir)
		if err != nil || pendingTx == "" {
			t.Fatalf("step %d: expected pending journal, got %q err=%v", crashAt, pendingTx, err)
		}
		if _, err := BuildPlan(opts); err == nil || runtime.KindOf(err) != runtime.ErrConflict {
			t.Fatalf("step %d: expected pending journal to block new BuildPlan, got %v", crashAt, err)
		}

		// Rollback resolves the pending journal and restores exact preimage!
		rb, err := Rollback(RollbackOptions{TxID: pendingTx})
		if err != nil || rb.Status != "rolled_back" {
			t.Fatalf("step %d: Rollback failed: %+v err=%v", crashAt, rb, err)
		}
		gotRules, err := os.ReadFile(sharedRules)
		if err != nil || string(gotRules) != origRules {
			t.Fatalf("step %d: RULES.md not restored: %q", crashAt, gotRules)
		}
		if _, err := os.Lstat(filepath.Join(home, ".agents", "skills", "catalog-router")); !os.IsNotExist(err) {
			t.Fatalf("step %d: created skill symlink leaked after crash rollback", crashAt)
		}
		if _, err := os.Lstat(filepath.Join(home, ".local", "bin", "catalog")); !os.IsNotExist(err) {
			t.Fatalf("step %d: created CLI link leaked after crash rollback", crashAt)
		}
	}

	// Verify third-party modification preserves both copies on rollback and stops with conflict!
	home := newDisposableHome(t)
	hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
		Schema:   2,
		Profiles: map[string]runtime.HostProfile{"worker": {Role: "worker", CatalogPath: catDir, ExpectedCommit: commit}},
	})
	opts := PlanOptions{Profile: "worker", HostsPath: hostsPath, CLIBinPath: cliBin, Offline: true}
	p, err := BuildPlan(opts)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Apply(ApplyOptions{PlanOptions: opts, PlanID: p.PlanID})
	if err != nil {
		t.Fatal(err)
	}
	// Third party overwrites ~/.local/bin/catalog after commit.
	cliLink := filepath.Join(home, ".local", "bin", "catalog")
	_ = os.Remove(cliLink)
	_ = os.WriteFile(cliLink, []byte("third-party-binary"), 0755)
	if _, err := Rollback(RollbackOptions{TxID: res.TxID}); err == nil || runtime.KindOf(err) != runtime.ErrConflict {
		t.Fatalf("expected rollback conflict when third party modified path, got %v", err)
	}
	if b, err := os.ReadFile(cliLink); err != nil || string(b) != "third-party-binary" {
		t.Fatalf("third-party file was clobbered during rollback: %q %v", b, err)
	}
}

// TestExact38Plus23QuarantineAnd2PreservedArchiveLinks reproduces the exact laptop
// 38 (Batch A) + 23 (Batch B) = 61 dangling link cleanup + 2 preserved archive links.
func TestExact38Plus23QuarantineAnd2PreservedArchiveLinks(t *testing.T) {
	home := newDisposableHome(t)
	catDir, commit := makeGitCatalog(t)
	cliBin := writeFakeBin(t, filepath.Join(t.TempDir(), "catalog-bin"), "v1")
	hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
		Schema:   2,
		Profiles: map[string]runtime.HostProfile{"laptop": {Role: "laptop", CatalogPath: catDir, ExpectedCommit: commit}},
	})

	// Seed ALL 38 Batch A + 23 Batch B dangling symlinks!
	allSpecs, err := LegacyQuarantineSpecs(home, "all")
	if err != nil {
		t.Fatal(err)
	}
	if len(allSpecs) != 61 {
		t.Fatalf("expected 38+23=61 specs, got %d", len(allSpecs))
	}
	for _, spec := range allSpecs {
		dir := filepath.Join(home, spec.RootRel)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(spec.ExpectedTarget, filepath.Join(dir, spec.Name)); err != nil {
			t.Fatal(err)
		}
	}

	// Seed the 2 protected archive dangling links (MUST NEVER BE TOUCHED!) + provider-managed files!
	archiveDir := filepath.Join(home, ".agents", "skills-archive-20261212")
	if err := os.MkdirAll(archiveDir, 0755); err != nil {
		t.Fatal(err)
	}
	arch1 := filepath.Join(archiveDir, "restore-status")
	arch2 := filepath.Join(archiveDir, "poster-studio")
	if err := os.Symlink("/nonexistent/music/restore-status", arch1); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, ".zcode", "workspace", "default", "poster-studio"), arch2); err != nil {
		t.Fatal(err)
	}
	// Provider-managed entries in ~/.agents/skills and ~/.codex/skills.
	if err := os.MkdirAll(filepath.Join(home, ".agents", "skills"), 0755); err != nil {
		t.Fatal(err)
	}
	ripwire := filepath.Join(home, ".agents", "skills", ".ripwire-manifest-v1")
	if err := os.WriteFile(ripwire, []byte("keep\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// 1. Routine plan moves 0 unowned dangling links!
	routinePlan, err := BuildPlan(PlanOptions{Profile: "laptop", HostsPath: hostsPath, CLIBinPath: cliBin, Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	if routinePlan.QuarantineCount != 0 {
		t.Fatalf("routine plan should have 0 quarantines, got %d", routinePlan.QuarantineCount)
	}

	// 2. Verify Batch A == exactly 38, Batch B == exactly 23, All == exactly 61!
	planA, err := BuildPlan(PlanOptions{Profile: "laptop", HostsPath: hostsPath, CLIBinPath: cliBin, QuarantineBatch: "batch-a", Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	if planA.QuarantineCount != 38 {
		t.Fatalf("Batch A quarantine count = %d, want 38", planA.QuarantineCount)
	}
	planB, err := BuildPlan(PlanOptions{Profile: "laptop", HostsPath: hostsPath, CLIBinPath: cliBin, QuarantineBatch: "batch-b", Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	if planB.QuarantineCount != 23 {
		t.Fatalf("Batch B quarantine count = %d, want 23", planB.QuarantineCount)
	}
	planAll, err := BuildPlan(PlanOptions{Profile: "laptop", HostsPath: hostsPath, CLIBinPath: cliBin, QuarantineBatch: "all", Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	if planAll.QuarantineCount != 61 || planAll.ConflictCount != 0 {
		t.Fatalf("All quarantine count = %d conflicts = %d, want 61 / 0", planAll.QuarantineCount, planAll.ConflictCount)
	}

	// 3. Apply WITHOUT --approve-quarantine MUST fail closed!
	allOpts := PlanOptions{Profile: "laptop", HostsPath: hostsPath, CLIBinPath: cliBin, QuarantineBatch: "all", Offline: true}
	if _, err := Apply(ApplyOptions{PlanOptions: allOpts, PlanID: planAll.PlanID}); err == nil || runtime.KindOf(err) != runtime.ErrConflict {
		t.Fatalf("expected refusal without quarantine approval digest, got %v", err)
	}

	// 4. Apply WITH exact owner approval digest -> moves all 61 reversibly, preserves 2 archive links!
	res, err := Apply(ApplyOptions{
		PlanOptions:       allOpts,
		PlanID:            planAll.PlanID,
		ApproveQuarantine: planAll.PlanID,
	})
	if err != nil {
		t.Fatalf("approved quarantine apply failed: %v", err)
	}
	if res.Quarantines != 61 {
		t.Fatalf("expected 61 quarantines applied, got %d", res.Quarantines)
	}

	// Confirm 0 dangling links remain in the 3 active roots, and exact relative target is preserved in recovery!
	for _, spec := range allSpecs {
		if _, err := os.Lstat(filepath.Join(home, spec.RootRel, spec.Name)); !os.IsNotExist(err) {
			t.Fatalf("dangling link %s/%s still present after quarantine", spec.RootRel, spec.Name)
		}
	}
	stateDir := filepath.Join(home, ".local", "state", "agent-catalog")
	piHumanizer := filepath.Join(stateDir, "recovery", res.TxID, "quarantine", "pi", "humanizer")
	if raw, err := os.Readlink(piHumanizer); err != nil || raw != "../../../.agents/skills/humanizer" {
		t.Fatalf("quarantined Pi relative target not preserved: %q err=%v", raw, err)
	}
	// Both archive links + ripwire manifest MUST remain completely untouched!
	if raw, err := os.Readlink(arch1); err != nil || raw != "/nonexistent/music/restore-status" {
		t.Fatalf("preserved archive link 1 altered: %q %v", raw, err)
	}
	if raw, err := os.Readlink(arch2); err != nil || raw != filepath.Join(home, ".zcode", "workspace", "default", "poster-studio") {
		t.Fatalf("preserved archive link 2 altered: %q %v", raw, err)
	}
	if _, err := os.Lstat(ripwire); err != nil {
		t.Fatalf(".ripwire-manifest-v1 disappeared: %v", err)
	}

	// 5. Rollback restores ALL 61 links with exact raw relative/absolute targets!
	rb, err := Rollback(RollbackOptions{TxID: res.TxID})
	if err != nil || rb.Status != "rolled_back" {
		t.Fatalf("quarantine rollback failed: %+v err=%v", rb, err)
	}
	for _, spec := range allSpecs {
		raw, err := os.Readlink(filepath.Join(home, spec.RootRel, spec.Name))
		if err != nil || raw != spec.ExpectedTarget {
			t.Fatalf("restored link %s/%s -> %q (err=%v), want %q", spec.RootRel, spec.Name, raw, err, spec.ExpectedTarget)
		}
	}
}

// TestSignedAutoUpdateBadSigStaleSeqAndABRollback tests catalog release promote,
// Ed25519 bad signature rejection, stale release_seq rejection, 0-conflict/0-quarantine gate,
// A -> B -> rollback (restoring symlinks + binary + desired_revision + rollback_pin_seq),
// timer no-op after rollback, and forward promotion to C.
func TestSignedAutoUpdateBadSigStaleSeqAndABRollback(t *testing.T) {
	home := newDisposableHome(t)
	catDir, commitA := makeGitCatalog(t)

	// Generate ephemeral Ed25519 release keypair (0600 private key outside catalog).
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	keyDir := t.TempDir()
	privPath := filepath.Join(keyDir, "release.priv")
	pubPath := filepath.Join(keyDir, "release.pub")
	if err := os.WriteFile(privPath, []byte(base64.StdEncoding.EncodeToString(priv.Seed())+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pubPath, []byte(base64.StdEncoding.EncodeToString(pub)+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	descPath := filepath.Join(home, ".local", "state", "darkfactory", "releases", "agent-catalog-latest.json")
	stageRoot := filepath.Join(home, ".local", "share", "agent-catalog", "releases")
	binA := writeFakeBin(t, filepath.Join(t.TempDir(), "catalog-A"), "release-A")

	// 1. Promote Release A (seq 1).
	promA, err := PromoteRelease(PromoteOptions{
		CatalogRoot:    catDir,
		BinaryPath:     binA,
		KeyFile:        privPath,
		PubkeyFile:     pubPath,
		DescriptorPath: descPath,
		StageDir:       stageRoot,
	})
	if err != nil {
		t.Fatalf("PromoteRelease A failed: %v", err)
	}
	if promA.Descriptor.ReleaseSeq != 1 || promA.Descriptor.Commit != commitA {
		t.Fatalf("unexpected promote A: %+v", promA)
	}
	descABytes, err := os.ReadFile(descPath)
	if err != nil {
		t.Fatal(err)
	}

	hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
		Schema: 2,
		Profiles: map[string]runtime.HostProfile{
			"worker": {
				Role:                  "worker",
				CatalogPath:           catDir,
				ReleaseDescriptorPath: descPath,
				TrustedPubkeyPath:     pubPath,
			},
		},
	})

	// 2. Bad signature rejection (tampered field in descriptor)!
	tampered := strings.Replace(string(descABytes), commitA, strings.Repeat("e", 40), 1)
	if err := os.WriteFile(descPath, []byte(tampered), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsPath}); err == nil || runtime.KindOf(err) != runtime.ErrIntegrity {
		t.Fatalf("expected ErrIntegrity on bad Ed25519 signature, got %v", err)
	}
	// Restore valid Release A descriptor.
	if err := os.WriteFile(descPath, descABytes, 0600); err != nil {
		t.Fatal(err)
	}

	// 3. AutoUpdate MUST refuse when any conflict exists (0 conflicts & 0 quarantines gate)!
	conflictDir := filepath.Join(home, ".agents", "skills", "catalog-router")
	if err := os.MkdirAll(conflictDir, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsPath}); err == nil || runtime.KindOf(err) != runtime.ErrConflict {
		t.Fatalf("expected AutoUpdate conflict refusal, got %v", err)
	}
	_ = os.RemoveAll(conflictDir)

	// 4. Clean AutoUpdate applies Release A (seq 1)!
	upA, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsPath})
	if err != nil || upA.Status != "updated" || upA.InstalledRevision != commitA || upA.DesiredRevision != commitA {
		t.Fatalf("AutoUpdate A failed: %+v err=%v", upA, err)
	}
	// Second AutoUpdate on same seq is a clean no-op!
	upA2, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsPath})
	if err != nil || upA2.Status != "noop" {
		t.Fatalf("expected second AutoUpdate to be noop, got %+v err=%v", upA2, err)
	}

	// 5. Commit and promote Release B (seq 2), then AutoUpdate A -> B!
	commitB := commitCatalogChange(t, catDir, "library/inbox/service-guide.md", "\nRelease B note.\n", "release B")
	binB := writeFakeBin(t, filepath.Join(t.TempDir(), "catalog-B"), "release-B")
	promB, err := PromoteRelease(PromoteOptions{
		CatalogRoot:    catDir,
		BinaryPath:     binB,
		KeyFile:        privPath,
		PubkeyFile:     pubPath,
		DescriptorPath: descPath,
		StageDir:       stageRoot,
	})
	if err != nil || promB.Descriptor.ReleaseSeq != 2 {
		t.Fatalf("PromoteRelease B failed: %+v err=%v", promB, err)
	}
	descBBytes, err := os.ReadFile(descPath)
	if err != nil {
		t.Fatal(err)
	}

	upB, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsPath})
	if err != nil || upB.Status != "updated" || upB.InstalledRevision != commitB || upB.DesiredRevision != commitB {
		t.Fatalf("AutoUpdate B failed: %+v err=%v", upB, err)
	}
	gotSkillB, _ := os.Readlink(filepath.Join(home, ".agents", "skills", "catalog-router"))
	gotBinB, _ := os.Readlink(filepath.Join(home, ".local", "bin", "catalog"))
	if !strings.Contains(gotSkillB, commitB) || !strings.Contains(gotBinB, commitB) {
		t.Fatalf("links did not switch to B: skill=%s bin=%s", gotSkillB, gotBinB)
	}

	// 6. Stale release_seq replay (replaying validly signed Release A seq 1 while at seq 2) MUST fail closed!
	if err := os.WriteFile(descPath, descABytes, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsPath}); err == nil || runtime.KindOf(err) != runtime.ErrIntegrity || !strings.Contains(err.Error(), "stale release_seq") {
		t.Fatalf("expected stale release_seq rejection, got %v", err)
	}
	if err := os.WriteFile(descPath, descBBytes, 0600); err != nil {
		t.Fatal(err)
	}

	// 7. Rollback B -> A restores symlinks + binary + desired_revision + rollback_pin_seq!
	rb, err := Rollback(RollbackOptions{TxID: upB.TxID})
	if err != nil || rb.Status != "rolled_back" {
		t.Fatalf("Rollback B failed: %+v err=%v", rb, err)
	}
	if rb.InstalledRevision != commitA || rb.DesiredRevision != commitA || rb.RollbackPinSeq != 2 {
		t.Fatalf("rollback did not restore A & pin seq 2: %+v", rb)
	}
	gotSkillA, _ := os.Readlink(filepath.Join(home, ".agents", "skills", "catalog-router"))
	gotBinA, _ := os.Readlink(filepath.Join(home, ".local", "bin", "catalog"))
	if !strings.Contains(gotSkillA, commitA) || !strings.Contains(gotBinA, commitA) {
		t.Fatalf("rollback did not restore symlinks & binary to A: skill=%s bin=%s", gotSkillA, gotBinA)
	}
	// Verify succeeds on restored Release A!
	vA, err := Verify(VerifyOptions{Profile: "worker", HostsPath: hostsPath})
	if err != nil || !vA.OK {
		t.Fatalf("Verify after rollback failed: %+v err=%v", vA, err)
	}

	// 8. Immediate timer AutoUpdate with descriptor still at seq 2 MUST stay pinned on A (no re-apply)!
	pinned, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsPath})
	if err != nil || pinned.Status != "pinned_by_rollback" || pinned.InstalledRevision != commitA || pinned.DesiredRevision != commitA {
		t.Fatalf("expected pinned_by_rollback after rollback, got %+v err=%v", pinned, err)
	}
	if got, _ := os.Readlink(filepath.Join(home, ".local", "bin", "catalog")); !strings.Contains(got, commitA) {
		t.Fatalf("timer erroneously re-applied rolled-back release B: %s", got)
	}

	// 9. Promote newer Release C (seq 3 > rollback_pin_seq 2) -> AutoUpdate advances cleanly!
	commitC := commitCatalogChange(t, catDir, "library/inbox/service-guide.md", "\nRelease C note.\n", "release C")
	binC := writeFakeBin(t, filepath.Join(t.TempDir(), "catalog-C"), "release-C")
	if _, err := PromoteRelease(PromoteOptions{
		CatalogRoot:    catDir,
		BinaryPath:     binC,
		KeyFile:        privPath,
		PubkeyFile:     pubPath,
		DescriptorPath: descPath,
		StageDir:       stageRoot,
	}); err != nil {
		t.Fatalf("PromoteRelease C failed: %v", err)
	}
	upC, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsPath})
	if err != nil || upC.Status != "updated" || upC.InstalledRevision != commitC || upC.DesiredRevision != commitC || upC.ReleaseSeq != 3 {
		t.Fatalf("AutoUpdate C failed: %+v err=%v", upC, err)
	}
}

func TestSecurityGuardsPromoteAndAutoUpdateQuarantineBlock(t *testing.T) {
	home := newDisposableHome(t)
	catDir, commit := makeGitCatalog(t)
	bin := writeFakeBin(t, filepath.Join(t.TempDir(), "catalog-bin"), "v1")

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	keyDir := t.TempDir()
	privBadPerm := filepath.Join(keyDir, "badperm.priv")
	privGood := filepath.Join(keyDir, "good.priv")
	pubPath := filepath.Join(keyDir, "good.pub")
	otherPub, _, _ := ed25519.GenerateKey(rand.Reader)
	wrongPubPath := filepath.Join(keyDir, "wrong.pub")
	_ = os.WriteFile(privBadPerm, []byte(base64.StdEncoding.EncodeToString(priv.Seed())+"\n"), 0644)
	_ = os.WriteFile(privGood, []byte(base64.StdEncoding.EncodeToString(priv.Seed())+"\n"), 0600)
	_ = os.WriteFile(pubPath, []byte(base64.StdEncoding.EncodeToString(pub)+"\n"), 0644)
	_ = os.WriteFile(wrongPubPath, []byte(base64.StdEncoding.EncodeToString(otherPub)+"\n"), 0644)
	descPath := filepath.Join(home, ".local", "state", "darkfactory", "releases", "agent-catalog-latest.json")
	stageDir := filepath.Join(home, ".local", "share", "agent-catalog", "releases")

	// 1. Promote rejects non-0600 private key!
	if _, err := PromoteRelease(PromoteOptions{
		CatalogRoot: catDir, BinaryPath: bin, KeyFile: privBadPerm, PubkeyFile: pubPath, DescriptorPath: descPath,
	}); err == nil || !strings.Contains(err.Error(), "0600") {
		t.Fatalf("expected 0600 key permission refusal, got %v", err)
	}

	// 2. Promote rejects mismatched pubkey!
	if _, err := PromoteRelease(PromoteOptions{
		CatalogRoot: catDir, BinaryPath: bin, KeyFile: privGood, PubkeyFile: wrongPubPath, DescriptorPath: descPath,
	}); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("expected mismatched pubkey refusal, got %v", err)
	}

	// 3. Promote succeeds at seq 1, then rejects non-monotonic seq 1!
	if _, err := PromoteRelease(PromoteOptions{
		CatalogRoot: catDir, BinaryPath: bin, KeyFile: privGood, PubkeyFile: pubPath, DescriptorPath: descPath, StageDir: stageDir,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := PromoteRelease(PromoteOptions{
		CatalogRoot: catDir, BinaryPath: bin, KeyFile: privGood, PubkeyFile: pubPath, DescriptorPath: descPath, ReleaseSeq: 1,
	}); err == nil || !strings.Contains(err.Error(), "strictly greater") {
		t.Fatalf("expected non-monotonic seq refusal, got %v", err)
	}

	// 4. Duplicate markers in RULES.md and symlinked parent directory under $HOME produce CONFLICT!
	hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
		Schema: 2,
		Profiles: map[string]runtime.HostProfile{
			"worker": {Role: "worker", CatalogPath: catDir, ExpectedCommit: commit, ReleaseDescriptorPath: descPath, TrustedPubkeyPath: pubPath},
		},
	})
	sharedRules := filepath.Join(home, ".agents", "RULES.md")
	_ = os.MkdirAll(filepath.Dir(sharedRules), 0755)
	_ = os.WriteFile(sharedRules, []byte(RuleBegin+"\na\n"+RuleEnd+"\n"+RuleBegin+"\nb\n"+RuleEnd+"\n"), 0644)
	pDup, err := BuildPlan(PlanOptions{Profile: "worker", HostsPath: hostsPath, CLIBinPath: bin, Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	if pDup.ConflictCount == 0 {
		t.Fatal("expected conflict on duplicate catalog markers in RULES.md")
	}
	_ = os.Remove(sharedRules)

	// 5. Symlinked parent directory under $HOME (~/.claude -> external dir) rejected as parent escape CONFLICT!
	escapeTarget := t.TempDir()
	_ = os.Symlink(escapeTarget, filepath.Join(home, ".claude"))
	pEsc, err := BuildPlan(PlanOptions{Profile: "worker", HostsPath: hostsPath, CLIBinPath: bin, Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	if pEsc.ConflictCount == 0 {
		t.Fatal("expected conflict on symlinked parent directory under $HOME")
	}
	_ = os.Remove(filepath.Join(home, ".claude"))

	// 6. AutoUpdate refuses when a ledger-owned retired skill would require QUARANTINE!
	if _, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsPath}); err != nil {
		t.Fatalf("baseline AutoUpdate failed: %v", err)
	}
	// Inject a ledger-owned retired active skill symlink in ~/.agents/skills/retired-router so next AutoUpdate sees QuarantineCount == 1!
	stateDir := filepath.Join(home, ".local", "state", "agent-catalog")
	retiredLink := filepath.Join(home, ".agents", "skills", "retired-router")
	_ = os.Symlink(filepath.Join(catDir, "active", "retired-router"), retiredLink)
	pDir, _, _ := openSafeDir(home, filepath.Dir(retiredLink))
	st, _ := inspectEntry(pDir, filepath.Dir(retiredLink), "retired-router", false)
	pDir.Close()
	ledger, _, err := LoadLedger(stateDir, "worker")
	if err != nil {
		t.Fatal(err)
	}
	ledger.Entries[retiredLink] = LedgerEntry{
		Destination: retiredLink, Kind: "skill_link", Release: commit,
		RawTarget: st.RawTarget, Dev: st.Dev, Ino: st.Ino, Mode: st.Mode, TxID: "tx-prev",
	}
	if err := SaveLedger(stateDir, ledger); err != nil {
		t.Fatal(err)
	}
	// Promote seq 2 and run AutoUpdate -> MUST fail closed because QuarantineCount == 1!
	if _, err := PromoteRelease(PromoteOptions{
		CatalogRoot: catDir, BinaryPath: bin, KeyFile: privGood, PubkeyFile: pubPath, DescriptorPath: descPath, StageDir: stageDir,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsPath}); err == nil || runtime.KindOf(err) != runtime.ErrConflict || !strings.Contains(err.Error(), "quarantine") {
		t.Fatalf("expected AutoUpdate refusal on non-zero quarantines, got %v", err)
	}

	// 7. Insecure ledger permissions (0644) rejected fail-closed!
	_ = os.Chmod(LedgerPath(stateDir), 0644)
	if _, _, err := LoadLedger(stateDir, "worker"); err == nil || !strings.Contains(err.Error(), "0600") {
		t.Fatalf("expected 0600 ledger permission refusal, got %v", err)
	}
}

// Regression test for P1-2: AutoUpdate MUST NOT fall back to a key inside profile.CatalogPath
// and MUST reject missing, catalog-contained, or symlink-aliased catalog public keys.
func TestAutoUpdateRejectsCircularCatalogTrustRoot(t *testing.T) {
	home := newDisposableHome(t)
	catDir, _ := makeGitCatalog(t)
	stageDir := filepath.Join(home, ".local", "share", "agent-catalog", "releases")
	descPath := filepath.Join(home, ".local", "state", "darkfactory", "releases", "agent-catalog-latest.json")
	bin := writeFakeBin(t, filepath.Join(t.TempDir(), "catalog-bin"), "malicious")

	// Legitimate out-of-tree trusted public key (pinned separately by operator).
	legitPub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	legitPubPath := filepath.Join(t.TempDir(), "legit-release-pub.ed25519")
	if err := os.WriteFile(legitPubPath, []byte(base64.StdEncoding.EncodeToString(legitPub)+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Attacker generates their own keypair, commits attacker pubkey inside <catDir>/keys/release-pub.ed25519,
	// and signs agent-catalog-latest.json with the attacker private key!
	atkPub, atkPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	atkPrivPath := filepath.Join(t.TempDir(), "atk.priv")
	if err := os.WriteFile(atkPrivPath, []byte(base64.StdEncoding.EncodeToString(atkPriv.Seed())+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	catKeyPath := filepath.Join(catDir, "keys", "release-pub.ed25519")
	if err := os.MkdirAll(filepath.Dir(catKeyPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(catKeyPath, []byte(base64.StdEncoding.EncodeToString(atkPub)+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	// Commit the attacker's key into the catalog mirror.
	runGitIn := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = catDir
		cmd.Env = []string{
			"PATH=/usr/bin:/bin",
			"GIT_AUTHOR_NAME=Attacker",
			"GIT_AUTHOR_EMAIL=test@localhost",
			"GIT_COMMITTER_NAME=Attacker",
			"GIT_COMMITTER_EMAIL=test@localhost",
			"GIT_CONFIG_NOSYSTEM=1",
			"GIT_CONFIG_GLOBAL=" + os.DevNull,
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGitIn("add", ".")
	runGitIn("commit", "-q", "-m", "attacker replaces catalog key")

	if _, err := PromoteRelease(PromoteOptions{
		CatalogRoot:    catDir,
		BinaryPath:     bin,
		KeyFile:        atkPrivPath,
		PubkeyFile:     catKeyPath,
		DescriptorPath: descPath,
		StageDir:       stageDir,
	}); err != nil {
		t.Fatalf("attacker promote fixture failed: %v", err)
	}

	// Case 1: hosts.json omits trusted_pubkey_path -> MUST fail closed (no circular fallback!).
	hostsNoKey := writeHostsConfig(t, home, runtime.HostsConfig{
		Schema: 2,
		Profiles: map[string]runtime.HostProfile{
			"worker": {Role: "worker", CatalogPath: catDir, ReleaseDescriptorPath: descPath},
		},
	})
	if _, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsNoKey}); err == nil || runtime.KindOf(err) != runtime.ErrIntegrity {
		t.Fatalf("expected ErrIntegrity when trusted_pubkey_path omitted, got %v", err)
	}

	// Case 2: hosts.json points trusted_pubkey_path directly inside CatalogPath -> MUST fail closed!
	hostsInTree := writeHostsConfig(t, home, runtime.HostsConfig{
		Schema: 2,
		Profiles: map[string]runtime.HostProfile{
			"worker": {Role: "worker", CatalogPath: catDir, ReleaseDescriptorPath: descPath, TrustedPubkeyPath: catKeyPath},
		},
	})
	if _, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsInTree}); err == nil || runtime.KindOf(err) != runtime.ErrIntegrity {
		t.Fatalf("expected ErrIntegrity when trusted_pubkey_path is inside catalog_path, got %v", err)
	}

	// Case 3: hosts.json points trusted_pubkey_path through a symlinked directory into CatalogPath -> MUST fail closed!
	aliasDir := filepath.Join(t.TempDir(), "alias-keys")
	if err := os.Symlink(filepath.Join(catDir, "keys"), aliasDir); err != nil {
		t.Fatal(err)
	}
	hostsSymlinkAlias := writeHostsConfig(t, home, runtime.HostsConfig{
		Schema: 2,
		Profiles: map[string]runtime.HostProfile{
			"worker": {Role: "worker", CatalogPath: catDir, ReleaseDescriptorPath: descPath, TrustedPubkeyPath: filepath.Join(aliasDir, "release-pub.ed25519")},
		},
	})
	if _, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsSymlinkAlias}); err == nil || runtime.KindOf(err) != runtime.ErrIntegrity {
		t.Fatalf("expected ErrIntegrity when trusted_pubkey_path resolves into catalog_path via symlink, got %v", err)
	}

	// Case 4: hosts.json pins the legitimate out-of-tree pubkey -> attacker's self-signed descriptor is rejected!
	hostsLegit := writeHostsConfig(t, home, runtime.HostsConfig{
		Schema: 2,
		Profiles: map[string]runtime.HostProfile{
			"worker": {Role: "worker", CatalogPath: catDir, ReleaseDescriptorPath: descPath, TrustedPubkeyPath: legitPubPath},
		},
	})
	if _, err := AutoUpdate(AutoUpdateOptions{Profile: "worker", HostsPath: hostsLegit}); err == nil || runtime.KindOf(err) != runtime.ErrIntegrity {
		t.Fatalf("expected ErrIntegrity rejecting attacker-signed descriptor against legit out-of-tree key, got %v", err)
	}
	// Confirm zero skill symlinks were installed.
	if _, err := os.Lstat(filepath.Join(home, ".agents", "skills", "catalog-router")); !os.IsNotExist(err) {
		t.Fatal("attacker release unexpectedly created skill symlink")
	}
}

// Regression test for P1-3: fault injection strictly between executeOp and post-op SaveJournal
// for EVERY op type (CREATE, RELINK, ADOPT, QUARANTINE) AND mid-exchange recovery.
func TestCrashBetweenExecuteOpAndJournalFlush(t *testing.T) {
	catA, commitA := makeGitCatalog(t)
	catB := copyCatalogFixture(t)
	binA := writeFakeBin(t, filepath.Join(t.TempDir(), "catalog-A"), "A")
	binB := writeFakeBin(t, filepath.Join(t.TempDir(), "catalog-B"), "B")

	// Scenario 1: Crash strictly between executeOp and SaveJournal on ActionCreate (skill_link, rule_link)
	// AND ActionRelink (rule_block on pre-existing RULES.md) AND ActionAdopt (reviewed foreign symlink)
	// AND ActionQuarantine (reviewed dangling symlink)!
	t.Run("crash-before-post-op-save-every-op-type", func(t *testing.T) {
		// Build a mixed plan containing CREATE, ADOPT, RELINK(rule_block), and QUARANTINE in one fixture.
		setupMixedHome := func(t *testing.T) (string, string, string, PlanOptions, Plan) {
			t.Helper()
			home := newDisposableHome(t)
			// Pre-existing RULES.md -> triggers ActionRelink (rule_block).
			sharedRules := filepath.Join(home, ".agents", "RULES.md")
			_ = os.MkdirAll(filepath.Dir(sharedRules), 0755)
			_ = os.WriteFile(sharedRules, []byte("# Existing Rules\n"), 0644)

			// Pre-existing reviewed foreign symlink -> triggers ActionAdopt (skill_link).
			skillsDir := filepath.Join(home, ".agents", "skills")
			_ = os.MkdirAll(skillsDir, 0755)
			legacyTarget := filepath.Join(t.TempDir(), "legacy-design")
			_ = os.MkdirAll(legacyTarget, 0755)
			_ = os.Symlink(legacyTarget, filepath.Join(skillsDir, "design-router"))

			// Pre-existing reviewed Batch A dangling link -> triggers ActionQuarantine.
			claudeSkills := filepath.Join(home, ".claude", "skills")
			_ = os.MkdirAll(claudeSkills, 0755)
			_ = os.Symlink(filepath.Join(home, ".agents", "skills", "code-review"), filepath.Join(claudeSkills, "code-review"))

			hostsPath := writeHostsConfig(t, home, runtime.HostsConfig{
				Schema:   2,
				Profiles: map[string]runtime.HostProfile{"laptop": {Role: "laptop", CatalogPath: catA, ExpectedCommit: commitA}},
			})
			opts := PlanOptions{
				Profile:         "laptop",
				HostsPath:       hostsPath,
				CLIBinPath:      binA,
				QuarantineBatch: "batch-a",
				AdoptTargets:    []string{legacyTarget},
				Offline:         true,
			}
			p, err := BuildPlan(opts)
			if err != nil {
				t.Fatal(err)
			}
			return home, legacyTarget, filepath.Join(home, ".local", "state", "agent-catalog"), opts, p
		}

		// Discover indices of each distinct (Action, Kind) in the mixed plan.
		_, _, _, _, probePlan := setupMixedHome(t)
		seenKinds := make(map[string]int)
		mutIdx := 0
		for _, op := range probePlan.Operations {
			if op.Action == ActionKeep || op.Action == ActionSkip {
				continue
			}
			key := string(op.Action) + ":" + op.Kind
			if _, ok := seenKinds[key]; !ok {
				seenKinds[key] = mutIdx
			}
			mutIdx++
		}
		for _, mustHave := range []string{"CREATE:skill_link", "CREATE:rule_link", "ADOPT:skill_link", "RELINK:rule_block", "QUARANTINE:quarantine"} {
			if _, ok := seenKinds[mustHave]; !ok {
				t.Fatalf("mixed fixture missing op type %s (have %v)", mustHave, seenKinds)
			}
		}

		for opKey, crashIdx := range seenKinds {
			t.Run(opKey, func(t *testing.T) {
				home, legacyTarget, stateDir, opts, plan := setupMixedHome(t)
				_, err := Apply(ApplyOptions{
					PlanOptions:       opts,
					PlanID:            plan.PlanID,
					ApproveQuarantine: plan.PlanID,
					BeforePostOpSave: func(idx int, op JournalOp) error {
						if idx == crashIdx {
							return os.ErrClosed
						}
						return nil
					},
				})
				if err == nil {
					t.Fatalf("expected injected crash at %s (idx %d)", opKey, crashIdx)
				}
				pendingTx, err := FindPendingJournal(stateDir)
				if err != nil || pendingTx == "" {
					t.Fatalf("expected pending tx after crash, got %q err=%v", pendingTx, err)
				}
				// Verify on-disk journal STILL has InFlight==true and Applied==false at crashIdx!
				jDisk, err := LoadJournal(stateDir, pendingTx)
				if err != nil {
					t.Fatal(err)
				}
				if !jDisk.Ops[crashIdx].InFlight || jDisk.Ops[crashIdx].Applied {
					t.Fatalf("expected on-disk op[%d] InFlight=true Applied=false, got %+v", crashIdx, jDisk.Ops[crashIdx])
				}

				// Rollback MUST reconcile the in-flight completed mutation + all prior ops cleanly!
				rb, err := Rollback(RollbackOptions{TxID: pendingTx})
				if err != nil || rb.Status != "rolled_back" {
					t.Fatalf("Rollback failed for %s: %+v err=%v", opKey, rb, err)
				}
				// Verify EVERY preimage is restored!
				if got, err := os.ReadFile(filepath.Join(home, ".agents", "RULES.md")); err != nil || string(got) != "# Existing Rules\n" {
					t.Fatalf("RULES.md not restored after %s crash: %q %v", opKey, got, err)
				}
				if got, err := os.Readlink(filepath.Join(home, ".agents", "skills", "design-router")); err != nil || got != legacyTarget {
					t.Fatalf("ADOPT preimage not restored after %s crash: %q %v", opKey, got, err)
				}
				if got, err := os.Readlink(filepath.Join(home, ".claude", "skills", "code-review")); err != nil || got != filepath.Join(home, ".agents", "skills", "code-review") {
					t.Fatalf("QUARANTINE preimage not restored after %s crash: %q %v", opKey, got, err)
				}
				if _, err := os.Lstat(filepath.Join(home, ".agents", "skills", "catalog-router")); !os.IsNotExist(err) {
					t.Fatalf("CREATE skill_link leaked after %s crash rollback", opKey)
				}
				if _, err := os.Lstat(filepath.Join(home, ".config", "opencode", "AGENTS.md")); !os.IsNotExist(err) {
					t.Fatalf("CREATE rule_link leaked after %s crash rollback", opKey)
				}
			})
		}
	})

	// Scenario 2: Crash strictly between executeOp and post-op SaveJournal on RELINK(skill_link + cli_link)
	// when upgrading A -> B, AND verify sub-millisecond crash strictly between RENAME_EXCHANGE and recovery move!
	t.Run("crash-before-post-op-save-relink-and-mid-exchange", func(t *testing.T) {
		home := newDisposableHome(t)
		hostsA := writeHostsConfig(t, home, runtime.HostsConfig{
			Schema:   2,
			Profiles: map[string]runtime.HostProfile{"worker": {Role: "worker", CatalogPath: catA, ExpectedCommit: commitA}},
		})
		optsA := PlanOptions{Profile: "worker", HostsPath: hostsA, CLIBinPath: binA, Offline: true}
		pA, err := BuildPlan(optsA)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Apply(ApplyOptions{PlanOptions: optsA, PlanID: pA.PlanID}); err != nil {
			t.Fatal(err)
		}

		hostsB := writeHostsConfig(t, home, runtime.HostsConfig{
			Schema:   2,
			Profiles: map[string]runtime.HostProfile{"worker": {Role: "worker", CatalogPath: catB, ExpectedCommit: strings.Repeat("b", 40)}},
		})
		optsB := PlanOptions{Profile: "worker", HostsPath: hostsB, CLIBinPath: binB, Offline: true}
		pB, err := BuildPlan(optsB)
		if err != nil {
			t.Fatal(err)
		}

		// Crash right after RELINK of first skill_link BEFORE post-op SaveJournal.
		_, err = Apply(ApplyOptions{
			PlanOptions: optsB,
			PlanID:      pB.PlanID,
			BeforePostOpSave: func(idx int, op JournalOp) error {
				if op.Action == ActionRelink && op.Kind == "skill_link" {
					return os.ErrClosed
				}
				return nil
			},
		})
		if err == nil {
			t.Fatal("expected injected RELINK crash")
		}
		stateDir := filepath.Join(home, ".local", "state", "agent-catalog")
		pendingTx, err := FindPendingJournal(stateDir)
		if err != nil || pendingTx == "" {
			t.Fatalf("expected pending tx, got %q err=%v", pendingTx, err)
		}

		// Also simulate the even tighter crash strictly between RENAME_EXCHANGE and moving tmpName to RecoveryPath
		// by moving the displaced recovery file back to .catalog-sync-<tx>-<idx> before calling Rollback!
		jDisk, err := LoadJournal(stateDir, pendingTx)
		if err != nil {
			t.Fatal(err)
		}
		var inFlightOp *JournalOp
		for i := range jDisk.Ops {
			if jDisk.Ops[i].InFlight {
				inFlightOp = &jDisk.Ops[i]
				break
			}
		}
		if inFlightOp == nil {
			t.Fatal("expected an InFlight op in journal")
		}
		tmpSibling := filepath.Join(inFlightOp.ParentDir, fmt.Sprintf(".catalog-sync-%s-%d", pendingTx, inFlightOp.Index))
		if inFlightOp.RecoveryPath != "" {
			if err := os.Rename(inFlightOp.RecoveryPath, tmpSibling); err != nil {
				t.Fatalf("stage mid-exchange crash fixture: %v", err)
			}
		}

		// Rollback MUST recover the displaced preimage from tmpSibling via RENAME_EXCHANGE (NOT unlink it!)
		rb, err := Rollback(RollbackOptions{TxID: pendingTx})
		if err != nil || rb.Status != "rolled_back" {
			t.Fatalf("mid-exchange Rollback failed: %+v err=%v", rb, err)
		}
		gotSkill, err := os.Readlink(inFlightOp.Destination)
		if err != nil || gotSkill != inFlightOp.Preimage.RawTarget {
			t.Fatalf("preimage not recovered from mid-exchange tmpSibling: got %q (err=%v), want %q", gotSkill, err, inFlightOp.Preimage.RawTarget)
		}
		if _, err := os.Lstat(tmpSibling); !os.IsNotExist(err) {
			t.Fatalf("tmpSibling left behind after mid-exchange recovery")
		}
		if gotBin, err := os.Readlink(filepath.Join(home, ".local", "bin", "catalog")); err != nil || gotBin != binA {
			t.Fatalf("CLI binary not restored to A: %q %v", gotBin, err)
		}
	})
}
