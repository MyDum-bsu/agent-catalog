package lint

import (
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

const validRoot = "../../testdata/schema2-valid"
const editor = "library/writing/avoid-ai-writing-russian/"
const english = "library/writing/english-editor/"

func requireProblem(t *testing.T, report Report, substrings ...string) {
	t.Helper()
	out := strings.Join(report.Errors, "\n")
	for _, want := range substrings {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in errors %q", want, out)
		}
	}
}

func TestFixtures(t *testing.T) {
	good := Check(snapshot(t, validRoot), Options{})
	if good.Err() != nil || good.Tokens <= 0 || good.Tokens > 400 || good.Active != 3 || len(good.Records) != 7 {
		t.Fatalf("unexpected valid result: %d records, %d tokens: %v", len(good.Records), good.Tokens, good.Err())
	}
	bad := Check(snapshot(t, "../../testdata/schema2-invalid"), Options{})
	requireProblem(t, bad, "unknown object member", "duplicate ID", "allowed-tools", " > 400 expanded tokens")
}

func replace(t *testing.T, tree schema.Tree, name, before, after string) {
	t.Helper()
	f := tree[name]
	if !strings.Contains(string(f.Data), before) {
		t.Fatalf("%s: missing test input %q", name, before)
	}
	f.Data = []byte(strings.Replace(string(f.Data), before, after, 1))
	tree[name] = f
}

func TestMigrationBoundaries(t *testing.T) {
	tree := snapshot(t, validRoot)
	legacy := Options{AllowLegacyLibraryV1: true}
	delete(tree, english+"catalog.json")
	replace(t, tree, english+"INDEX.md", "- [Manifest](catalog.json)\n", "")
	requireProblem(t, Check(tree, Options{}), "missing catalog.json")
	if err := Check(tree, legacy).Err(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, before, after, want string }{
		{router, "writing текст", "writing stale", "stale rendered"},
		{"active/design-router/SKILL.md", "Search for", begin + "\nSearch for", "unexpected catalog map"},
		{"active/design-router/SKILL.md", "Search for", "[outside](../sdlc-router/SKILL.md)\nSearch for", "escapes active skill"},
		{router, "description:", "allowed-tools: Read\ndescription:", "allowed-tools"},
		{"library/writing/INDEX.md", "avoid-ai-writing-russian", "tone-mode", "explicit-only"},
		{"library/writing/INDEX.md", "текст", "<x>", "invalid catalog-map"},
		{editor + "catalog.json", "aiw-ru", "English_Editor", "duplicate ID"},
		{editor + "catalog.json", `"schema": 2`, `"schema": 1`, "schema must"},
		{editor + "catalog.json", `"schema": 2`, `"schema": 2, "unrecognized": 0`, "unknown object member"},
		{editor + "SKILL.md", "name: avoid-ai-writing-russian", "name: wrong", "must match"},
	} {
		bad := maps.Clone(tree)
		replace(t, bad, tc.name, tc.before, tc.after)
		requireProblem(t, Check(bad, legacy), tc.want)
	}
	delete(tree, "active/sdlc-router/catalog.json")
	requireProblem(t, Check(tree, legacy), "active/sdlc-router/catalog.json")
	replace(t, tree, editor+"catalog.json", `"schema": 2`, `"schema": 0`)
	requireProblem(t, Check(tree, Options{AllowLegacyV1: true}), "schema must")
}

