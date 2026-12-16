// Command catalog reads a local agent-catalog checkout. Only add mutates it.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/MyDum-bsu/agent-catalog/internal/index"
	"github.com/MyDum-bsu/agent-catalog/internal/lint"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	"golang.org/x/sys/unix"
)

const (
	usageError  = 2
	notFound    = 3
	unavailable = 4
	integrity   = 5
	conflict    = 6
)

const usage = `Usage: catalog COMMAND [--root DIR] [options]
  search QUERY [--cluster NAME] [--limit N] [--json]
  show ID [--resource NAME | --path]
  list [CLUSTER]
  path
  status
  lint [--allow-legacy-v1 | --allow-legacy-library-v1]
  eval --suite FILE [--json]
  add --cluster NAME --slug ID --summary TEXT (--dir DIR | --file PATH | --stdin)
  prepare ID [--profile ROLE] [--source-dir DIR] [--cache-dir DIR] [--json]
  run ID OPERATION [--profile ROLE] [--json] -- [ARGS...]
  sync [--plan | --apply | --verify | --rollback TX_ID | --auto-update] [--profile ROLE] [--json]
  release promote --binary PATH --key-file PATH --descriptor PATH [--json]
  doctor [--profile ROLE] [--json]
Use catalog COMMAND --help for options.`

type cli struct {
	in          io.Reader
	out, errOut io.Writer
	root        string
	dir         *os.File
	tree        schema.Tree
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func (c *cli) fail(code int, err any) int {
	fmt.Fprintln(c.errOut, "catalog:", err)
	return code
}

func run(args []string, in io.Reader, out, errOut io.Writer) int {
	c := &cli{in: in, out: out, errOut: errOut}
	global := flag.NewFlagSet("catalog", flag.ContinueOnError)
	global.SetOutput(errOut)
	global.Usage = func() { fmt.Fprintln(errOut, usage) }
	global.StringVar(&c.root, "root", os.Getenv("CATALOG_ROOT"), "catalog root")
	if err := global.Parse(args); err != nil {
		return flagExit(err)
	}
	if global.NArg() == 0 {
		global.Usage()
		return usageError
	}
	cmd := global.Arg(0)
	if cmd == "release" {
		return c.releaseCmd(global.Args()[1:])
	}
	fs := flag.NewFlagSet("catalog "+cmd, flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.StringVar(&c.root, "root", c.root, "catalog root")
	action := c.command(cmd, fs)
	if action.execute == nil {
		return c.fail(usageError, "unknown command "+cmd)
	}
	if err := parseFlags(fs, global.Args()[1:]); err != nil {
		return flagExit(err)
	}
	if fs.NArg() < action.min || (action.max >= 0 && fs.NArg() > action.max) {
		return c.fail(usageError, "unexpected number of arguments for "+cmd)
	}
	if action.validate != nil {
		if err := action.validate(); err != nil {
			return c.fail(usageError, err)
		}
	}
	if action.noCatalogRoot {
		return action.execute()
	}
	return c.execute(cmd, action)
}

func (c *cli) execute(cmd string, action command) int {
	var err error
	c.root, err = catalogRoot(c.root)
	if err != nil {
		return c.fail(unavailable, err)
	}
	c.dir, err = schema.OpenDir(c.root)
	if err != nil {
		return c.fail(integrity, err)
	}
	defer c.dir.Close()
	if cmd == "path" {
		return action.execute()
	}
	lock := unix.LOCK_SH
	if cmd == "add" {
		lock = unix.LOCK_EX
	}
	if err := unix.Flock(int(c.dir.Fd()), lock|unix.LOCK_NB); err != nil {
		return c.fail(conflict, "catalog is busy")
	}
	if err := c.checkPending(cmd == "add"); err != nil {
		return c.fail(conflict, err)
	}
	c.tree, err = schema.Snapshot(c.dir)
	if err != nil {
		return c.fail(integrity, err)
	}
	return action.execute()
}

func flagExit(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	return usageError
}

// The v1 command line accepts flags both before and after the positional argument.
func parseFlags(fs *flag.FlagSet, args []string) error {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			pos = append(pos, arg)
			continue
		}
		flags = append(flags, arg)
		name, _, assigned := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if f := fs.Lookup(name); f != nil && !assigned {
			if _, ok := f.Value.(interface{ IsBoolFlag() bool }); !ok {
				if i+1 == len(args) {
					return fs.Parse(flags)
				}
				i++
				flags = append(flags, args[i])
			}
		}
	}
	return fs.Parse(append(append(flags, "--"), pos...))
}

type command struct {
	min, max      int
	noCatalogRoot bool
	validate      func() error
	execute       func() int
}

