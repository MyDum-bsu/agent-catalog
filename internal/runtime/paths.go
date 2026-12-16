// Package runtime handles offline package preparation, host capability bindings,
// readiness verification, and allowlisted sandboxed execution.
package runtime

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	"golang.org/x/sys/unix"
)

// ErrorKind classifies runtime failures for CLI exit code mapping and JSON reporting.
type ErrorKind string

const (
	ErrUsage            ErrorKind = "usage"
	ErrNotFound         ErrorKind = "not-found"
	ErrWrongHost        ErrorKind = "wrong-host"
	ErrNeedsPrepare     ErrorKind = "needs-prepare"
	ErrNeedsBinding     ErrorKind = "needs-binding"
	ErrInstructionsOnly ErrorKind = "instructions-only"
	ErrUnavailable      ErrorKind = "unavailable"
	ErrIntegrity        ErrorKind = "integrity"
	ErrPolicy           ErrorKind = "policy"
	ErrConflict         ErrorKind = "conflict"
)

// Error is a typed runtime error carrying a machine-readable kind and status label.
type Error struct {
	Kind    ErrorKind
	Status  string
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Status, e.Message, e.Err)
	}
	if e.Status != "" {
		return fmt.Sprintf("%s: %s", e.Status, e.Message)
	}
	return e.Message
}

func (e *Error) Unwrap() error { return e.Err }

func fail(kind ErrorKind, status, msg string, err error) error {
	return &Error{Kind: kind, Status: status, Message: msg, Err: err}
}

// KindOf extracts the ErrorKind from an error, defaulting to ErrUnavailable.
func KindOf(err error) ErrorKind {
	var re *Error
	if errors.As(err, &re) {
		return re.Kind
	}
	return ErrUnavailable
}

// HostRole returns the current local host role (worker, hub, laptop) if known.
func HostRole() string {
	if host := strings.TrimSpace(os.Getenv("CATALOG_HOST")); host != "" {
		return host
	}
	name, _ := os.Hostname()
	switch name {
	case "cloud-worker", "cloud-hub", "laptop":
		return strings.TrimPrefix(name, "cloud-")
	}
	return ""
}

// ValidHostRole reports whether role is one of the canonical host roles.
func ValidHostRole(role string) bool {
	return role == "hub" || role == "worker" || role == "laptop"
}

// Paths holds XDG-derived private directories for agent-catalog.
type Paths struct {
	Home       string
	DataDir    string
	ConfigDir  string
	StateDir   string
	CacheDir   string
	HostsFile  string
	Releases   string
	Sources    string
	Envs       string
	DefaultBin string
}

// ResolvePaths resolves XDG overrides relative to HOME.
func ResolvePaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return Paths{}, errors.New("cannot resolve user home directory")
	}
	home = filepath.Clean(home)
	xdg := func(env, fallback string) string {
		if v := strings.TrimSpace(os.Getenv(env)); v != "" && filepath.IsAbs(v) {
			return filepath.Clean(v)
		}
		return filepath.Join(home, fallback)
	}
	data := filepath.Join(xdg("XDG_DATA_HOME", ".local/share"), "agent-catalog")
	config := filepath.Join(xdg("XDG_CONFIG_HOME", ".config"), "agent-catalog")
	state := filepath.Join(xdg("XDG_STATE_HOME", ".local/state"), "agent-catalog")
	cache := filepath.Join(xdg("XDG_CACHE_HOME", ".cache"), "agent-catalog")
	return Paths{
		Home:       home,
		DataDir:    data,
		ConfigDir:  config,
		StateDir:   state,
		CacheDir:   cache,
		HostsFile:  filepath.Join(config, "hosts.json"),
		Releases:   filepath.Join(data, "releases"),
		Sources:    filepath.Join(data, "sources"),
		Envs:       filepath.Join(data, "env"),
		DefaultBin: filepath.Join(home, ".local/bin"),
	}, nil
}

// ExpandHome expands a leading ~/ using home. Relative paths are left as-is.
func ExpandHome(home, p string) string {
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[2:])
	}
	return p
}

// OpenRegularNoFollow opens an absolute path strictly without following the final
// component as a symlink, verifying it is a regular file.
func OpenRegularNoFollow(absPath string) (*os.File, os.FileInfo, error) {
	if !filepath.IsAbs(absPath) {
		return nil, nil, fmt.Errorf("path must be absolute: %q", absPath)
	}
	clean := filepath.Clean(absPath)
	fd, err := unix.Openat(unix.AT_FDCWD, clean, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	f := os.NewFile(uintptr(fd), clean)
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	if !info.Mode().IsRegular() {
		f.Close()
		return nil, nil, fmt.Errorf("not a regular file: %s", clean)
	}
	return f, info, nil
}

// FileSHA256 hashes a regular non-symlink file via an opened descriptor.
func FileSHA256(absPath string) (string, os.FileInfo, error) {
	f, info, err := OpenRegularNoFollow(absPath)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", nil, err
	}
	return hex.EncodeToString(h.Sum(nil)), info, nil
}

