// Package sync implements transactional, renameat2-atomic cross-host synchronization,
// 0600 ownership ledger management, reversible quarantine, 7-harness rule pre-provisioning,
// and Ed25519-signed out-of-tree release promotion and auto-update.
package sync

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// Test hook allowing deterministic simulation of cross-device quarantine refusal.
var sameDeviceCheck = func(a, b uint64) bool { return a == b }

// EntryStat describes a directory entry inspected strictly without following symlinks.
type EntryStat struct {
	Exists       bool   `json:"exists"`
	Dev          uint64 `json:"dev,omitempty"`
	Ino          uint64 `json:"ino,omitempty"`
	Mode         uint32 `json:"mode,omitempty"`
	MtimeNsec    int64  `json:"mtime_nsec,omitempty"`
	IsSymlink    bool   `json:"is_symlink,omitempty"`
	IsDir        bool   `json:"is_dir,omitempty"`
	IsRegular    bool   `json:"is_regular,omitempty"`
	RawTarget    string `json:"raw_target,omitempty"`
	TargetStatus string `json:"target_status,omitempty"` // "ok" | "missing" | "loop" | "error"
	ResolvedPath string `json:"resolved_path,omitempty"`
	ContentSHA   string `json:"content_sha,omitempty"`
}

// openSafeDir walks every path component from "/" using O_NOFOLLOW|O_DIRECTORY,
// verifying a stable, non-symlink, user-owned parent chain without writable foreign parents.
// Components inside home must be owned by current euid and not world-writable.
func openSafeDir(home, absDir string) (*os.File, unix.Stat_t, error) {
	if !filepath.IsAbs(absDir) {
		return nil, unix.Stat_t{}, fmt.Errorf("path must be absolute: %q", absDir)
	}
	clean := filepath.Clean(absDir)
	homeClean := filepath.Clean(home)
	uid := uint32(os.Geteuid())

	fd, err := unix.Openat(unix.AT_FDCWD, "/", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, unix.Stat_t{}, err
	}
	cur := os.NewFile(uintptr(fd), "/")

	if clean == "/" {
		var st unix.Stat_t
		if err := unix.Fstat(int(cur.Fd()), &st); err != nil {
			cur.Close()
			return nil, unix.Stat_t{}, err
		}
		return cur, st, nil
	}

	parts := strings.Split(strings.TrimPrefix(clean, "/"), "/")
	built := ""
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			cur.Close()
			return nil, unix.Stat_t{}, fmt.Errorf("invalid path component %q in %s", part, absDir)
		}
		built += "/" + part
		nextFd, err := unix.Openat(int(cur.Fd()), part, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		if err != nil {
			cur.Close()
			return nil, unix.Stat_t{}, &os.PathError{Op: "openSafeDir", Path: built, Err: err}
		}
		cur.Close()
		cur = os.NewFile(uintptr(nextFd), built)
		var st unix.Stat_t
		if err := unix.Fstat(int(cur.Fd()), &st); err != nil {
			cur.Close()
			return nil, unix.Stat_t{}, err
		}
		if err := validateDirSafety(homeClean, built, st, uid); err != nil {
			cur.Close()
			return nil, unix.Stat_t{}, err
		}
	}
	var st unix.Stat_t
	if err := unix.Fstat(int(cur.Fd()), &st); err != nil {
		cur.Close()
		return nil, unix.Stat_t{}, err
	}
	return cur, st, nil
}

