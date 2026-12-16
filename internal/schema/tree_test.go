package schema

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/sys/unix"
)

func TestSnapshotRejectsUnsafeInputs(t *testing.T) {
	for _, tc := range []struct {
		name   string
		create func(string, string) error
	}{
		{"hardlink", func(p, q string) error { return os.Link(p, q) }},
		{"symlink", func(p, q string) error { return os.Symlink(p, q) }},
		{"dangling", func(p, q string) error { return os.Symlink("absent", q) }},
		{"directory symlink", func(p, q string) error { return os.Symlink(filepath.Dir(p), q) }},
		{"fifo", func(p, q string) error { return unix.Mkfifo(q, 0600) }},
		{"submodule", func(p, q string) error { return os.MkdirAll(q+"/.git", 0700) }},
		{"fold collision", func(p, q string) error { return os.WriteFile(q+".MD", nil, 0600) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			f := filepath.Join(dir, "Test.md")
			if err := os.WriteFile(f, []byte("hello"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := tc.create(f, filepath.Join(dir, "test")); err != nil {
				t.Fatal(err)
			}
			root, err := OpenDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if _, err := Snapshot(root); err == nil {
				t.Error("accepted unsafe input")
			}
			if _, _, err := Import(dir); err == nil {
				t.Error("imported unsafe input")
			}
		})
	}
}

func TestImportExclusionsAndReadBoundaries(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{".git", "node_modules", "build", "references"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "item.txt"), []byte("content"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	files, exclusions, err := Import(dir)
	if err != nil || !slices.Equal(exclusions, []string{".git", "build", "node_modules"}) || len(files) != 2 || !files.Has("references/item.txt") {
		t.Fatalf("files=%v, exclusions=%v, err=%v", files.Names(), exclusions, err)
	}
	root, err := OpenDir(dir + "/references")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if _, err := ReadAt(root, "../build/item.txt"); err == nil {
		t.Error("parent traversal accepted")
	}
	if err := os.Symlink(dir+"/references", dir+"/link"); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(dir + "/link/item.txt"); err == nil {
		t.Error("followed intermediate symlink")
	}
	if _, err := OpenDir(dir + "/link"); err == nil {
		t.Error("opened linked root")
	}
}
