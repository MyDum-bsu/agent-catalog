package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	"golang.org/x/sys/unix"
)

// Lock the checkout directory rather than creating lock files outside library.
// During publication the old entries become the journal's preimages by exchange.
// A pending journal blocks readers. A later writer can reverse any prefix.
const (
	pending = ".catalog-add"
	marker  = "agent-catalog import v1\n"
)

type operation struct {
	Target string
	Before string
	After  string
}

type journal struct {
	Ops     []operation
	GitHead string
}

type transaction struct {
	*cli
	library *os.Root
	staging *os.Root
	journal
}

func (c *cli) libraryRoot() (*os.Root, error) {
	fd, err := unix.Openat(int(c.dir.Fd()), "library", unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_RDONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	defer unix.Close(fd)
	// OpenRoot follows this process's pinned descriptor, never a user path.
	return os.OpenRoot("/proc/self/fd/" + strconv.Itoa(fd))
}

func (c *cli) checkPending(writer bool) error {
	lib, err := c.libraryRoot()
	if errors.Is(err, fs.ErrNotExist) {
		return errors.New("missing library directory")
	}
	if err != nil {
		return err
	}
	defer lib.Close()
	info, err := lib.Lstat(pending)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !writer || !info.IsDir() || info.Mode().Perm() != 0700 {
		return errors.New("unresolved import in library, refusing to read partial state")
	}
	staging, err := lib.OpenRoot(pending)
	if err != nil {
		return err
	}
	defer staging.Close()
	tx := transaction{cli: c, library: lib, staging: staging}
	dir, err := staging.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	st, err := dir.Stat()
	if err != nil || !os.SameFile(st, info) {
		return errors.New("staging directory changed during open")
	}
	identity, err := schema.ReadAt(dir, "catalog-transaction")
	if err != nil || string(identity.Data) != marker {
		return errors.New("unrecognized staging directory")
	}
	data, err := schema.ReadAt(dir, "journal")
	if errors.Is(err, fs.ErrNotExist) {
		// No publication before journal creation or after its final rename.
		return tx.discard()
	}
	if err != nil {
		return err
	}
	if err := schema.Decode(data.Data, &tx.journal); err != nil {
		return err
	}
	if err := tx.validateJournal(); err != nil {
		return err
	}
	return tx.rollback()
}

func (tx *transaction) validateJournal() error {
	if tx.GitHead != "" && !gitObjectID.MatchString(tx.GitHead) {
		return errors.New("invalid journal base commit")
	}
	if len(tx.Ops) < 1 || len(tx.Ops) > 3 {
		return errors.New("invalid import journal")
	}
	for _, op := range tx.Ops {
		cluster, leaf, hasLeaf := strings.Cut(op.Target, "/")
		if op.Target != "INDEX.md" && (!slices.Contains(schema.Clusters, cluster) || hasLeaf && leaf != "INDEX.md" && !noteSlug.MatchString(leaf)) {
			return errors.New("invalid journal destination")
		}
		if len(op.After) != 64 || op.Before == op.After || (op.Before != "" && len(op.Before) != 64) {
			return errors.New("invalid journal digest")
		}
	}
	return nil
}

func (c *cli) publish(p plan, o addOptions) error {
	lib, err := c.libraryRoot()
	if err != nil {
		return err
	}
	defer lib.Close()
	tx := &transaction{cli: c, library: lib}
	if err := tx.prepare(p, o.noCommit); err != nil {
		return err
	}
	defer tx.staging.Close()
	for i := range tx.Ops {
		if err := tx.move(i, false); err != nil {
			return errors.Join(err, tx.rollback())
		}
	}
	if tx.GitHead != "" {
		msg := fmt.Sprintf("catalog(%s): add %s", o.cluster, o.slug)
		if o.update {
			msg = fmt.Sprintf("catalog(%s): update %s", o.cluster, o.slug)
		}
		if err := tx.commit(msg); err != nil {
			return errors.Join(err, tx.rollback())
		}
		fmt.Fprintln(c.out, "Committed:", msg)
	}
	return tx.finish()
}

func (tx *transaction) prepare(p plan, noCommit bool) (err error) {
	for _, name := range p.paths {
		rel, ok := strings.CutPrefix(name, "library/")
		if !ok {
			return errors.New("destination outside library")
		}
		tx.Ops = append(tx.Ops, operation{rel, digest(tx.tree, name), digest(p.tree, name)})
	}
	if err := tx.validateJournal(); err != nil {
		return err
	}
	if tx.inGit() {
		if err := tx.preflight(noCommit); err != nil {
			return err
		}
	}
	if err := tx.library.Mkdir(pending, 0700); err != nil {
		return err
	}
	// A restrictive umask may have removed owner permissions. Until the
	// directory is open only remove it if empty, never recursively.
	info, err := tx.library.Lstat(pending)
	if err != nil || !info.IsDir() {
		return errors.New("staging directory changed during creation")
	}
	if info.Mode().Perm() != 0700 {
		return errors.Join(errors.New("staging requires owner read, write and search permissions"), tx.library.Remove(pending))
	}
	tx.staging, err = tx.library.OpenRoot(pending)
	if err != nil {
		return errors.Join(err, tx.library.Remove(pending))
	}
	opened, err := tx.staging.Stat(".")
	if err != nil || !os.SameFile(opened, info) {
		tx.staging.Close()
		return errors.New("staging directory changed during open")
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, tx.discard(), tx.staging.Close())
		}
	}()
	if err := tx.write("catalog-transaction", schema.File{Mode: 0600, Data: []byte(marker)}, false); err != nil {
		return err
	}
	for i, name := range p.paths {
		if err := tx.stage(strconv.Itoa(i), name, p.tree); err != nil {
			return err
		}
	}
	data, err := json.Marshal(tx.journal)
	if err != nil {
		return err
	}
	if err := tx.write("journal.tmp", schema.File{Mode: 0600, Data: data}, false); err != nil {
		return err
	}
	if err := tx.staging.Rename("journal.tmp", "journal"); err != nil {
		return err
	}
	return errors.Join(syncDir(tx.staging, "."), syncDir(tx.library, "."))
}

