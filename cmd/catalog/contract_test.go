package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGitEnvironmentIsolation(t *testing.T) {
	outside := t.TempDir() + "/foreign-index"
	config := t.TempDir() + "/foreign-config"
	t.Setenv("GIT_INDEX_FILE", outside)
	t.Setenv("GIT_CONFIG", config)
	root := gitFixture(t)
	invoke(t, 0, "Public note", "add", "--cluster", "inbox", "--slug", "sample", "--summary", "Test", "--stdin")
	if _, err := os.Stat(outside); !os.IsNotExist(err) {
		t.Fatal("touched an inherited Git index")
	}
	if _, err := os.Stat(config); !os.IsNotExist(err) {
		t.Fatal("touched an inherited Git configuration")
	}
	if got := gitTest(t, root, "status", "--porcelain"); got != "" {
		t.Fatalf("dirty after add: %s", got)
	}
}

func TestNoUntrackedDependenciesInCommit(t *testing.T) {
	root := gitFixture(t)
	write(t, root+"/draft.md", "An unrelated draft")
	before := collect(t, root).Digest()
	head := gitTest(t, root, "rev-parse", "HEAD")
	invoke(t, conflict, "[Draft](../../draft.md)", "add", "--cluster", "inbox", "--slug", "sample", "--summary", "Test", "--stdin")
	if collect(t, root).Digest() != before || gitTest(t, root, "rev-parse", "HEAD") != head || gitTest(t, root, "status", "--porcelain") != "?? draft.md" {
		t.Fatal("import changed draft, HEAD or index")
	}
}

func TestLegacyLinkCompatibility(t *testing.T) {
	for _, link := range []string{
		"[Guide](<service-guide.md>)", `[Guide](service-guide.md "Guide")`,
		"![](<service-guide.md>)", `[](service-guide.md "Guide")`,
	} {
		t.Run(link, func(t *testing.T) {
			root := testRoot(t)
			// A disposable checkout with the repository's independent v1 gate.
			write(t, root+"/scripts/lint.py", read(t, "../../scripts/lint.py"))
			out := invoke(t, integrity, link, "add", "--cluster", "inbox", "--slug", "sample", "--summary", "Test", "--stdin", "--no-commit")
			if !strings.Contains(out, "plain local link") {
				t.Fatal(out)
			}
		})
	}
}

func TestListNestedIndexes(t *testing.T) {
	root := testRoot(t)
	const rel = "writing/english-editor"
	if out := invoke(t, 0, "", "list", rel); out != read(t, root+"/library/"+rel+"/INDEX.md") {
		t.Fatal(out)
	}
	for _, rel := range []string{"../active", "writing/../../scripts", "/tmp", "writing/../inbox"} {
		invoke(t, usageError, "", "list", rel)
	}
}

func TestPublicSearchJSON(t *testing.T) {
	root := testRoot(t)
	file := root + "/library/inbox/INDEX.md"
	write(t, file, strings.Replace(read(t, file), "standard stack", "standard `Go` stack", 1))
	var response struct {
		Schema   int    `json:"schema"`
		Revision string `json:"revision"`
		Engine   string `json:"engine"`
		Results  []struct {
			ID        string   `json:"id"`
			Cluster   string   `json:"cluster"`
			Summary   string   `json:"summary"`
			Entry     string   `json:"entry"`
			Snippet   string   `json:"snippet"`
			Matched   []string `json:"matched"`
			Readiness string   `json:"readiness"`
		} `json:"results"`
	}
	decoder := json.NewDecoder(strings.NewReader(invoke(t, 0, "", "search", "service-guide", "--json", "--limit", "1")))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.Schema != 2 || response.Engine != "fts5" || len(response.Revision) != 64 || len(response.Results) != 1 {
		t.Fatal(response)
	}
	row := response.Results[0]
	if row.ID != "service-guide" || row.Cluster != "inbox" || row.Entry != "library/inbox/service-guide.md" || row.Summary != "Service guide - Choose the standard Go stack" || !slices.Contains(row.Matched, "id") || row.Snippet == "" || row.Readiness != "instructions-only" {
		t.Errorf("unexpected public fields %+v", row)
	}
}

func TestCacheCannotWriteToCatalog(t *testing.T) {
	root := testRoot(t)
	redirect := filepath.Join(t.TempDir(), "redirect")
	if err := os.Symlink(root+"/library/inbox", redirect); err != nil {
		t.Fatal(err)
	}
	before := collect(t, root).Digest()
	for _, cache := range []string{root + "/library/inbox", redirect + "/cache"} {
		t.Setenv("XDG_CACHE_HOME", cache)
		if out := invoke(t, 0, "", "search", "service-guide", "--json"); !strings.Contains(out, `"engine":"linear"`) || collect(t, root).Digest() != before {
			t.Errorf("cache entered catalog: %s", out)
		}
	}
}

func TestMathIsNotAnIntent(t *testing.T) {
	root := testRoot(t)
	write(t, root+"/library/inbox/service-guide.md", "Step 2 of the service workflow.")
	if out := invoke(t, 0, "", "search", "2 + 2", "--json"); !strings.Contains(out, `"results":[]`) {
		t.Fatal(out)
	}
}