// ensureSafeDir opens absDir, creating missing subdirectories safely inside home
// (never creating outside home and never traversing symlinks or unsafe parents).
func ensureSafeDir(home, absDir string, perm uint32) (*os.File, unix.Stat_t, error) {
	if f, st, err := openSafeDir(home, absDir); err == nil {
		return f, st, nil
	} else if !errors.Is(err, os.ErrNotExist) && !errors.Is(err, syscall.ENOENT) {
		return nil, unix.Stat_t{}, err
	}

	clean := filepath.Clean(absDir)
	homeClean := filepath.Clean(home)
	if !pathWithin(homeClean, clean) {
		return nil, unix.Stat_t{}, fmt.Errorf("refusing to create directory outside home: %s", clean)
	}
	uid := uint32(os.Geteuid())

	// First open home safely to verify the existing prefix.
	cur, st, err := openSafeDir(homeClean, homeClean)
	if err != nil {
		return nil, unix.Stat_t{}, err
	}
	if clean == homeClean {
		return cur, st, nil
	}
	rel, err := filepath.Rel(homeClean, clean)
	if err != nil {
		cur.Close()
		return nil, unix.Stat_t{}, err
	}
	built := homeClean
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		built = filepath.Join(built, part)
		if err := unix.Mkdirat(int(cur.Fd()), part, perm); err != nil && !errors.Is(err, syscall.EEXIST) {
			cur.Close()
			return nil, unix.Stat_t{}, &os.PathError{Op: "mkdirat", Path: built, Err: err}
		}
		nextFd, err := unix.Openat(int(cur.Fd()), part, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		if err != nil {
			cur.Close()
			return nil, unix.Stat_t{}, &os.PathError{Op: "openSafeDir", Path: built, Err: err}
		}
		_ = cur.Sync()
		cur.Close()
		cur = os.NewFile(uintptr(nextFd), built)
		if err := unix.Fstat(int(cur.Fd()), &st); err != nil {
			cur.Close()
			return nil, unix.Stat_t{}, err
		}
		if err := validateDirSafety(homeClean, built, st, uid); err != nil {
			cur.Close()
			return nil, unix.Stat_t{}, err
		}
	}
	return cur, st, nil
}

func validateDirSafety(homeClean, curPath string, st unix.Stat_t, uid uint32) error {
	if st.Mode&unix.S_IFMT != unix.S_IFDIR {
		return fmt.Errorf("not a directory: %s", curPath)
	}
	if pathWithin(homeClean, curPath) {
		if st.Uid != uid {
			return fmt.Errorf("foreign owner uid %d on %s", st.Uid, curPath)
		}
		if st.Mode&0002 != 0 {
			return fmt.Errorf("world-writable directory under home: %s", curPath)
		}
		return nil
	}
	// Ancestors outside home: reject writable foreign non-root parents and non-sticky world-writable dirs.
	if st.Uid != uid && st.Uid != 0 && st.Mode&0022 != 0 {
		return fmt.Errorf("writable foreign parent directory: %s", curPath)
	}
	if st.Mode&0002 != 0 && st.Mode&unix.S_ISVTX == 0 {
		return fmt.Errorf("world-writable non-sticky parent directory: %s", curPath)
	}
	return nil
}

func pathWithin(base, target string) bool {
	rel, err := filepath.Rel(filepath.Clean(base), filepath.Clean(target))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
}

// inspectEntry inspects name inside pinned directory dirFd without following symlinks.
// If hashRegular is true, it also computes the SHA-256 of a regular file.
func inspectEntry(dir *os.File, parentPath, name string, hashRegular bool) (EntryStat, error) {
	var st unix.Stat_t
	err := unix.Fstatat(int(dir.Fd()), name, &st, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, syscall.ENOENT) {
		return EntryStat{Exists: false}, nil
	}
	if err != nil {
		return EntryStat{}, err
	}
	es := EntryStat{
		Exists:    true,
		Dev:       st.Dev,
		Ino:       st.Ino,
		Mode:      st.Mode,
		MtimeNsec: st.Mtim.Nano(),
	}
	switch st.Mode & unix.S_IFMT {
	case unix.S_IFLNK:
		es.IsSymlink = true
		raw, err := readlinkAt(int(dir.Fd()), name)
		if err != nil {
			return EntryStat{}, err
		}
		es.RawTarget = raw
		status, resolved := checkSymlinkTarget(filepath.Join(parentPath, name))
		es.TargetStatus = status
		es.ResolvedPath = resolved
	case unix.S_IFDIR:
		es.IsDir = true
	case unix.S_IFREG:
		es.IsRegular = true
		if hashRegular {
			sha, err := hashFileAt(int(dir.Fd()), name)
			if err != nil {
				return EntryStat{}, err
			}
			es.ContentSHA = sha
		}
	}
	return es, nil
}