func (tx *transaction) stage(slot, name string, tree schema.Tree) error {
	if tree.Has(name) {
		return tx.write(slot, tree[name], tx.tree.Has(name))
	}
	if err := tx.staging.Mkdir(slot, 0755); err != nil {
		return err
	}
	dirs := []string{slot}
	sub := tree.Sub(name)
	for _, rel := range sub.Names() {
		target := slot + "/" + rel
		if sub[rel].Mode.IsDir() {
			if err := tx.staging.Mkdir(target, 0755); err != nil {
				return err
			}
			dirs = append(dirs, target)
		} else if err := tx.write(target, sub[rel], false); err != nil {
			return err
		}
	}
	for _, dir := range slices.Backward(dirs) {
		if err := syncDir(tx.staging, dir); err != nil {
			return err
		}
	}
	return nil
}

func (tx *transaction) write(name string, file schema.File, preserve bool) error {
	f, err := tx.staging.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, file.Mode.Perm())
	if err != nil {
		return err
	}
	_, err = f.Write(file.Data)
	if err == nil && preserve {
		// Creation honors umask for new files. Replacement notes and
		// indexes retain their existing permissions across the rename.
		err = f.Chmod(file.Mode.Perm())
	}
	return errors.Join(err, f.Sync(), f.Close())
}

func syncDir(root *os.Root, dir string) error {
	f, err := root.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}

func (tx *transaction) destination(op operation) (*os.File, error) {
	return tx.library.OpenFile(path.Dir(op.Target), os.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW, 0)
}

func (tx *transaction) verifyInstalled() error {
	stage, err := tx.staging.Open(".")
	if err != nil {
		return err
	}
	defer stage.Close()
	for i, op := range tx.Ops {
		parent, err := tx.destination(op)
		if err != nil {
			return err
		}
		got, err := digestAt(parent, path.Base(op.Target))
		parent.Close()
		if err != nil || got != op.After {
			return fmt.Errorf("installed entry changed: %s", op.Target)
		}
		saved, err := digestAt(stage, strconv.Itoa(i))
		if err != nil || saved != op.Before {
			return fmt.Errorf("displaced entry changed: %s", op.Target)
		}
	}
	return nil
}

