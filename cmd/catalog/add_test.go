package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	"golang.org/x/sys/unix"
)

func gitTest(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := gitCommand(root, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s %v", args, out, err)
	}
	return strings.TrimSpace(string(out))
}

func gitFixture(t *testing.T) string {
	t.Helper()
	root := testRoot(t)
	gitTest(t, root, "init", "-q", "-b", "main")
	gitTest(t, root, "config", "user.name", "Catalog Test")
	gitTest(t, root, "config", "user.email", "test@localhost")
	gitTest(t, root, "add", "--all")
	gitTest(t, root, "commit", "-qm", "Fixture")
	return root
}

func collect(t *testing.T, root string) schema.Tree {
	t.Helper()
	dir, err := schema.OpenDir(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	tree, err := schema.Snapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestAddGitBoundaries(t *testing.T) {
	root := gitFixture(t)
	const entry = "library/inbox/review-note.md"
	const idx = "library/inbox/INDEX.md"
	active := collect(t, root+"/active").Digest()
	write(t, root+"/unrelated.txt", "working")
	args := []string{"add", "--slug", "review-note", "--cluster", "inbox", "--summary", "Review note", "--stdin"}
	got := invoke(t, 0, "# Note", args...)
	first := read(t, root+"/"+entry)
	if first != "# Note\n" || !strings.Contains(got, "Committed:") || !strings.Contains(read(t, root+"/"+idx), "(review-note.md)") {
		t.Fatal(got)
	}
	changed := gitTest(t, root, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD")
	if changed != idx+"\n"+entry {
		t.Errorf("commit touched %q", changed)
	}
	if status := gitTest(t, root, "status", "--porcelain"); status != "?? unrelated.txt" {
		t.Fatal(status)
	}
	if status := invoke(t, 0, "", "status"); !strings.Contains(status, "Git HEAD") || !strings.Contains(status, "DIRTY") {
		t.Fatal(status)
	}
	invoke(t, integrity, "no overwrite", args...)
	invoke(t, usageError, "no digest", append(args, "--update")...)
	update := append(slices.Clone(args), "--update", "--expected-digest", fmt.Sprintf("%x", sha256.Sum256([]byte(first))))
	wrong := slices.Clone(update)
	wrong[len(wrong)-1] = strings.Repeat("a", 64)
	invoke(t, integrity, "no overwrite", wrong...)
	gitTest(t, root, "add", "unrelated.txt")
	invoke(t, conflict, "no overwrite", update...)
	invoke(t, conflict, "no overwrite", append(update, "--no-commit")...)
	if staged := gitTest(t, root, "diff", "--cached", "--name-only"); staged != "unrelated.txt" {
		t.Fatalf("staging changed: %s", staged)
	}
	if got := read(t, root+"/"+entry); got != first {
		t.Fatal(got)
	}
	gitTest(t, root, "restore", "--staged", "--", "unrelated.txt")
	invoke(t, 0, "revised", append(update, "--no-commit")...)
	if staged := gitTest(t, root, "diff", "--cached", "--name-only"); staged != "" {
		t.Fatal(staged)
	}
	if read(t, root+"/"+entry) != "revised\n" || strings.Count(read(t, root+"/"+idx), "(review-note.md)") != 1 {
		t.Error("incorrect note update")
	}
	if collect(t, root+"/active").Digest() != active {
		t.Error("modified active")
	}
}

func TestRollbackFailedCommit(t *testing.T) {
	root := gitFixture(t)
	t.Setenv("GIT_AUTHOR_NAME", "")
	orig := collect(t, root)
	invoke(t, conflict, "a clean note", "add", "--slug", "rejected", "--cluster", "inbox", "--summary", "Valid note", "--stdin")
	if got := gitTest(t, root, "status", "--porcelain"); got != "" {
		t.Fatalf("dirty after rollback: %q", got)
	}
	if after := collect(t, root); after.Digest() != orig.Digest() {
		t.Fatal("did not restore original bytes")
	}
}

func TestAddPackageAndResources(t *testing.T) {
	root := testRoot(t)
	src := t.TempDir()
	original := validRoot + "/library/writing/english-editor/"
	for _, name := range []string{"catalog.json", "SKILL.md"} {
		write(t, src+"/"+name, strings.ReplaceAll(read(t, original+name), "english-editor", "example-editor"))
	}
	write(t, src+"/references/sample.md", "Public sample\n")
	write(t, src+"/node_modules/cache.txt", "excluded")
	args := []string{"add", "--dir", src, "--cluster", "writing", "--slug", "example-editor", "--summary", "Edit English prose.", "--no-commit"}
	bad := slices.Clone(args)
	bad[8] = "Wrong description"
	invoke(t, integrity, "", bad...)
	out := invoke(t, 0, "", args...)
	if !strings.Contains(out, "Excluded: node_modules") || !strings.Contains(out, "references/sample.md") {
		t.Error(out)
	}
	if got := invoke(t, 0, "", "show", "example-editor", "--resource", "references/sample.md"); got != "Public sample\n" {
		t.Error(got)
	}
	pkg := root + "/library/writing/example-editor"
	digest := collect(t, pkg).Digest()
	if !strings.Contains(out, digest) {
		t.Error("printed digest did not match imported files")
	}
	write(t, src+"/references/sample.md", "Updated text\n")
	invoke(t, 0, "", append(args, "--update", "--expected-digest", digest)...)
	if read(t, pkg+"/references/sample.md") != "Updated text\n" {
		t.Error("package was not replaced")
	}
	invoke(t, 0, "", "lint")
}

func TestAddRejectsUnsafeInputs(t *testing.T) {
	root := testRoot(t)
	before := collect(t, root).Digest()
	unsafe := t.TempDir() + "/.env"
	write(t, unsafe, "not a credential")
	for _, tc := range []struct {
		code  int
		flags []string
		body  string
	}{
		{usageError, []string{"--slug", "../active", "--stdin"}, "note"},
		{usageError, []string{"--cluster", "active", "--stdin"}, "note"},
		{usageError, []string{"--cluster", "../scripts", "--stdin"}, "note"},
		{usageError, []string{"--stdin", "--file", "other"}, "note"},
		{usageError, []string{"--summary", "text\ninjection", "--stdin"}, "note"},
		{integrity, []string{"--slug", "index.md", "--stdin"}, "note"},
		{integrity, []string{"--file", unsafe}, ""},
		{integrity, []string{"--stdin"}, ""},
		{integrity, []string{"--stdin"}, "[missing](missing.md)"},
		{integrity, []string{"--stdin"}, "[escape](../../../../file)"},
		{integrity, []string{"--stdin"}, "sk-" + strings.Repeat("k", 30)},
		{integrity, []string{"--dir", validRoot + "/active/catalog-router"}, ""},
	} {
		args := []string{"add", "--cluster", "inbox", "--slug", "new", "--summary", "Example", "--no-commit"}
		invoke(t, tc.code, tc.body, append(args, tc.flags...)...)
		if after := collect(t, root).Digest(); after != before {
			t.Fatalf("changed catalog for %v", tc.flags)
		}
	}
}

func TestAddNewCluster(t *testing.T) {
	root := t.TempDir()
	isolate(t, root)
	write(t, root+"/library/INDEX.md", "# Master\n")
	src := t.TempDir() + "/note.txt"
	write(t, src, "New note")
	args := []string{"add", "--cluster", "inbox", "--slug", "sample.txt", "--summary", "A note", "--file", src}
	invoke(t, integrity, "", args...)
	invoke(t, 0, "", append(args, "--hint-ru", "заметки", "--hint-en", "notes")...)
	if !strings.Contains(read(t, root+"/library/INDEX.md"), "(inbox/INDEX.md)") || !strings.Contains(read(t, root+"/library/inbox/INDEX.md"), "catalog-map") {
		t.Error("new cluster is not indexed")
	}
	if read(t, root+"/library/inbox/sample.txt") != "New note\n" {
		t.Error("file import failed")
	}
}

func TestAddNoLinkEscapes(t *testing.T) {
	for _, target := range []string{"library", "library/inbox", "library/inbox/new.md", "library/inbox/INDEX.md"} {
		t.Run(target, func(t *testing.T) {
			root := testRoot(t)
			name := filepath.Join(root, target)
			if _, err := os.Lstat(name); err == nil {
				if err := os.Rename(name, name+"-old"); err != nil {
					t.Fatal(err)
				}
			}
			outside := t.TempDir()
			if err := os.Symlink(outside, name); err != nil {
				t.Fatal(err)
			}
			code := integrity
			if target == "library" {
				code = conflict
			}
			invoke(t, code, "reviewed", "add", "--cluster", "inbox", "--slug", "new", "--summary", "Test", "--stdin", "--no-commit")
			if entries, err := os.ReadDir(outside); err != nil || len(entries) > 0 {
				t.Fatal("wrote outside library")
			}
		})
	}
}

func TestImportLock(t *testing.T) {
	root := testRoot(t)
	dir, err := schema.OpenDir(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	if err := unix.Flock(int(dir.Fd()), unix.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	invoke(t, conflict, "", "list")
	invoke(t, conflict, "text", "add", "--cluster", "inbox", "--slug", "demo", "--summary", "New", "--stdin")
}

func TestUnusableStagingPermissions(t *testing.T) {
	root := testRoot(t)
	before := collect(t, root).Digest()
	func() {
		// Umask is process-wide. Keep this test serial and restore the
		// original value before checking the catalog again.
		old := unix.Umask(0777)
		defer unix.Umask(old)
		invoke(t, conflict, "note", "add", "--slug", "blocked", "--cluster", "inbox", "--summary", "New", "--stdin", "--no-commit")
	}()
	invoke(t, 0, "", "lint")
	if got := collect(t, root).Digest(); got != before {
		t.Fatal("unsuccessful import changed the checkout")
	}
}

func TestUpdatePreservesExistingPermissions(t *testing.T) {
	root := testRoot(t)
	for _, name := range []string{"service-guide.md", "INDEX.md"} {
		if err := os.Chmod(root+"/library/inbox/"+name, 0664); err != nil {
			t.Fatal(err)
		}
	}
	current := digest(collect(t, root), "library/inbox/service-guide.md")
	old := unix.Umask(0077)
	defer unix.Umask(old)
	invoke(t, 0, "new text", "add", "--cluster", "inbox", "--slug", "service-guide", "--summary", "Revised", "--stdin", "--update", "--expected-digest", current, "--no-commit")
	for _, name := range []string{"service-guide.md", "INDEX.md"} {
		info, err := os.Stat(root + "/library/inbox/" + name)
		if err != nil || info.Mode().Perm() != 0664 {
			t.Errorf("mode changed on %s: %v, %v", name, info, err)
		}
	}
}

// Close all descriptors at each publication boundary as a process exit would.
// The next CLI reader must fail closed and the next import must restore bytes,
// modes and absent entries before proceeding.
func TestInterruptedImport(t *testing.T) {
	for _, kind := range []string{"new", "update", "new-cluster"} {
		for stop := 0; stop <= 2; stop++ {
			t.Run(fmt.Sprintf("%s-%d", kind, stop), func(t *testing.T) {
				root := testRoot(t)
				o := addOptions{cluster: "inbox", slug: "note", summary: "New", stdin: true, noCommit: true}
				if kind == "new-cluster" {
					root = t.TempDir()
					t.Setenv("CATALOG_ROOT", root)
					write(t, root+"/library/INDEX.md", "# Library\n")
					o.hintEN, o.hintRU = "notes", "заметки"
				}
				if kind == "update" {
					o.slug = "service-guide"
					o.update = true
					o.expected = digest(collect(t, root), "library/inbox/service-guide.md")
				}
				idx := root + "/library/INDEX.md"
				if kind != "new-cluster" {
					idx = root + "/library/inbox/INDEX.md"
				}
				if err := os.Chmod(idx, 0600); err != nil {
					t.Fatal(err)
				}
				orig := collect(t, root)
				stopAfter(t, root, o, stop)
				invoke(t, conflict, "", "list")
				invoke(t, integrity, "", "add", "--cluster", "inbox", "--slug", "retry", "--summary", "Retry", "--stdin")
				after := collect(t, root)
				if !slices.Equal(after.Names(), orig.Names()) || after.Digest() != orig.Digest() {
					t.Fatal("preimage not restored")
				}
				for name, f := range orig {
					if f.Mode != after[name].Mode {
						t.Errorf("mode changed: %s", name)
					}
				}
			})
		}
	}
}

func stopAfter(t *testing.T, root string, o addOptions, n int) {
	t.Helper()
	startImport(t, root, o, "new content", n)
}

func startImport(t *testing.T, root string, o addOptions, body string, n int) *transaction {
	t.Helper()
	dir, err := schema.OpenDir(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dir.Close() })
	lib, err := (&cli{dir: dir}).libraryRoot()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lib.Close() })
	c := &cli{in: bytes.NewBufferString(body), dir: dir, root: root, tree: collect(t, root), out: io.Discard}
	p, err := c.plan(o)
	if err != nil {
		t.Fatal(err)
	}
	tx := transaction{cli: c, library: lib}
	if err := tx.prepare(p, o.noCommit); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tx.staging.Close() })
	if len(tx.Ops) != 2 {
		t.Fatalf("expected 2 operations, got %d", len(tx.Ops))
	}
	for i := range n {
		if err := tx.move(i, false); err != nil {
			t.Fatal(err)
		}
	}
	return &tx
}