func TestHygieneAndLinksOnDisk(t *testing.T) {
	for _, tc := range []struct{ name, content, want string }{
		{"note.md", "ghp_" + strings.Repeat("X", 32), "possible secret"},
		{"note.md", "sk-" + strings.Repeat("A", 36), "possible secret"},
		{"note.md", "service_token=" + strings.Repeat("a", 24), "possible secret"},
		{"note.md", "secret_key: " + strings.Repeat("a", 24), "possible secret"},
		{"note.md", "---\nallowed-tools: Read\n---\nNote\n", "allowed-tools"},
		{"note.md", "/ho" + "me/" + "example/private", "personal path"},
		{"note.md", "C:" + "\\Users\\" + "sample\\private", "personal path"},
		{"note.md", "fiction" + "@" + "example.invalid", "personal path"},
		{"credentials.json", "{}", "forbidden credential"},
		{".env.local", "example", "forbidden credential"},
		{"key.pem", "example", "forbidden credential"},
		{"note.md", "[missing](absent.md)", "broken link"},
		{"note.md", "[outside](../../outside.md)", "escapes repository"},
		{"note.md", "[outside](%2e%2e/%2e%2e/outside)", "escapes repository"},
		{"note.md", "[local](file:" + "///etc/hosts)", "unsupported link"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS(validRoot)); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, tc.name), []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			r := Check(snapshot(t, dir), Options{})
			requireProblem(t, r, tc.want)
			if strings.Contains(strings.Join(r.Errors, "\n"), tc.content) {
				t.Error("diagnostic disclosed rejected content")
			}
		})
	}
}

func put(tree schema.Tree, name, s string) {
	tree[name] = schema.File{Mode: 0644, Data: []byte(s)}
}

func writeManifest(t *testing.T, tree schema.Tree, m schema.Manifest) {
	t.Helper()
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	put(tree, editor+"catalog.json", string(data))
}

func TestVendorAndExternal(t *testing.T) {
	tree := snapshot(t, validRoot)
	m, err := schema.Parse(tree[editor+"catalog.json"].Data)
	if err != nil {
		t.Fatal(err)
	}
	m.Source = schema.Source{
		Mode: "external", Repo: "https://example.org/owner/editor", License: "MIT", Commit: strings.Repeat("1", 40),
		Tree: strings.Repeat("a", 40), Entry: "docs/guide.md", Notices: []string{"LICENSE"},
	}
	writeManifest(t, tree, m)
	requireProblem(t, Check(tree, Options{}), "docs/VENDOR_AUDIT.md")
	put(tree, "docs/VENDOR_AUDIT.md", "Reviewed example")
	if err := Check(tree, Options{}).Err(); err != nil {
		t.Fatal(err)
	}
	m.Source.Mode = "vendor"
	m.Source.Include = []string{"docs/guide.md", "LICENSE"}
	listing := fmt.Sprintf("LICENSE\t0\t%x\ndocs/guide.md\t1\t%x\n", sha256.Sum256([]byte("MIT")), sha256.Sum256([]byte("Guide\n")))
	m.Source.SHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(listing)))
	put(tree, editor+"vendor/LICENSE", "MIT")
	guide := editor + "vendor/docs/guide.md"
	tree[guide] = schema.File{Mode: 0755, Data: []byte("Guide\n")}
	replace(t, tree, editor+"INDEX.md", "# avoid-ai-writing-russian", "[License](vendor/LICENSE)\n[Guide](vendor/docs/guide.md)")
	writeManifest(t, tree, m)
	if err := Check(tree, Options{}).Err(); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []fs.FileMode{0644, 0755} {
		bad := maps.Clone(tree)
		f := bad[guide]
		f.Mode = mode
		if mode == 0755 {
			f.Data = []byte("Changed")
		}
		bad[guide] = f
		requireProblem(t, Check(bad, Options{}), "vendor sha256 mismatch")
	}
	put(tree, editor+"vendor/other", "undeclared")
	requireProblem(t, Check(tree, Options{AllowLegacyLibraryV1: true}), "vendor include")
	delete(tree, editor+"vendor/other")
	delete(tree, "docs/VENDOR_AUDIT.md")
	requireProblem(t, Check(tree, Options{AllowLegacyV1: true}), "docs/VENDOR_AUDIT.md")
}

func TestExpandedBudget(t *testing.T) {
	tree := snapshot(t, validRoot)
	t.Setenv("HOME", "/"+strings.Repeat("expanded/", 120))
	requireProblem(t, Check(tree, Options{AllowLegacyLibraryV1: true}), " > 400 expanded tokens")
}