func (c *cli) command(cmd string, fs *flag.FlagSet) command {
	switch cmd {
	case "search":
		limit := fs.Int("limit", index.DefaultLimit, "maximum number of results (1–20)")
		cluster := fs.String("cluster", "", "restrict results to one cluster")
		asJSON := fs.Bool("json", false, "print a JSON result envelope")
		return command{min: 1, max: 1, execute: func() int { return c.search(fs.Arg(0), *cluster, *limit, *asJSON) }}
	case "show":
		resource := fs.String("resource", "", "read a text resource listed in the package index")
		asPath := fs.Bool("path", false, "print only the absolute entry path")
		return command{min: 1, max: 1, execute: func() int { return c.show(fs.Arg(0), *resource, *asPath) }}
	case "list":
		return command{max: 1, execute: func() int { return c.list(fs.Arg(0)) }}
	case "status":
		return command{execute: c.status}
	case "path":
		return command{execute: func() int { fmt.Fprintln(c.out, c.root); return 0 }}
	case "lint":
		var opts lint.Options
		fs.BoolVar(&opts.AllowLegacyV1, "allow-legacy-v1", false, "permit missing pre-migration manifests and the old active layout")
		fs.BoolVar(&opts.AllowLegacyLibraryV1, "allow-legacy-library-v1", false, "permit missing library skill manifests only")
		return command{execute: func() int {
			if opts.AllowLegacyV1 && opts.AllowLegacyLibraryV1 {
				return c.fail(usageError, "choose one migration mode")
			}
			return c.lint(opts)
		}}
	case "eval":
		suite := fs.String("suite", "", "routing suite JSON with query and expect, top_k, exclude or expect_empty")
		asJSON := fs.Bool("json", false, "print JSON results")
		return command{execute: func() int { return c.evaluate(*suite, *asJSON) }}
	case "add":
		var opts addOptions
		opts.flags(fs)
		return command{validate: func() error { return opts.validate() }, execute: func() int { return c.add(opts) }}
	case "prepare":
		var opts prepareFlags
		fs.StringVar(&opts.profile, "profile", "", "local host profile in hosts.json")
		fs.StringVar(&opts.hosts, "hosts", "", "path to hosts.json")
		fs.StringVar(&opts.sourceDir, "source-dir", "", "staged offline external source directory")
		fs.StringVar(&opts.cacheDir, "cache-dir", "", "offline package cache or wheel directory")
		fs.IntVar(&opts.timeout, "timeout", 120, "preparation timeout in seconds")
		fs.BoolVar(&opts.asJSON, "json", false, "print JSON output")
		return command{min: 1, max: 1, execute: func() int { return c.prepareCmd(fs.Arg(0), opts) }}
	case "run":
		var opts runFlags
		fs.StringVar(&opts.profile, "profile", "", "local host profile in hosts.json")
		fs.StringVar(&opts.hosts, "hosts", "", "path to hosts.json")
		fs.IntVar(&opts.timeout, "timeout", 0, "execution timeout in seconds")
		fs.BoolVar(&opts.asJSON, "json", false, "print JSON output")
		return command{min: 2, max: -1, execute: func() int { return c.runCmd(fs.Arg(0), fs.Arg(1), fs.Args()[2:], opts) }}
	case "sync":
		var opts syncFlags
		opts.bind(fs)
		return command{noCatalogRoot: true, validate: func() error { return opts.validate() }, execute: func() int { return c.syncCmd(opts) }}
	case "doctor":
		var opts doctorFlags
		fs.StringVar(&opts.profile, "profile", "", "local host profile in hosts.json")
		fs.StringVar(&opts.hosts, "hosts", "", "path to hosts.json")
		fs.BoolVar(&opts.allowLegacyV1, "allow-legacy-v1", false, "permit legacy v1 layout")
		fs.BoolVar(&opts.allowLegacyLibraryV1, "allow-legacy-library-v1", false, "permit legacy library layout")
		fs.BoolVar(&opts.asJSON, "json", false, "print JSON output")
		return command{noCatalogRoot: true, execute: func() int { return c.doctorCmd(opts) }}
	}
	return command{}
}

func catalogRoot(root string) (string, error) {
	if root != "" {
		return filepath.Abs(root)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	exe, _ := os.Executable()
	// Prefer a checkout containing the installed binary. A fixture inside
	// a checkout must not silently redirect commands (especially add).
	for _, start := range []string{filepath.Dir(exe), cwd} {
		var nearest string
		for p := start; filepath.IsAbs(p) && p != filepath.Dir(p); p = filepath.Dir(p) {
			if _, err := os.Lstat(filepath.Join(p, "library", "INDEX.md")); err == nil {
				if nearest == "" {
					nearest = p
				}
				if _, err := os.Lstat(filepath.Join(p, ".git")); err == nil {
					return p, nil
				}
			}
		}
		if nearest != "" {
			return nearest, nil
		}
	}
	return "", errors.New("no catalog found, use --root DIR or CATALOG_ROOT")
}