func readlinkAt(dirFd int, name string) (string, error) {
	for size := 256; size <= 65536; size *= 2 {
		buf := make([]byte, size)
		n, err := unix.Readlinkat(dirFd, name, buf)
		if err != nil {
			return "", err
		}
		if n < size {
			return string(buf[:n]), nil
		}
	}
	return "", errors.New("symlink target exceeds 64 KiB")
}

func hashFileAt(dirFd int, name string) (string, error) {
	fd, err := unix.Openat(dirFd, name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func readFileAt(dirFd int, name string, maxBytes int64) ([]byte, os.FileInfo, error) {
	fd, err := unix.Openat(dirFd, name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("%s is not a regular file", name)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, nil, fmt.Errorf("%s exceeds %d bytes", name, maxBytes)
	}
	return data, info, nil
}

// checkSymlinkTarget resolves a symlink safely with loop detection.
// Returns ("ok", resolved), ("missing", ""), ("loop", ""), or ("error", "").
func checkSymlinkTarget(linkPath string) (string, string) {
	// Manual bounded hop resolution detects loops even when mixed with relative segments.
	cur := filepath.Clean(linkPath)
	seen := map[string]bool{cur: true}
	const maxHops = 40
	for hops := 0; hops < maxHops; hops++ {
		info, err := os.Lstat(cur)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ENOTDIR) {
				return "missing", ""
			}
			if errors.Is(err, syscall.ELOOP) {
				return "loop", ""
			}
			return "error", ""
		}
		if info.Mode()&os.ModeSymlink == 0 {
			// Final non-symlink component exists; confirm EvalSymlinks agrees (checks parent loops).
			resolved, err := filepath.EvalSymlinks(cur)
			if err != nil {
				if errors.Is(err, syscall.ELOOP) {
					return "loop", ""
				}
				if errors.Is(err, os.ErrNotExist) {
					return "missing", ""
				}
				return "error", ""
			}
			return "ok", resolved
		}
		target, err := os.Readlink(cur)
		if err != nil {
			return "error", ""
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(cur), target)
		}
		cur = filepath.Clean(target)
		if seen[cur] {
			return "loop", ""
		}
		seen[cur] = true
	}
	return "loop", ""
}

// atomicCreateSymlink installs a brand-new symlink at (parentFd, name) via
// temp sibling + Readlinkat verification + unix.Renameat2(RENAME_NOREPLACE) + fsync.
func atomicCreateSymlink(parent *os.File, name, target, txID string, idx int) (EntryStat, error) {
	tmpName := fmt.Sprintf(".catalog-sync-%s-%d", txID, idx)
	pfd := int(parent.Fd())
	_ = unix.Unlinkat(pfd, tmpName, 0)
	if err := unix.Symlinkat(target, pfd, tmpName); err != nil {
		return EntryStat{}, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = unix.Unlinkat(pfd, tmpName, 0)
		}
	}()
	got, err := readlinkAt(pfd, tmpName)
	if err != nil || got != target {
		return EntryStat{}, fmt.Errorf("temp symlink target verification failed for %s", name)
	}
	var tmpSt unix.Stat_t
	if err := unix.Fstatat(pfd, tmpName, &tmpSt, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return EntryStat{}, err
	}
	if err := unix.Renameat2(pfd, tmpName, pfd, name, unix.RENAME_NOREPLACE); err != nil {
		return EntryStat{}, err
	}
	cleanup = false
	if err := parent.Sync(); err != nil {
		return EntryStat{}, err
	}
	return EntryStat{
		Exists:    true,
		Dev:       tmpSt.Dev,
		Ino:       tmpSt.Ino,
		Mode:      tmpSt.Mode,
		MtimeNsec: tmpSt.Mtim.Nano(),
		IsSymlink: true,
		RawTarget: target,
	}, nil
}