func TestRollbackChecksDisplacedEdit(t *testing.T) {
	root := testRoot(t)
	o := addOptions{cluster: "inbox", slug: "note", summary: "New", stdin: true, noCommit: true}
	tx := startImport(t, root, o, "new content", 2)
	// A user can keep writing through a descriptor across a rename.
	const index = "/library/inbox/INDEX.md"
	editor, err := os.OpenFile(root+index, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer editor.Close()
	for i := range slices.Backward(tx.Ops) {
		if err := tx.move(i, true); err != nil {
			t.Fatal(err)
		}
	}
	const draft = "Independent update\n"
	if _, err := editor.WriteString(draft); err != nil {
		t.Fatal(err)
	}
	if err := tx.finishRollback(); err == nil {
		t.Fatal("rollback discarded the edit displaced into staging")
	}
	staged := root + "/library/" + pending
	if !strings.HasSuffix(read(t, staged+"/1"), draft) || read(t, root+index) != read(t, validRoot+index) {
		t.Fatal("rollback did not preserve both versions")
	}
	if _, err := os.Stat(staged + "/journal"); err != nil {
		t.Fatal(err)
	}
}

func TestGitConcurrentStaging(t *testing.T) {
	root := gitFixture(t)
	old := gitTest(t, root, "rev-parse", "HEAD")
	write(t, root+"/draft.md", "private draft\n")
	o := addOptions{cluster: "inbox", slug: "note", summary: "New", stdin: true}
	tx := startImport(t, root, o, "[Draft](../../draft.md)", 2)
	// Staged after preflight, before validation. It is not part of this import.
	gitTest(t, root, "add", "draft.md")
	if err := tx.commit("Import note"); err == nil {
		t.Fatal("a concurrently staged file satisfied a committed link")
	}
	if err := tx.rollback(); err != nil {
		t.Fatal(err)
	}
	if got := gitTest(t, root, "status", "--porcelain"); got != "A  draft.md" || gitTest(t, root, "rev-parse", "HEAD") != old {
		t.Fatalf("changed HEAD or lost concurrent staging: %q", got)
	}
}

func TestCommitUsesValidatedSnapshot(t *testing.T) {
	root := gitFixture(t)
	o := addOptions{cluster: "inbox", slug: "note", summary: "New", stdin: true}
	tx := startImport(t, root, o, "Reviewed note", 2)
	const file = "library/inbox/note.md"
	gitTest(t, root, "add", file, "library/inbox/INDEX.md")
	oid := gitTest(t, root, "write-tree")
	if err := tx.checkStaged(oid); err != nil {
		t.Fatal(err)
	}
	// Neither Git's shared index nor the worktree is immutable.
	write(t, root+"/draft.md", "Unrelated work\n")
	gitTest(t, root, "add", "draft.md")
	write(t, root+"/"+file, "New draft\n")
	if err := tx.commitSnapshot(oid, "Import note"); err != nil {
		t.Fatal(err)
	}
	if gitTest(t, root, "rev-parse", "HEAD^{tree}") != oid || gitTest(t, root, "show", "HEAD:"+file) != "Reviewed note" {
		t.Fatal("published unchecked changes")
	}
	if gitTest(t, root, "diff", "--cached", "--name-only") != "draft.md" || read(t, root+"/"+file) != "New draft\n" {
		t.Fatal("lost concurrent work")
	}
	if err := tx.finish(); err == nil {
		t.Fatal("retired the journal despite a conflict")
	}
}

func TestPublishRequiresOriginalParent(t *testing.T) {
	root := gitFixture(t)
	write(t, root+"/README.md", "Original\n")
	gitTest(t, root, "add", "README.md")
	gitTest(t, root, "commit", "-qm", "Initial README")
	o := addOptions{cluster: "inbox", slug: "note", summary: "New", stdin: true}
	tx := startImport(t, root, o, "Pending note", 2)
	gitTest(t, root, "add", "library/inbox/note.md", "library/inbox/INDEX.md")
	tree := gitTest(t, root, "write-tree")
	if err := tx.checkStaged(tree); err != nil {
		t.Fatal(err)
	}
	const msg = "Import note"
	candidate := gitTest(t, root, "commit-tree", tree, "-p", tx.GitHead, "-m", msg)
	if err := tx.publishCommit(candidate, gitTest(t, root, "rev-parse", "HEAD^{tree}"), msg); err == nil {
		t.Fatal("published a different tree")
	}
	// A separate writer advances the real ref between validation and
	// publication. Its commit must remain HEAD, including its full tree.
	write(t, root+"/README.md", "Independent edit\n")
	gitTest(t, root, "commit", "--only", "-qm", "Concurrent edit", "--", "README.md")
	next := gitTest(t, root, "rev-parse", "HEAD")
	if err := tx.publishCommit(candidate, tree, msg); err == nil {
		t.Fatal("replaced the concurrent commit")
	}
	if err := tx.rollback(); err != nil {
		t.Fatal(err)
	}
	if gitTest(t, root, "rev-parse", "HEAD") != next || gitTest(t, root, "show", "HEAD:README.md") != "Independent edit" {
		t.Fatal("lost the concurrent commit")
	}
	if changes := gitTest(t, root, "status", "--porcelain"); changes != "" {
		t.Fatalf("partial import after conflict: %s", changes)
	}
}

func TestInterruptedImportWithExternalEdit(t *testing.T) {
	root := testRoot(t)
	o := addOptions{cluster: "inbox", slug: "note", summary: "New", stdin: true, noCommit: true}
	stopAfter(t, root, o, 1)
	name := root + "/library/inbox/note.md"
	write(t, name, "Unrelated edit")
	invoke(t, conflict, "", "add", "--slug", "retry", "--cluster", "inbox", "--summary", "Retry", "--stdin")
	if read(t, name) != "Unrelated edit" {
		t.Error("overwrote a third party edit")
	}
	if _, err := os.Stat(root + "/library/" + pending + "/journal"); err != nil {
		t.Fatal(err)
	}
}

func TestSuccessfulRetryAfterInterruption(t *testing.T) {
	root := testRoot(t)
	const entry = "library/inbox/service-guide.md"
	before := collect(t, root)
	o := addOptions{cluster: "inbox", slug: "service-guide", summary: "Changed", stdin: true, noCommit: true, update: true, expected: digest(before, entry)}
	stopAfter(t, root, o, 2)
	invoke(t, 0, "a fresh entry", "add", "--slug", "retry", "--cluster", "inbox", "--summary", "Retry", "--stdin", "--no-commit")
	if read(t, root+"/"+entry) != string(before[entry].Data) || read(t, root+"/library/inbox/retry.md") != "a fresh entry\n" {
		t.Fatal("incorrect content after recovery and retry")
	}
	idx := read(t, root+"/library/inbox/INDEX.md")
	if !strings.Contains(idx, string(before["library/inbox/INDEX.md"].Data)) || strings.Count(idx, "(retry.md)") != 1 {
		t.Fatal("incorrect index after recovery and retry")
	}
	invoke(t, 0, "", "lint")
}

func TestInterruptedBeforeIndexWrite(t *testing.T) {
	root := testRoot(t)
	o := addOptions{cluster: "inbox", slug: "note", summary: "New", stdin: true, noCommit: true}
	stopAfter(t, root, o, 1)
	idx := root + "/library/inbox/INDEX.md"
	edit := read(t, idx) + "\nSeparate edit\n"
	write(t, idx, edit)
	invoke(t, integrity, "", "add", "--slug", "retry", "--cluster", "inbox", "--summary", "Retry", "--stdin")
	if read(t, idx) != edit {
		t.Fatal("overwrote an uninstalled destination")
	}
	if _, err := os.Stat(root + "/library/inbox/note.md"); !os.IsNotExist(err) {
		t.Fatal("the partially installed note was not rolled back")
	}
}

func TestUnrecognizedTransaction(t *testing.T) {
	for _, name := range []string{"journal", "catalog-transaction"} {
		t.Run(name, func(t *testing.T) {
			root := testRoot(t)
			dir := root + "/library/" + pending
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			write(t, dir+"/other", "Unrelated")
			if err := os.Symlink("other", dir+"/"+name); err != nil {
				t.Fatal(err)
			}
			invoke(t, conflict, "test", "add", "--slug", "retry", "--cluster", "inbox", "--summary", "Retry", "--stdin")
			if read(t, dir+"/other") != "Unrelated" {
				t.Fatal("unrecognized staging directory changed")
			}
		})
	}
}

func TestRecoveryProtectsNewStagedWork(t *testing.T) {
	root := gitFixture(t)
	o := addOptions{cluster: "inbox", slug: "note", summary: "New", stdin: true}
	stopAfter(t, root, o, 2)
	const entry = "library/inbox/note.md"
	write(t, root+"/"+entry, "Staged after interruption\n")
	gitTest(t, root, "add", entry)
	invoke(t, conflict, "", "add", "--slug", "retry", "--cluster", "inbox", "--summary", "Retry", "--stdin")
	if got := gitTest(t, root, "show", ":"+entry); got != "Staged after interruption" {
		t.Fatal("lost third-party staging")
	}
}

func TestGitRejectsIncompletePackage(t *testing.T) {
	root := gitFixture(t)
	write(t, root+"/.gitignore", "library/writing/demo/references/*\n")
	gitTest(t, root, "add", ".gitignore")
	gitTest(t, root, "commit", "-qm", "Ignore local data")
	src := t.TempDir()
	const base = validRoot + "/library/writing/english-editor/"
	for _, name := range []string{"catalog.json", "SKILL.md"} {
		write(t, src+"/"+name, strings.ReplaceAll(read(t, base+name), "english-editor", "demo"))
	}
	write(t, src+"/references/reviewed.md", "must ship")
	before := collect(t, root).Digest()
	invoke(t, conflict, "", "add", "--dir", src, "--cluster", "writing", "--slug", "demo", "--summary", "Edit English prose.")
	if collect(t, root).Digest() != before || gitTest(t, root, "status", "--porcelain") != "" {
		t.Fatal("incomplete package left behind")
	}
}

func TestGitCrashBeforeAndAfterCommit(t *testing.T) {
	for _, committed := range []bool{false, true} {
		t.Run(fmt.Sprint(committed), func(t *testing.T) {
			root := gitFixture(t)
			o := addOptions{cluster: "inbox", slug: "note", summary: "New", stdin: true}
			before := collect(t, root).Digest()
			stopAfter(t, root, o, 2)
			gitTest(t, root, "add", "library/inbox")
			if committed {
				gitTest(t, root, "commit", "-qm", "Completed import")
			}
			invoke(t, integrity, "", "add", "--slug", "retry", "--cluster", "inbox", "--summary", "Retry", "--stdin")
			if got := gitTest(t, root, "status", "--porcelain"); got != "" {
				t.Error(got)
			}
			if committed && read(t, root+"/library/inbox/note.md") != "new content\n" {
				t.Fatal("lost committed file")
			}
			if !committed && collect(t, root).Digest() != before {
				t.Fatal("failed to restore staged import")
			}
		})
	}
}

func TestVerifyPreimageBeforeDisposal(t *testing.T) {
	root := testRoot(t)
	o := addOptions{cluster: "inbox", slug: "note", summary: "New", stdin: true, noCommit: true}
	stopAfter(t, root, o, 2)
	// This is the state after an exchange if an editor wrote between
	// the original digest check and the rename.
	const external = "Unrelated index update\n"
	staged := root + "/library/" + pending
	write(t, staged+"/1", external)
	lib, err := os.OpenRoot(root + "/library")
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	stage, err := lib.OpenRoot(pending)
	if err != nil {
		t.Fatal(err)
	}
	defer stage.Close()
	tx := transaction{library: lib, staging: stage}
	if err := schema.Decode([]byte(read(t, staged+"/journal")), &tx.journal); err != nil {
		t.Fatal(err)
	}
	if err := tx.finish(); err == nil {
		t.Fatal("discarded an unrelated version")
	}
	if read(t, staged+"/1") != external {
		t.Fatal("lost concurrent edit")
	}
}