// The side holding After identifies each completed rename, including when
// the process stopped between the syscall and the next directory sync.
func (tx *transaction) move(i int, undo bool) error {
	op := tx.Ops[i]
	slot := strconv.Itoa(i)
	parent, err := tx.destination(op)
	if err != nil {
		return err
	}
	defer parent.Close()
	stage, err := tx.staging.Open(".")
	if err != nil {
		return err
	}
	defer stage.Close()
	target := path.Base(op.Target)
	dst, err := digestAt(parent, target)
	if err != nil {
		return err
	}
	src, err := digestAt(stage, slot)
	if err != nil {
		return err
	}
	// Never roll back a destination we have not replaced, even if it
	// changed independently since the preflight.
	if undo && src == op.After {
		return nil
	}
	if undo {
		stage, parent, slot, target, src, dst = parent, stage, target, slot, dst, src
	}
	if src != op.After || dst != op.Before {
		return fmt.Errorf("import conflict at %s, preserving both copies", op.Target)
	}
	flags := uint(unix.RENAME_EXCHANGE)
	if op.Before == "" {
		flags = unix.RENAME_NOREPLACE
	}
	if err := unix.Renameat2(int(stage.Fd()), slot, int(parent.Fd()), target, flags); err != nil {
		return err
	}
	// An editor outside the catalog lock may have changed the destination
	// after our check. Never discard an unrecognized displaced file.
	if flags == unix.RENAME_EXCHANGE {
		if saved, err := digestAt(stage, slot); err != nil || saved != op.Before {
			return fmt.Errorf("exchange conflict at %s, preserving both copies", op.Target)
		}
	}
	// During undo the destination is the private slot, including for
	// RENAME_NOREPLACE. It must still hold our version before disposal.
	if moved, err := digestAt(parent, target); err != nil || moved != op.After {
		return fmt.Errorf("move conflict at %s, preserving both copies", op.Target)
	}
	return errors.Join(parent.Sync(), stage.Sync())
}

func digestAt(parent *os.File, name string) (string, error) {
	var stat unix.Stat_t
	err := unix.Fstatat(int(parent.Fd()), name, &stat, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if stat.Mode&unix.S_IFMT == unix.S_IFDIR {
		fd, err := unix.Openat(int(parent.Fd()), name, unix.O_DIRECTORY|unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		if err != nil {
			return "", err
		}
		dir := os.NewFile(uintptr(fd), name)
		defer dir.Close()
		tree, err := schema.Subtree(dir)
		if err != nil {
			return "", err
		}
		return tree.Digest(), nil
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFREG {
		return "", errors.New("unsafe import destination")
	}
	file, err := schema.ReadAt(parent, name)
	if err != nil {
		return "", err
	}
	return digest(schema.Tree{name: file}, name), nil
}

func (tx *transaction) rollback() error {
	if tx.GitHead != "" {
		head := tx.head()
		if head == "" {
			return errors.New("missing HEAD during recovery")
		}
		if head != tx.GitHead {
			// An unrelated commit leaves the import paths at their original
			// versions. Restore just our paths in that case. A completed
			// import may instead have advanced HEAD just before a crash.
			if _, err := tx.gitPaths("diff", "--quiet", "--no-renames", tx.GitHead, head); err != nil {
				dirty, err := tx.gitPaths("status", "--porcelain", "--untracked-files=all", "--ignored")
				if err != nil || dirty != "" {
					return errors.New("HEAD changed during import")
				}
				return tx.finish()
			}
		}
		// Only unstage a complete import we can still recognize. Another
		// writer may have staged their own work after an interruption.
		if _, err := tx.gitPaths("diff", "--cached", "--quiet"); err != nil {
			if _, err := tx.gitPaths("diff", "--quiet"); err != nil || tx.verifyInstalled() != nil {
				return errors.New("staging changed during import")
			}
			if _, err := tx.gitPaths("reset", "-q"); err != nil {
				return err
			}
		}
	}
	for i := range slices.Backward(tx.Ops) {
		if err := tx.move(i, true); err != nil {
			return err
		}
	}
	return tx.finishRollback()
}

func (tx *transaction) finishRollback() error {
	// An open file descriptor can outlive the reverse rename. Recheck
	// every discarded slot after the entire rollback, before retiring it.
	stage, err := tx.staging.Open(".")
	if err != nil {
		return err
	}
	defer stage.Close()
	for i, op := range tx.Ops {
		if saved, err := digestAt(stage, strconv.Itoa(i)); err != nil || saved != op.After {
			return fmt.Errorf("rollback conflict at %s, preserving both copies", op.Target)
		}
	}
	return tx.retireJournal()
}

func (tx *transaction) finish() error {
	if err := tx.verifyInstalled(); err != nil {
		return err
	}
	return tx.retireJournal()
}

func (tx *transaction) retireJournal() error {
	if err := tx.staging.Rename("journal", "finished"); err != nil {
		return err
	}
	if err := syncDir(tx.staging, "."); err != nil {
		return err
	}
	return tx.discard()
}

func (tx *transaction) discard() error {
	st, err := tx.staging.Stat(".")
	if err != nil {
		return err
	}
	current, err := tx.library.Lstat(pending)
	if err != nil || !os.SameFile(st, current) {
		return errors.New("staging directory changed during import")
	}
	if err := tx.library.RemoveAll(pending); err != nil {
		return err
	}
	return syncDir(tx.library, ".")
}