// atomicExchangeSymlink atomically swaps a managed symlink using unix.Renameat2(RENAME_EXCHANGE),
// verifies the displaced inode and raw target match preimage (exchanging back immediately on mismatch),
// and moves the displaced symlink to recoveryDir with RENAME_NOREPLACE. Never unlinks first.
func atomicExchangeSymlink(parent *os.File, name, target string, pre Preimage, recoveryDir *os.File, recName, txID string, idx int) (EntryStat, error) {
	pfd := int(parent.Fd())
	rfd := int(recoveryDir.Fd())

	// Recheck destination identity immediately before exchange.
	var before unix.Stat_t
	if err := unix.Fstatat(pfd, name, &before, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return EntryStat{}, err
	}
	beforeRaw, err := readlinkAt(pfd, name)
	if err != nil {
		return EntryStat{}, err
	}
	if before.Dev != pre.Dev || before.Ino != pre.Ino || beforeRaw != pre.RawTarget {
		return EntryStat{}, fmt.Errorf("destination %s drifted before exchange (ino %d != %d)", name, before.Ino, pre.Ino)
	}

	// Verify same filesystem for recovery move BEFORE exchanging.
	var parentSt, recSt unix.Stat_t
	if err := unix.Fstat(pfd, &parentSt); err != nil {
		return EntryStat{}, err
	}
	if err := unix.Fstat(rfd, &recSt); err != nil {
		return EntryStat{}, err
	}
	if !sameDeviceCheck(parentSt.Dev, recSt.Dev) {
		return EntryStat{}, fmt.Errorf("cross-device recovery refused for %s (%w)", name, syscall.EXDEV)
	}

	tmpName := fmt.Sprintf(".catalog-sync-%s-%d", txID, idx)
	_ = unix.Unlinkat(pfd, tmpName, 0)
	if err := unix.Symlinkat(target, pfd, tmpName); err != nil {
		return EntryStat{}, err
	}
	var newSt unix.Stat_t
	if err := unix.Fstatat(pfd, tmpName, &newSt, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		_ = unix.Unlinkat(pfd, tmpName, 0)
		return EntryStat{}, err
	}

	if err := unix.Renameat2(pfd, tmpName, pfd, name, unix.RENAME_EXCHANGE); err != nil {
		_ = unix.Unlinkat(pfd, tmpName, 0)
		return EntryStat{}, err
	}

	// Verify the displaced entry sitting at tmpName matches our exact preimage!
	var dispSt unix.Stat_t
	dispErr := unix.Fstatat(pfd, tmpName, &dispSt, unix.AT_SYMLINK_NOFOLLOW)
	dispRaw, rawErr := readlinkAt(pfd, tmpName)
	if dispErr != nil || rawErr != nil || dispSt.Dev != pre.Dev || dispSt.Ino != pre.Ino || dispRaw != pre.RawTarget {
		// Exchange back immediately so third-party state is preserved!
		_ = unix.Renameat2(pfd, tmpName, pfd, name, unix.RENAME_EXCHANGE)
		_ = unix.Unlinkat(pfd, tmpName, 0)
		_ = parent.Sync()
		return EntryStat{}, fmt.Errorf("concurrent displacement mismatch at %s; restored and aborted", name)
	}

	// Atomically move displaced entry into recovery area with RENAME_NOREPLACE.
	if err := unix.Renameat2(pfd, tmpName, rfd, recName, unix.RENAME_NOREPLACE); err != nil {
		// Exchange back on recovery move failure!
		_ = unix.Renameat2(pfd, tmpName, pfd, name, unix.RENAME_EXCHANGE)
		_ = unix.Unlinkat(pfd, tmpName, 0)
		_ = parent.Sync()
		return EntryStat{}, fmt.Errorf("move displaced %s to recovery: %w", name, err)
	}
	if err := errors.Join(parent.Sync(), recoveryDir.Sync()); err != nil {
		return EntryStat{}, err
	}
	return EntryStat{
		Exists:    true,
		Dev:       newSt.Dev,
		Ino:       newSt.Ino,
		Mode:      newSt.Mode,
		MtimeNsec: newSt.Mtim.Nano(),
		IsSymlink: true,
		RawTarget: target,
	}, nil
}