func TestEncodedValuesAndVendorBypass(t *testing.T) {
	for _, tc := range []struct{ name, from, to, want string }{
		{editor + "catalog.json", "Review and edit Russian prose.", `\u002fhome\u002fexample\u002fprivate`, "personal path"},
		{editor + "catalog.json", "Review and edit Russian prose.", `\u0067hp_` + strings.Repeat("x", 30), "possible secret"},
		{editor + "SKILL.md", "Review and edit Russian prose.", `"\u002fhome\u002fexample\u002fnotes"`, "personal path"},
		{editor + "catalog.json", `"summary":`, `"ghp_` + strings.Repeat("z", 30) + `":`, "possible secret"},
	} {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS(validRoot)); err != nil {
			t.Fatal(err)
		}
		name := filepath.Join(dir, tc.name)
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(strings.Replace(string(b), tc.from, tc.to, 1)), 0644); err != nil {
			t.Fatal(err)
		}
		r := Check(snapshot(t, dir), Options{AllowLegacyV1: true})
		requireProblem(t, r, tc.want)
		if strings.Contains(strings.Join(r.Errors, "\n"), strings.Repeat("z", 30)) {
			t.Error("diagnostic disclosed rejected field")
		}
	}
	tree := snapshot(t, validRoot)
	delete(tree, english+"catalog.json")
	replace(t, tree, english+"INDEX.md", "- [Manifest](catalog.json)", "- [Test](vendor/content.txt)")
	put(tree, english+"vendor/content.txt", "Unaudited")
	requireProblem(t, Check(tree, Options{AllowLegacyLibraryV1: true}), "vendor subtree")
}

func TestBudgetBoundary(t *testing.T) {
	c := checker{}
	if n := c.budget("startup", strings.Repeat(" word", 400), 400); n != 400 || len(c.Errors) > 0 {
		t.Fatalf("exact limit: %d, %v", n, c.Errors)
	}
	c.budget("startup", strings.Repeat(" word", 401), 400)
	requireProblem(t, c.Report, "401 > 400")
}

func TestStartupBoundary(t *testing.T) {
	t.Setenv("HOME", "/tmp")
	tree := snapshot(t, validRoot)
	report := Check(tree, Options{})
	if err := report.Err(); err != nil || report.Tokens != 198 {
		t.Fatalf("expanded map + XML rows: %d, %v", report.Tokens, err)
	}
	replace(t, tree, english+"SKILL.md", "Read the", strings.Repeat("extended ", 3000)+"Read the")
	if other := Check(tree, Options{}); other.Tokens != 198 || other.Err() != nil {
		t.Fatalf("library body affected startup: %d, %v", other.Tokens, other.Err())
	}

	// Legacy mode has a 400-token total but no 200-token router cap.
	// Keep the real map and exercise the full path and XML serialization.
	delete(tree, "active/catalog-router/catalog.json")
	opts := Options{AllowLegacyV1: true}
	const name = "active/design-router/SKILL.md"
	replace(t, tree, name, "description: ", "description: "+strings.Repeat("A ", 203))
	atLimit := Check(tree, opts)
	if atLimit.Tokens != 400 || atLimit.Err() != nil {
		t.Errorf("at limit: %d %v", atLimit.Tokens, atLimit.Err())
	}
	replace(t, tree, name, "description: ", "description: A ")
	over := Check(tree, opts)
	requireProblem(t, over, "401 > 400")
}

func TestLibraryOwnership(t *testing.T) {
	for _, name := range []string{"loose.md", "writing/orphan.md"} {
		tree := snapshot(t, validRoot)
		put(tree, "library/"+name, "An orphaned note")
		put(tree, "library/INDEX.md", string(tree["library/INDEX.md"].Data)+"\n[Loose]("+name+")\n")
		requireProblem(t, Check(tree, Options{}), "library/"+name)
	}
}

func TestTitledLink(t *testing.T) {
	tree := snapshot(t, validRoot)
	replace(t, tree, "library/inbox/INDEX.md", "(service-guide.md)", `(service-guide.md "Guide to services")`)
	if err := Check(tree, Options{}).Err(); err != nil {
		t.Fatal(err)
	}
}

func TestMultilineDescriptionIsOneXMLRow(t *testing.T) {
	line := serialize(map[string]string{"guide": "One & two\nThree\tlines"}, "/tmp")
	if strings.Count(line, "\n") != 1 || !strings.Contains(line, "One &amp; two&#xA;Three&#x9;lines") {
		t.Fatalf("incorrect XML escaping: %q", line)
	}
}
