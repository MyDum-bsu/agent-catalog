package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MyDum-bsu/agent-catalog/internal/index"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

const validRoot = "../../testdata/schema2-valid"

func invoke(t *testing.T, code int, stdin string, args ...string) string {
	t.Helper()
	var out, stderr bytes.Buffer
	got := run(args, strings.NewReader(stdin), &out, &stderr)
	if got != code {
		t.Fatalf("%v exit %d, expected %d\nstdout %s\nstderr %s", args, got, code, out.String(), stderr.String())
	}
	if code != 0 {
		return out.String() + stderr.String()
	}
	if stderr.Len() != 0 {
		t.Errorf("%v: unexpected stderr %s", args, stderr.String())
	}
	return out.String()
}

func isolate(t *testing.T, root string) {
	t.Helper()
	t.Setenv("CATALOG_ROOT", root)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	// HOME is serialized into each active listing. A long TMPDIR or
	// subtest name must not consume the test catalog's token budget.
	home, err := os.MkdirTemp("/tmp", "catalog-home-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(home); err != nil {
			t.Error(err)
		}
	})
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
}

func testRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(validRoot)); err != nil {
		t.Fatal(err)
	}
	isolate(t, root)
	return root
}

func write(t *testing.T, p, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestReadCommands(t *testing.T) {
	root := testRoot(t)
	if got := invoke(t, 0, "", "path"); got != root+"\n" {
		t.Fatalf("root %q", got)
	}
	if got := invoke(t, 0, "", "list"); got != read(t, root+"/library/INDEX.md") {
		t.Error("master index differs")
	}
	if got := invoke(t, 0, "", "list", "writing"); got != strings.TrimSpace(read(t, root+"/library/writing/INDEX.md"))+"\n" {
		t.Error("cluster index differs")
	}
	cmd := invoke(t, 0, "", "search", "очеловечить", "--json", "--cluster", "writing", "--limit", "1")
	var r index.Response
	if err := json.Unmarshal([]byte(cmd), &r); err != nil {
		t.Fatal(err)
	}
	if r.Engine != "fts5" || len(r.Results) != 1 || r.Results[0].ID != "avoid-ai-writing-russian" || r.Results[0].Readiness != "instructions-only" {
		t.Fatal(cmd)
	}
	const pkg = "/library/writing/avoid-ai-writing-russian/"
	if got := invoke(t, 0, "", "show", "aiw_ru"); !strings.HasSuffix(got, read(t, root+pkg+"SKILL.md")) || !strings.Contains(got, "references/profile.md") {
		t.Fatalf("wrapper: %s", got)
	}
	if got := invoke(t, 0, "", "show", "--path", "humanizer ru"); got != root+pkg+"SKILL.md\n" {
		t.Errorf("path: %q", got)
	}
	if got := invoke(t, 0, "", "show", "aiw-ru", "--resource", "references/profile.md"); got != read(t, root+pkg+"references/profile.md") {
		t.Errorf("resource: %q", got)
	}
	if got := invoke(t, 0, "", "show", "inbox/service-guide.md"); !strings.HasSuffix(got, read(t, root+"/library/inbox/service-guide.md")) {
		t.Errorf("legacy note: %q", got)
	}
	if got := invoke(t, 0, "", "status"); !strings.Contains(got, "PASS (0 errors)") || strings.Count(got, "CREATE") != 3 {
		t.Errorf("status: %q", got)
	}
	if got := invoke(t, 0, "", "lint", "--allow-legacy-library-v1"); !strings.Contains(got, "/400 expanded tokens") {
		t.Error("missing token report")
	}
	if got := invoke(t, 0, "", "search", "zzzzzznomatch", "--json"); !strings.Contains(got, `"results":[]`) {
		t.Errorf("missing empty results: %s", got)
	}
	if got := invoke(t, 0, "", "search", "aiw_ru"); !strings.Contains(got, "Root: "+root) || !strings.Contains(got, "[fts5]") {
		t.Errorf("missing v1 output: %s", got)
	}
}

func TestRootDiscovery(t *testing.T) {
	root := testRoot(t)
	t.Setenv("CATALOG_ROOT", "")
	t.Chdir(root + "/library/inbox")
	if got := invoke(t, 0, "", "path"); got != root+"\n" {
		t.Error(got)
	}
	t.Chdir(t.TempDir())
	if got := invoke(t, 0, "", "--root", root, "path"); got != root+"\n" {
		t.Error(got)
	}
	invoke(t, unavailable, "", "path")
}

func TestStatusOnlyReportsOwnedStaleLinks(t *testing.T) {
	root := testRoot(t)
	dir := filepath.Join(os.Getenv("HOME"), ".agents", "skills")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for id, dest := range map[string]string{
		"catalog-router": root + "/active/catalog-router",
		"retired":        root + "/active/retired",
		"other":          root + "/active-other/retired",
	} {
		if err := os.Symlink(dest, filepath.Join(dir, id)); err != nil {
			t.Fatal(err)
		}
	}
	out := invoke(t, 0, "", "status")
	if strings.Count(out, "PRUNE") != 1 || !strings.Contains(out, "retired") || !strings.Contains(out, "-> OK") {
		t.Fatal(out)
	}
	if _, err := os.Readlink(filepath.Join(dir, "retired")); err != nil {
		t.Error("status modified a symlink")
	}
}

func TestCLIRejectsInvalidRequests(t *testing.T) {
	isolate(t, validRoot)
	for _, args := range [][]string{
		{}, {"unknown"}, {"path", "x"}, {"show"}, {"show", "aiw_ru", "--path", "--resource", "foo"},
		{"list", ".."}, {"search", "x", "--limit", "0"}, {"search", "--limit", "21", "x"},
		{"search", "--limit", "oops"}, {"search", "--cluster", "../writing", "x"},
		{"eval"}, {"lint", "--allow-legacy-v1", "--allow-legacy-library-v1"},
		{"add", "--push"}, {"add", "--stdin", "--file", "x"},
	} {
		invoke(t, usageError, "", args...)
	}
	invoke(t, notFound, "", "show", "missing-item")
	invoke(t, notFound, "", "list", "missing")
	invoke(t, notFound, "", "show", "aiw-ru", "--resource", "catalog.json")
	invoke(t, integrity, "", "show", "aiw-ru", "--resource", "../../AGENTS.md")
	invoke(t, integrity, "", "show", "aiw-ru", "--resource", "/etc/hosts")
	invoke(t, integrity, "", "lint", "--root", "../../testdata/schema2-invalid")
	invoke(t, unavailable, "", "eval", "--suite", filepath.Join(t.TempDir(), "absent.json"))
}

func TestEvalCommand(t *testing.T) {
	testRoot(t)
	if got := invoke(t, 0, "", "eval", "--suite", "../../testdata/routing.json"); got != "catalog eval: 17/17 passed\n" {
		t.Error(got)
	}
	file := t.TempDir() + "/suite.json"
	write(t, file, `[{"query":"очеловечить","expect":"english-editor"}]`)
	if got := invoke(t, integrity, "", "eval", "--suite", file, "--json"); !strings.Contains(got, `"passed":0`) || !strings.Contains(got, "case 1") {
		t.Error(got)
	}
	write(t, file, `[]`)
	invoke(t, usageError, "", "eval", "--suite", file)
}

func TestShowBoundaries(t *testing.T) {
	root := testRoot(t)
	note := root + "/library/writing/service-guide.md"
	write(t, note, "another guide")
	if out := invoke(t, notFound, "", "show", "service-guide"); !strings.Contains(out, "ambiguous") {
		t.Fatal(out)
	}
	if got := invoke(t, 0, "", "show", "writing/service-guide.md", "--path"); got != note+"\n" {
		t.Error(got)
	}
	const dir = "/library/writing/english-editor/"
	write(t, root+dir+"extra.txt", "unlisted")
	invoke(t, notFound, "", "show", "english-editor", "--resource", "extra.txt")
	write(t, root+dir+"extra.bin", "\x00\xff")
	write(t, root+dir+"INDEX.md", read(t, root+dir+"INDEX.md")+"[binary](extra.bin)\n")
	invoke(t, integrity, "", "show", "english-editor", "--resource", "extra.bin")
	manifest := root + dir + "catalog.json"
	m, err := schema.Parse([]byte(read(t, manifest)))
	if err != nil {
		t.Fatal(err)
	}
	m.Source = schema.Source{Mode: "external", Repo: "https://example.org/org/repo", Notices: []string{"LICENSE"}, Entry: "entry/SKILL.md", Commit: strings.Repeat("a", 40), Tree: strings.Repeat("b", 40), License: "MIT"}
	m.Runtime = schema.Runtime{Kind: "uv", Lock: "uv.lock", SHA256: strings.Repeat("1", 64), Hosts: []string{"worker"}, Requires: []string{"uv"}, Commands: map[string][]string{"check": {"example", "check"}}}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	write(t, manifest, string(b))
	write(t, root+"/docs/VENDOR_AUDIT.md", "Reviewed foreign source")
	t.Setenv("CATALOG_HOST", "worker")
	if got := invoke(t, 0, "", "show", m.ID); !strings.Contains(got, "needs-prepare") || !strings.Contains(got, m.Source.Commit) {
		t.Error(got)
	}
	invoke(t, unavailable, "", "show", m.ID, "--resource", "references/remote.md")
}

func TestSharedNoteStemAndPackagePin(t *testing.T) {
	root := testRoot(t)
	write(t, root+"/library/inbox/aiw-ru.md", "Related standalone note")
	if got := invoke(t, 0, "", "show", "aiw_ru", "--path"); !strings.HasSuffix(got, "/avoid-ai-writing-russian/SKILL.md\n") {
		t.Fatal(got)
	}
	if got := invoke(t, 0, "", "show", "inbox/aiw-ru.md", "--path"); !strings.HasSuffix(got, "/inbox/aiw-ru.md\n") {
		t.Fatal(got)
	}
	var r index.Response
	search := func() string {
		if err := json.Unmarshal([]byte(invoke(t, 0, "", "search", "aiw_ru", "--json")), &r); err != nil {
			t.Fatal(err)
		}
		if len(r.Results) < 2 || r.Results[1].ID != "inbox/aiw-ru.md" {
			t.Fatal(r)
		}
		return r.Revision
	}
	before := search()
	if !strings.Contains(invoke(t, 0, "", "show", "aiw_ru"), "Pin: "+before) {
		t.Error("show and search refer to different snapshots")
	}
	write(t, root+"/library/writing/avoid-ai-writing-russian/references/profile.md", "Updated guide")
	if search() == before {
		t.Error("resource change did not invalidate revision")
	}
}