// atomicCreateFile writes a new regular file via sibling temp + fsync + RENAME_NOREPLACE + dir fsync.
func atomicCreateFile(parent *os.File, name string, data []byte, perm fs.FileMode, txID string, idx int) (EntryStat, error) {
	pfd := int(parent.Fd())
	tmpName := fmt.Sprintf(".catalog-sync-%s-%d", txID, idx)
	_ = unix.Unlinkat(pfd, tmpName, 0)
	fd, err := unix.Openat(pfd, tmpName, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC, uint32(perm.Perm()))
	if err != nil {
		return EntryStat{}, err
	}
	f := os.NewFile(uintptr(fd), tmpName)
	cleanup := true
	defer func() {
		if cleanup {
			_ = unix.Unlinkat(pfd, tmpName, 0)
		}
	}()
	if err := f.Chmod(perm.Perm()); err != nil {
		f.Close()
		return EntryStat{}, err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return EntryStat{}, err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return EntryStat{}, err
	}
	var st unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &st); err != nil {
		f.Close()
		return EntryStat{}, err
	}
	if err := f.Close(); err != nil {
		return EntryStat{}, err
	}
	if err := unix.Renameat2(pfd, tmpName, pfd, name, unix.RENAME_NOREPLACE); err != nil {
		return EntryStat{}, err
	}
	cleanup = false
	if err := parent.Sync(); err != nil {
		return EntryStat{}, err
	}
	sum := sha256.Sum256(data)
	return EntryStat{
		Exists:     true,
		Dev:        st.Dev,
		Ino:        st.Ino,
		Mode:       st.Mode,
		MtimeNsec:  st.Mtim.Nano(),
		IsRegular:  true,
		ContentSHA: hex.EncodeToString(sum[:]),
	}, nil
}

