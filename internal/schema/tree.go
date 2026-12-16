package schema

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// A Tree owns the bytes that were validated. Consumers never reopen an
// unchecked name when returning a resource or adding a file to the index.
type Tree map[string]File

type File struct {
	Mode fs.FileMode
	Data []byte
}

func (t Tree) Names() []string { return slices.Sorted(maps.Keys(t)) }

func (t Tree) Has(name string) bool {
	f, ok := t[name]
	return ok && f.Mode.IsRegular()
}

func (t Tree) Sub(dir string) Tree {
	sub := make(Tree)
	for p, f := range t {
		if name, ok := strings.CutPrefix(p, dir+"/"); ok {
			sub[name] = f
		}
	}
	return sub
}

// Digest implements the vendor listing hash. Directory entries do not
// contribute a row. Sorting Go strings is sorting their UTF-8 bytes.
func (t Tree) Digest() string {
	h := sha256.New()
	for _, name := range t.Names() {
		f := t[name]
		if f.Mode.IsRegular() {
			exec := 0
			if f.Mode.Perm()&0111 != 0 {
				exec = 1
			}
			fmt.Fprintf(h, "%s\t%d\t%x\n", name, exec, sha256.Sum256(f.Data))
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// OpenDir pins a directory without following even intermediate symlinks.
// The supported catalog hosts are Linux.
func OpenDir(name string) (*os.File, error) {
	fd, err := unix.Openat2(unix.AT_FDCWD, name, &unix.OpenHow{
		Flags:   unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC,
		Resolve: unix.RESOLVE_NO_SYMLINKS,
	})
	if err != nil {
		return nil, &os.PathError{Op: "open directory", Path: name, Err: err}
	}
	return os.NewFile(uintptr(fd), name), nil
}

func ReadFile(name string) (File, error) {
	dir, err := OpenDir(path.Dir(name))
	if err != nil {
		return File{}, err
	}
	defer dir.Close()
	return ReadAt(dir, path.Base(name))
}

func ReadAt(dir *os.File, name string) (File, error) {
	if !ValidPath(name) || name != path.Base(name) {
		return File{}, errors.New("expected a single relative file name")
	}
	var before unix.Stat_t
	if err := unix.Fstatat(int(dir.Fd()), name, &before, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return File{}, err
	}
	if before.Mode&unix.S_IFMT != unix.S_IFREG || before.Nlink != 1 {
		return File{}, errors.New("not a single-link regular file")
	}
	f, err := openChild(dir, name, unix.O_NONBLOCK)
	if err != nil {
		return File{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return File{}, err
	}
	now := info.Sys().(*syscall.Stat_t)
	if !info.Mode().IsRegular() || now.Nlink != 1 || before.Ino != now.Ino || before.Dev != now.Dev {
		return File{}, errors.New("file changed during open")
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return File{}, err
	}
	if int64(len(data)) != info.Size() {
		return File{}, errors.New("file changed during read")
	}
	return File{info.Mode(), data}, nil
}

func openChild(dir *os.File, name string, flags int) (*os.File, error) {
	fd, err := unix.Openat(int(dir.Fd()), name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|flags, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), name), nil
}

type reader struct {
	tree      Tree
	importing bool
	subtree   bool
	excluded  []string
}

func Snapshot(root *os.File) (Tree, error) {
	return snapshot(root, false)
}

// Subtree verifies an individual library directory before publication or
// rollback. Unlike the repository root, it cannot hide VCS or cache files.
func Subtree(root *os.File) (Tree, error) {
	return snapshot(root, true)
}

func snapshot(root *os.File, subtree bool) (Tree, error) {
	dir, err := openChild(root, ".", unix.O_DIRECTORY)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	r := reader{tree: make(Tree), subtree: subtree}
	err = r.walk(dir, "")
	return r.tree, err
}

func Import(dir string) (Tree, []string, error) {
	root, err := OpenDir(dir)
	if err != nil {
		return nil, nil, err
	}
	defer root.Close()
	r := reader{tree: make(Tree), importing: true}
	err = r.walk(root, "")
	return r.tree, r.excluded, err
}

func (r *reader) ignore(name string) bool {
	switch path.Base(name) {
	case ".git":
		return name == ".git"
	case ".venv", "venv", ".cache", "__pycache__", "node_modules", ".DS_Store",
		".pytest_cache", ".mypy_cache", ".ruff_cache":
		return true
	case "dist", "build", "target", ".tox", ".hg", ".svn":
		return r.importing
	}
	return r.importing && slices.Contains([]string{".pyc", ".pyo", ".o", ".class"}, path.Ext(name))
}

func (r *reader) walk(dir *os.File, prefix string) error {
	children, err := dir.ReadDir(-1)
	if err != nil {
		return err
	}
	slices.SortFunc(children, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	seen := make(map[string]bool)
	for _, child := range children {
		name := path.Join(prefix, child.Name())
		if r.ignore(name) {
			if r.subtree || !r.importing && (strings.HasPrefix(name, "library/") || strings.HasPrefix(name, "active/")) {
				return fmt.Errorf("unexpected cache or dependency path %q", name)
			}
			r.excluded = append(r.excluded, name)
			continue
		}
		k := Fold(child.Name())
		if !ValidPath(name) || seen[k] || k == ".git" || k == ".gitmodules" {
			return fmt.Errorf("invalid, colliding or nested Git path %q", name)
		}
		seen[k] = true
		if err := r.visit(dir, child, name); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func (r *reader) visit(dir *os.File, child fs.DirEntry, name string) error {
	if child.IsDir() {
		f, err := openChild(dir, child.Name(), unix.O_DIRECTORY)
		if err != nil {
			return err
		}
		defer f.Close()
		r.tree[name] = File{Mode: fs.ModeDir}
		return r.walk(f, name)
	}
	if !child.Type().IsRegular() {
		return errors.New("links and special files are forbidden")
	}
	file, err := ReadAt(dir, child.Name())
	if err != nil {
		return err
	}
	r.tree[name] = file
	return nil
}
