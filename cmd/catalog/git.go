package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

func gitCommand(root string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	// A calling Git hook may have exported paths into another worktree.
	for _, v := range os.Environ() {
		key, _, _ := strings.Cut(v, "=")
		switch key {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_CONFIG",
			"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_OPTIONAL_LOCKS":
			continue
		}
		cmd.Env = append(cmd.Env, v)
	}
	cmd.Env = append(cmd.Env, "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0")
	return cmd
}

func (c *cli) git(args ...string) (string, error) {
	out, err := gitCommand(c.root, args...).Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (c *cli) inGit() bool {
	_, err := os.Lstat(filepath.Join(c.root, ".git"))
	return !errors.Is(err, os.ErrNotExist)
}

func (c *cli) status() int {
	fmt.Fprintln(c.out, "Catalog root :", c.root)
	if c.inGit() {
		head, _ := c.git("log", "-n", "1", "--oneline")
		upstream, err := c.git("rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
		if err != nil {
			upstream = "(none)"
		}
		changes, err := c.git("status", "--porcelain")
		if err != nil {
			return c.fail(unavailable, err)
		}
		state := "clean"
		if changes != "" {
			state = "DIRTY"
		}
		fmt.Fprintln(c.out, "Git HEAD     :", head)
		fmt.Fprintln(c.out, "Git upstream :", upstream)
		fmt.Fprintln(c.out, "Working tree :", state)
	}
	rc := c.lint(checkoutOptions(c.tree))
	home, err := os.UserHomeDir()
	if err != nil {
		return c.fail(unavailable, err)
	}
	target := filepath.Join(home, ".agents", "skills")
	fmt.Fprintln(c.out, "[STATUS] Target:", target)
	for _, name := range c.tree.Names() {
		if filepath.Dir(name) != "active" || !c.tree[name].Mode.IsDir() {
			continue
		}
		id := filepath.Base(name)
		link := filepath.Join(target, id)
		state := "CREATE"
		if st, err := os.Lstat(link); err == nil {
			switch {
			case st.Mode()&os.ModeSymlink == 0:
				state = "CONFLICT"
				rc = conflict
			default:
				to, err := filepath.EvalSymlinks(link)
				if err == nil && to == filepath.Join(c.root, name) {
					state = "OK"
				} else {
					state = "RELINK"
				}
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return c.fail(unavailable, err)
		}
		fmt.Fprintf(c.out, "  %-24s -> %s\n", id, state)
	}
	// Like v1 sync --status, report only stale links into this checkout.
	entries, err := os.ReadDir(target)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return c.fail(unavailable, err)
	}
	for _, e := range entries {
		if e.Type()&os.ModeSymlink == 0 || c.tree["active/"+e.Name()].Mode.IsDir() {
			continue
		}
		link := filepath.Join(target, e.Name())
		dest, err := os.Readlink(link)
		if err != nil {
			continue
		}
		if !filepath.IsAbs(dest) {
			dest = filepath.Join(target, dest)
		}
		if strings.HasPrefix(filepath.Clean(dest), filepath.Join(c.root, "active")+"/") {
			if _, err := os.Stat(link); errors.Is(err, os.ErrNotExist) {
				fmt.Fprintf(c.out, "  %-24s -> PRUNE (stale)\n", e.Name())
			}
		}
	}
	return rc
}

var gitObjectID = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

func (tx *transaction) head() string {
	head, err := tx.git("rev-parse", "--verify", "HEAD^{commit}")
	if err != nil || !gitObjectID.MatchString(head) {
		return ""
	}
	return head
}

func (tx *transaction) gitPaths(args ...string) (string, error) {
	args = append(args, "--")
	for _, op := range tx.Ops {
		args = append(args, "library/"+op.Target)
	}
	return tx.git(args...)
}

func (tx *transaction) preflight(noCommit bool) error {
	if prefix, err := tx.git("rev-parse", "--show-prefix"); err != nil || prefix != "" {
		return errors.New("catalog must be the Git worktree root")
	}
	if _, err := tx.git("diff", "--cached", "--quiet"); err != nil {
		return errors.New("refusing to import with staged changes")
	}
	dirty, err := tx.gitPaths("status", "--porcelain", "--untracked-files=all", "--ignored")
	if err != nil {
		return err
	}
	if dirty != "" {
		return errors.New("refusing to replace uncommitted work")
	}
	if !noCommit {
		tx.GitHead = tx.head()
		if tx.GitHead == "" {
			return errors.New("cannot identify the base commit")
		}
	}
	return nil
}

func (tx *transaction) commit(msg string) error {
	if tx.GitHead != tx.head() {
		return errors.New("HEAD changed during import")
	}
	if err := tx.verifyInstalled(); err != nil {
		return err
	}
	// Git normally skips ignored descendants of a directory. A successful
	// commit would then ship a broken index or a different vendor digest.
	ignored, err := tx.gitPaths("ls-files", "--others", "--ignored", "--exclude-standard", "-z")
	if err != nil {
		return err
	}
	if ignored != "" {
		return errors.New("Git would omit an imported file")
	}
	if _, err := tx.gitPaths("add", "--all"); err != nil {
		return err
	}
	// Freeze the index once. Only import paths may differ from the
	// original HEAD, even if someone staged another file after preflight.
	oid, err := tx.git("write-tree")
	if err != nil {
		return err
	}
	if err := tx.checkStaged(oid); err != nil {
		return err
	}
	return tx.commitSnapshot(oid, msg)
}

// Prepare an ordinary Git commit (including hooks) using a detached HEAD
// and private index in the journal. This pins both the parent and the tree.
// Only update-ref below can advance the checkout's real branch.
func (tx *transaction) commitSnapshot(oid, msg string) error {
	common, err := tx.git("rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return err
	}
	if err := tx.write("HEAD", schema.File{Mode: 0600, Data: []byte(tx.GitHead + "\n")}, false); err != nil {
		return err
	}
	dir, err := tx.staging.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	run := func(args ...string) error {
		cmd := gitCommand(tx.root, args...)
		cmd.ExtraFiles = []*os.File{dir}
		cmd.Env = append(cmd.Env, "GIT_DIR=/proc/self/fd/3", "GIT_COMMON_DIR="+common, "GIT_WORK_TREE="+tx.root)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("git %s: %w", args[0], err)
		}
		return nil
	}
	if err := run("read-tree", oid); err != nil {
		return err
	}
	if err := run("commit", "-m", msg); err != nil {
		return err
	}
	ref, err := schema.ReadAt(dir, "HEAD")
	if err != nil {
		return err
	}
	return tx.publishCommit(strings.TrimSpace(string(ref.Data)), oid, msg)
}

func (tx *transaction) publishCommit(commit, oid, msg string) error {
	if !gitObjectID.MatchString(commit) {
		return errors.New("invalid detached commit")
	}
	// A hook may have edited the private index. Never publish a different
	// tree, or attach the old snapshot to a newer parent.
	meta, err := tx.git("log", "-1", "--format=%T %P", commit, "--")
	if err != nil || meta != oid+" "+tx.GitHead {
		return errors.New("commit does not match the validated tree and parent")
	}
	if _, err := tx.git("update-ref", "-m", "commit: "+msg, "HEAD", commit, tx.GitHead); err != nil {
		return fmt.Errorf("cannot publish against the original HEAD: %w", err)
	}
	return nil
}

// Lint the exact staged blobs too. A working copy can contain untracked
// link targets, dirty manifests or files transformed by Git clean filters.
func (tx *transaction) checkStaged(oid string) error {
	args := []string{"diff", "--quiet", "--no-renames", tx.GitHead, oid, "--", "."}
	for _, op := range tx.Ops {
		args = append(args, ":(exclude,literal)library/"+op.Target)
	}
	if _, err := tx.git(args...); err != nil {
		return errors.New("unrelated staging changed during import")
	}
	tree, err := tx.stagedTree(oid)
	if err != nil {
		return err
	}
	for _, op := range tx.Ops {
		if digest(tree, "library/"+op.Target) != op.After {
			return fmt.Errorf("Git changed the contents of %s", op.Target)
		}
	}
	if err := validateImport(tree); err != nil {
		return fmt.Errorf("staged catalog: %w", err)
	}
	return tx.verifyInstalled()
}

// Read the frozen tree in one batch, without checking out a worktree or
// executing code from the repository. NUL delimiters preserve path names.
func (tx *transaction) stagedTree(oid string) (schema.Tree, error) {
	listing, err := tx.git("ls-tree", "-rz", oid)
	if err != nil {
		return nil, err
	}
	type entry struct {
		name, oid string
		mode      os.FileMode
	}
	var entries []entry
	var input strings.Builder
	for row := range strings.SplitSeq(strings.TrimSuffix(listing, "\x00"), "\x00") {
		meta, name, _ := strings.Cut(row, "\t")
		parts := strings.Fields(meta)
		if !schema.ValidPath(name) || len(parts) != 3 || parts[1] != "blob" {
			return nil, errors.New("invalid path or object in Git tree")
		}
		var mode os.FileMode
		switch parts[0] {
		case "100644":
			mode = 0644
		case "100755":
			mode = 0755
		default:
			return nil, errors.New("unsupported Git file mode")
		}
		entries = append(entries, entry{name, parts[2], mode})
		fmt.Fprintln(&input, parts[2])
	}
	cmd := gitCommand(tx.root, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(input.String())
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("read staged Git objects: %w", err)
	}
	t := make(schema.Tree)
	for _, e := range entries {
		header, rest, _ := bytes.Cut(data, []byte{'\n'})
		size, ok := strings.CutPrefix(string(header), e.oid+" blob ")
		n, err := strconv.Atoi(size)
		if !ok || err != nil || n < 0 || n >= len(rest) || rest[n] != '\n' {
			return nil, errors.New("invalid staged Git object")
		}
		t[e.name] = schema.File{Mode: e.mode, Data: rest[:n:n]}
		for dir := path.Dir(e.name); dir != "."; dir = path.Dir(dir) {
			t[dir] = schema.File{Mode: os.ModeDir}
		}
		data = rest[n+1:]
	}
	return t, nil
}