// atomicExchangeFile atomically replaces a regular file via RENAME_EXCHANGE, verifying the displaced
// inode and content SHA match preimage (exchanging back on mismatch), then moves displaced to recovery.
func atomicExchangeFile(parent *os.File, name string, data []byte, perm fs.FileMode, pre Preimage, recoveryDir *os.File, recName, txID string, idx int) (EntryStat, error) {
	pfd := int(parent.Fd())
	rfd := int(recoveryDir.Fd())

	var before unix.Stat_t
	if err := unix.Fstatat(pfd, name, &before, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return EntryStat{}, err
	}
	beforeSHA, err := hashFileAt(pfd, name)
	if err != nil {
		return EntryStat{}, err
	}
	if before.Dev != pre.Dev || before.Ino != pre.Ino || beforeSHA != pre.ContentSHA {
		return EntryStat{}, fmt.Errorf("file %s drifted before exchange", name)
	}

	var parentSt, recSt unix.Stat_t
	if err := unix.Fstat(pfd, &parentSt); err != nil {
		return EntryStat{}, err
	}
	if err := unix.Fstat(rfd, &recSt); err != nil {
		return EntryStat{}, err
	}
	if !sameDeviceCheck(parentSt.Dev, recSt.Dev) {
		return EntryStat{}, fmt.Errorf("cross-device recovery refused for %s (%w)", name, syscall.EXDEV)
	}

	tmpName := fmt.Sprintf(".catalog-sync-%s-%d", txID, idx)
	_ = unix.Unlinkat(pfd, tmpName, 0)
	fd, err := unix.Openat(pfd, tmpName, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC, uint32(perm.Perm()))
	if err != nil {
		return EntryStat{}, err
	}
	f := os.NewFile(uintptr(fd), tmpName)
	if err := f.Chmod(perm.Perm()); err != nil {
		f.Close()
		_ = unix.Unlinkat(pfd, tmpName, 0)
		return EntryStat{}, err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		_ = unix.Unlinkat(pfd, tmpName, 0)
		return EntryStat{}, err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		_ = unix.Unlinkat(pfd, tmpName, 0)
		return EntryStat{}, err
	}
	var newSt unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &newSt); err != nil {
		f.Close()
		_ = unix.Unlinkat(pfd, tmpName, 0)
		return EntryStat{}, err
	}
	if err := f.Close(); err != nil {
		_ = unix.Unlinkat(pfd, tmpName, 0)
		return EntryStat{}, err
	}

	if err := unix.Renameat2(pfd, tmpName, pfd, name, unix.RENAME_EXCHANGE); err != nil {
		_ = unix.Unlinkat(pfd, tmpName, 0)
		return EntryStat{}, err
	}

	var dispSt unix.Stat_t
	dispErr := unix.Fstatat(pfd, tmpName, &dispSt, unix.AT_SYMLINK_NOFOLLOW)
	dispSHA, shaErr := hashFileAt(pfd, tmpName)
	if dispErr != nil || shaErr != nil || dispSt.Dev != pre.Dev || dispSt.Ino != pre.Ino || dispSHA != pre.ContentSHA {
		_ = unix.Renameat2(pfd, tmpName, pfd, name, unix.RENAME_EXCHANGE)
		_ = unix.Unlinkat(pfd, tmpName, 0)
		_ = parent.Sync()
		return EntryStat{}, fmt.Errorf("concurrent file displacement mismatch at %s; restored and aborted", name)
	}

	if err := unix.Renameat2(pfd, tmpName, rfd, recName, unix.RENAME_NOREPLACE); err != nil {
		_ = unix.Renameat2(pfd, tmpName, pfd, name, unix.RENAME_EXCHANGE)
		_ = unix.Unlinkat(pfd, tmpName, 0)
		_ = parent.Sync()
		return EntryStat{}, fmt.Errorf("move displaced file %s to recovery: %w", name, err)
	}
	if err := errors.Join(parent.Sync(), recoveryDir.Sync()); err != nil {
		return EntryStat{}, err
	}
	sum := sha256.Sum256(data)
	return EntryStat{
		Exists:     true,
		Dev:        newSt.Dev,
		Ino:        newSt.Ino,
		Mode:       newSt.Mode,
		MtimeNsec:  newSt.Mtim.Nano(),
		IsRegular:  true,
		ContentSHA: hex.EncodeToString(sum[:]),
	}, nil
}

// atomicMoveNoReplace moves an entry between same-filesystem directories without overwrite.
func atomicMoveNoReplace(srcDir *os.File, srcName string, dstDir *os.File, dstName string) error {
	var srcSt, dstSt unix.Stat_t
	if err := unix.Fstat(int(srcDir.Fd()), &srcSt); err != nil {
		return err
	}
	if err := unix.Fstat(int(dstDir.Fd()), &dstSt); err != nil {
		return err
	}
	if !sameDeviceCheck(srcSt.Dev, dstSt.Dev) {
		return fmt.Errorf("cross-device move refused for %s (%w)", srcName, syscall.EXDEV)
	}
	if err := unix.Renameat2(int(srcDir.Fd()), srcName, int(dstDir.Fd()), dstName, unix.RENAME_NOREPLACE); err != nil {
		return err
	}
	return errors.Join(srcDir.Sync(), dstDir.Sync())
}
