package doctor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MyDum-bsu/agent-catalog/internal/runtime"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	catsync "github.com/MyDum-bsu/agent-catalog/internal/sync"
)

func TestDoctor21CellMatrixAndCollisions(t *testing.T) {
	home, err := os.MkdirTemp("/tmp", "doc-home-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("CATALOG_HOST", "worker")

	catRoot := t.TempDir()
	if err := os.CopyFS(catRoot, os.DirFS("../../testdata/schema2-valid")); err != nil {
		t.Fatal(err)
	}
	binPath := filepath.Join(catRoot, "bin", "catalog")
	if err := os.MkdirAll(filepath.Dir(binPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binPath, []byte("#!/bin/sh\necho ok\n"), 0755); err != nil {
		t.Fatal(err)
	}

	hostsPath := filepath.Join(home, ".config", "agent-catalog", "hosts.json")
	cfg := runtime.HostsConfig{
		Schema: 2,
		Profiles: map[string]runtime.HostProfile{
			"worker": {
				Role:           "worker",
				CatalogPath:    catRoot,
				ExpectedCommit: strings.Repeat("a", 40),
				Clients: []runtime.ClientProfile{
					{Client: "agy", Enabled: true, LiveVerified: true, Build: "1.0"},
					{Client: "codex", Enabled: true, LiveVerified: true, Build: "0.177.3"},
					{Client: "opencode", Enabled: false}, // future pre-provisioned client
				},
			},
		},
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(hostsPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hostsPath, raw, 0600); err != nil {
		t.Fatal(err)
	}

	// Sync apply first so all 7 harnesses are cleanly provisioned.
	plan, err := catsync.BuildPlan(catsync.PlanOptions{Profile: "worker", HostsPath: hostsPath, Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := catsync.Apply(catsync.ApplyOptions{
		PlanOptions: catsync.PlanOptions{Profile: "worker", HostsPath: hostsPath, Offline: true},
		PlanID:      plan.PlanID,
	}); err != nil {
		t.Fatal(err)
	}

	rootFd, err := schema.OpenDir(catRoot)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := schema.Snapshot(rootFd)
	rootFd.Close()
	if err != nil {
		t.Fatal(err)
	}

	rep, err := Check(tree, Options{CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Healthy {
		t.Fatalf("expected healthy doctor report, got collisions=%+v lint=%v matrix=%+v", rep.PathCollisions, rep.LintErrors, rep.Matrix)
	}
	if len(rep.Matrix) != 21 {
		t.Fatalf("expected 21 host/client cells, got %d", len(rep.Matrix))
	}
	if !rep.BudgetOK || rep.StartupTokens == 0 || rep.StartupTokens > 400 {
		t.Fatalf("unexpected token budget: %d/%d ok=%v", rep.StartupTokens, rep.StartupBudget, rep.BudgetOK)
	}
	if rep.RouterDigest == "" || rep.InstalledRevision != strings.Repeat("a", 40) {
		t.Fatalf("unexpected digest/rev: %+v", rep)
	}

	// Verify worker/agy == live_verified and worker/opencode == pre_provisioned!
	statusByKey := make(map[string]string)
	for _, cell := range rep.Matrix {
		statusByKey[cell.Host+"/"+cell.Client] = cell.Status
	}
	if statusByKey["worker/agy"] != "live_verified" {
		t.Fatalf("worker/agy = %q, want live_verified", statusByKey["worker/agy"])
	}
	if statusByKey["worker/opencode"] != "pre_provisioned" {
		t.Fatalf("worker/opencode = %q, want pre_provisioned", statusByKey["worker/opencode"])
	}
	if statusByKey["hub/agy"] != "not_installed" {
		t.Fatalf("hub/agy = %q, want not_installed", statusByKey["hub/agy"])
	}

	// Introduce a duplicate shadowing active skill in compat root (~/.codex/skills/catalog-router) + a stale link!
	codexCompat := filepath.Join(home, ".codex", "skills")
	if err := os.MkdirAll(codexCompat, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(codexCompat, "catalog-router"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/nonexistent/stale-skill", filepath.Join(codexCompat, "stale-old")); err != nil {
		t.Fatal(err)
	}

	rep2, err := Check(tree, Options{CatalogRoot: catRoot, Profile: "worker", HostsPath: hostsPath})
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Healthy {
		t.Fatal("expected unhealthy doctor report after shadow collision")
	}
	if len(rep2.PathCollisions) == 0 || len(rep2.StaleLinks) == 0 {
		t.Fatalf("expected collision and stale link, got collisions=%+v stale=%+v", rep2.PathCollisions, rep2.StaleLinks)
	}
	foundBlockedCodex := false
	for _, cell := range rep2.Matrix {
		if cell.Host == "worker" && cell.Client == "codex" && cell.Status == "blocked" && cell.DuplicateCount == 1 {
			foundBlockedCodex = true
		}
	}
	if !foundBlockedCodex {
		t.Fatalf("expected worker/codex cell to be blocked with DuplicateCount=1, got %+v", rep2.Matrix)
	}
}