func TestUpdateBulletIndex(t *testing.T) {
	root := testRoot(t)
	const dir = "/library/writing/english-editor"
	before := collect(t, root+dir).Digest()
	source := t.TempDir()
	if err := os.CopyFS(source, os.DirFS(root+dir)); err != nil {
		t.Fatal(err)
	}
	write(t, source+"/SKILL.md", read(t, source+"/SKILL.md")+"\nUpdated.\n")
	invoke(t, 0, "", "add", "--dir", source, "--slug", "english-editor", "--cluster", "writing", "--summary", "Edit English prose.", "--no-commit", "--update", "--expected-digest", before)
	if got := read(t, root+"/library/writing/INDEX.md"); strings.Count(got, "(english-editor/INDEX.md)") != 1 {
		t.Fatal(got)
	}
}

func TestListRejectsLinkEscape(t *testing.T) {
	for _, label := range []string{"[Escape]", "![]", "[]", "[multi\nline]"} {
		t.Run(label, func(t *testing.T) {
			root := testRoot(t)
			file := root + "/library/inbox/INDEX.md"
			bad := label + "(../../../outside.md)\n"
			t.Run("add", func(t *testing.T) {
				testRoot(t)
				invoke(t, integrity, bad, "add", "--cluster", "inbox", "--slug", "sample", "--summary", "Test", "--stdin", "--no-commit")
			})
			write(t, file, read(t, file)+bad)
			if out := invoke(t, integrity, "", "list", "inbox"); strings.Contains(out, bad) {
				t.Fatal("printed the unsafe index")
			}
		})
	}
}

func TestNestedFixtureDoesNotChangeCatalog(t *testing.T) {
	root := gitFixture(t)
	nested := root + "/testdata/other"
	write(t, nested+"/library/INDEX.md", "Nested fixture\n")
	t.Setenv("CATALOG_ROOT", "")
	t.Chdir(nested)
	if got := invoke(t, 0, "", "path"); got != root+"\n" {
		t.Fatalf("nested index changed catalog: %q", got)
	}
	if got := invoke(t, 0, "", "--root", nested, "path"); got != nested+"\n" {
		t.Fatal(got)
	}
}

func TestUpdateCannotReplaceNonPackage(t *testing.T) {
	root := testRoot(t)
	src := root + "/library/writing/english-editor"
	write(t, root+"/library/writing/archive/notes.md", "Preserve me")
	existing := collect(t, root+"/library/writing/archive").Digest()
	out := invoke(t, integrity, "", "add", "--dir", src, "--cluster", "writing", "--slug", "archive", "--summary", "Edit English prose.", "--update", "--expected-digest", existing, "--no-commit")
	if !strings.Contains(out, "non-package") || read(t, root+"/library/writing/archive/notes.md") != "Preserve me" {
		t.Fatal(out)
	}
}

func TestNoCommitProtectsUnstagedTargets(t *testing.T) {
	for _, target := range []string{"service-guide.md", "INDEX.md"} {
		t.Run(target, func(t *testing.T) {
			root := gitFixture(t)
			file := root + "/library/inbox/" + target
			write(t, file, read(t, file)+"Unpublished draft\n")
			original := collect(t, root)
			expected := digest(original, "library/inbox/service-guide.md")
			for _, flag := range [][]string{nil, {"--no-commit"}} {
				args := []string{"add", "--cluster", "inbox", "--slug", "service-guide", "--summary", "Revised", "--stdin", "--update", "--expected-digest", expected}
				invoke(t, conflict, "new note", append(args, flag...)...)
				if collect(t, root).Digest() != original.Digest() || gitTest(t, root, "diff", "--cached", "--name-only") != "" {
					t.Fatal("lost a dirty target or changed staging")
				}
			}
		})
	}
}

func TestMigratedCheckoutIsStrict(t *testing.T) {
	for _, cmd := range []string{"add", "status"} {
		t.Run(cmd, func(t *testing.T) {
			root := testRoot(t)
			pkg := root + "/library/writing/english-editor/"
			if err := os.Remove(pkg + "catalog.json"); err != nil {
				t.Fatal(err)
			}
			write(t, pkg+"INDEX.md", "[Wrapper](SKILL.md)\n")
			invoke(t, 0, "", "lint", "--allow-legacy-library-v1")
			args := []string{cmd}
			if cmd == "add" {
				args = append(args, "--cluster", "inbox", "--slug", "new", "--summary", "New", "--stdin", "--no-commit")
			}
			before := collect(t, root).Digest()
			if out := invoke(t, integrity, "new note", args...); !strings.Contains(out, "missing catalog.json") || collect(t, root).Digest() != before {
				t.Fatal(out)
			}
		})
	}
}

func TestMissingActiveSidecarCannotEnableLegacyAdd(t *testing.T) {
	root := testRoot(t)
	const manifest = "active/catalog-router/catalog.json"
	if err := os.Remove(filepath.Join(root, manifest)); err != nil {
		t.Fatal(err)
	}
	before := collect(t, root).Digest()
	out := invoke(t, integrity, "new", "add", "--cluster", "inbox", "--slug", "sample", "--summary", "Test", "--stdin", "--no-commit")
	if !strings.Contains(out, manifest) || collect(t, root).Digest() != before {
		t.Fatal(out)
	}
}