// ReadRegularLimit reads a regular non-symlink file up to maxBytes.
func ReadRegularLimit(absPath string, maxBytes int64) ([]byte, os.FileInfo, error) {
	f, info, err := OpenRegularNoFollow(absPath)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	if info.Size() > maxBytes {
		return nil, nil, fmt.Errorf("file %s exceeds %d byte limit", absPath, maxBytes)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, nil, fmt.Errorf("file %s exceeds %d byte limit", absPath, maxBytes)
	}
	return data, info, nil
}

// WriteFileAtomic writes data with mode using a sibling temp file, fsync, rename, and dir fsync.
func WriteFileAtomic(dst string, data []byte, mode fs.FileMode) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-"+filepath.Base(dst)+"-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return err
	}
	cleanup = false
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

// ReadSourceTree safely snapshots a package source directory using pinned file descriptors,
// rejecting symlinks, hardlinks, devices, case-folding collisions, and nested .gitmodules.
// A top-level .git directory is skipped (allowing verified Git checkouts).
func ReadSourceTree(dir string) (schema.Tree, error) {
	root, err := schema.OpenDir(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	tree := make(schema.Tree)
	if err := walkSource(root, "", tree); err != nil {
		return nil, err
	}
	return tree, nil
}

func walkSource(dir *os.File, prefix string, tree schema.Tree) error {
	children, err := dir.ReadDir(-1)
	if err != nil {
		return err
	}
	slices.SortFunc(children, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	seen := make(map[string]bool)
	for _, child := range children {
		name := path.Join(prefix, child.Name())
		if name == ".git" {
			continue
		}
		k := schema.Fold(child.Name())
		if !schema.ValidPath(name) || seen[k] || k == ".git" || k == ".gitmodules" {
			return fmt.Errorf("invalid, colliding or nested Git path %q", name)
		}
		seen[k] = true
		if child.IsDir() {
			fd, err := unix.Openat(int(dir.Fd()), child.Name(), unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			sub := os.NewFile(uintptr(fd), name)
			tree[name] = schema.File{Mode: fs.ModeDir}
			err = walkSource(sub, name, tree)
			sub.Close()
			if err != nil {
				return err
			}
			continue
		}
		if !child.Type().IsRegular() {
			return fmt.Errorf("%s: links and special files are forbidden", name)
		}
		f, err := schema.ReadAt(dir, child.Name())
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		tree[name] = f
	}
	return nil
}

// GitTreeOID computes the exact Git tree object ID (40-hex SHA-1 or 64-hex SHA-256)
// for a validated schema.Tree.
func GitTreeOID(tree schema.Tree, useSHA256 bool) string {
	newHash := func() hash.Hash {
		if useSHA256 {
			return sha256.New()
		}
		return sha1.New()
	}
	type node struct {
		files map[string]schema.File
		dirs  map[string]*node
	}
	newNode := func() *node {
		return &node{files: make(map[string]schema.File), dirs: make(map[string]*node)}
	}
	root := newNode()
	for name, f := range tree {
		if !f.Mode.IsRegular() {
			continue
		}
		parts := strings.Split(name, "/")
		cur := root
		for _, p := range parts[:len(parts)-1] {
			next, ok := cur.dirs[p]
			if !ok {
				next = newNode()
				cur.dirs[p] = next
			}
			cur = next
		}
		cur.files[parts[len(parts)-1]] = f
	}

	var hashDir func(*node) []byte
	hashDir = func(n *node) []byte {
		type entry struct {
			sortKey string
			mode    string
			name    string
			oid     []byte
		}
		var entries []entry
		for name, f := range n.files {
			mode := "100644"
			if f.Mode.Perm()&0111 != 0 {
				mode = "100755"
			}
			h := newHash()
			fmt.Fprintf(h, "blob %d\x00", len(f.Data))
			h.Write(f.Data)
			entries = append(entries, entry{sortKey: name, mode: mode, name: name, oid: h.Sum(nil)})
		}
		for name, child := range n.dirs {
			if len(child.files) == 0 && len(child.dirs) == 0 {
				continue
			}
			entries = append(entries, entry{sortKey: name + "/", mode: "40000", name: name, oid: hashDir(child)})
		}
		slices.SortFunc(entries, func(a, b entry) int { return strings.Compare(a.sortKey, b.sortKey) })
		var body []byte
		for _, e := range entries {
			body = fmt.Appendf(body, "%s %s\x00", e.mode, e.name)
			body = append(body, e.oid...)
		}
		h := newHash()
		fmt.Fprintf(h, "tree %d\x00", len(body))
		h.Write(body)
		return h.Sum(nil)
	}
	return hex.EncodeToString(hashDir(root))
}

// VerifyNotWorldWritable checks that a file or directory is not world-writable
// and not owned by an unexpected foreign user.
func VerifyOwnedNonWorldWritable(info os.FileInfo) error {
	if info.Mode().Perm()&0002 != 0 {
		return errors.New("path is world-writable")
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	uid := uint32(os.Geteuid())
	if st.Uid != uid && st.Uid != 0 {
		return fmt.Errorf("unexpected owner uid %d (expected %d or 0)", st.Uid, uid)
	}
	return nil
}
