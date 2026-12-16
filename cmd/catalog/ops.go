package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MyDum-bsu/agent-catalog/internal/doctor"
	"github.com/MyDum-bsu/agent-catalog/internal/index"
	"github.com/MyDum-bsu/agent-catalog/internal/lint"
	"github.com/MyDum-bsu/agent-catalog/internal/runtime"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	catsync "github.com/MyDum-bsu/agent-catalog/internal/sync"
)

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func exitCodeFor(err error) int {
	switch runtime.KindOf(err) {
	case runtime.ErrUsage:
		return usageError
	case runtime.ErrNotFound:
		return notFound
	case runtime.ErrWrongHost, runtime.ErrNeedsPrepare, runtime.ErrNeedsBinding,
		runtime.ErrInstructionsOnly, runtime.ErrUnavailable:
		return unavailable
	case runtime.ErrIntegrity, runtime.ErrPolicy:
		return integrity
	case runtime.ErrConflict:
		return conflict
	default:
		return unavailable
	}
}

type prepareFlags struct {
	profile   string
	hosts     string
	sourceDir string
	cacheDir  string
	timeout   int
	asJSON    bool
}

func (c *cli) prepareCmd(id string, o prepareFlags) int {
	records, err := lint.Read(c.tree)
	if err != nil {
		return c.fail(integrity, err)
	}
	rec, err := lookup(records, id)
	if err != nil {
		return c.fail(notFound, err)
	}
	res, err := runtime.Prepare(rec, runtime.PrepareOptions{
		CatalogRoot: c.root,
		Profile:     o.profile,
		HostsPath:   o.hosts,
		SourceDir:   o.sourceDir,
		CacheDir:    o.cacheDir,
		Timeout:     time.Duration(o.timeout) * time.Second,
	})
	if err != nil {
		return c.fail(exitCodeFor(err), err)
	}
	if o.asJSON {
		return c.json(res)
	}
	fmt.Fprintf(c.out, "prepare %s: %s\n", res.ID, res.Status)
	if res.Readiness != nil && res.Readiness.EnvDir != "" {
		fmt.Fprintf(c.out, "  env: %s\n", res.Readiness.EnvDir)
	}
	return 0
}

type runFlags struct {
	profile string
	hosts   string
	timeout int
	asJSON  bool
}

func (c *cli) runCmd(id, op string, opArgs []string, o runFlags) int {
	records, err := lint.Read(c.tree)
	if err != nil {
		return c.fail(integrity, err)
	}
	rec, err := lookup(records, id)
	if err != nil {
		return c.fail(notFound, err)
	}
	rev, err := index.Revision(records)
	if err != nil {
		return c.fail(integrity, err)
	}
	res, err := runtime.Run(rec, runtime.RunOptions{
		CatalogRoot:     c.root,
		CatalogRevision: rev,
		Profile:         o.profile,
		HostsPath:       o.hosts,
		Operation:       op,
		Args:            opArgs,
		Timeout:         time.Duration(o.timeout) * time.Second,
	})
	if err != nil {
		return c.fail(exitCodeFor(err), err)
	}
	if o.asJSON {
		if code := c.json(res); code != 0 {
			return code
		}
		return res.ExitCode
	}
	if res.Stdout != "" {
		fmt.Fprint(c.out, res.Stdout)
	}
	if res.Stderr != "" {
		fmt.Fprint(c.errOut, res.Stderr)
	}
	return res.ExitCode
}

type syncFlags struct {
	plan                 bool
	apply                bool
	verify               bool
	rollback             string
	autoUpdate           bool
	profile              string
	hosts                string
	offline              bool
	planID               string
	approveQuarantine    string
	quarantineBatch      string
	adopt                stringList
	releaseDir           string
	cliBin               string
	allowLegacyV1        bool
	allowLegacyLibraryV1 bool
	asJSON               bool
}

func (o *syncFlags) bind(fs *flag.FlagSet) {
	fs.BoolVar(&o.plan, "plan", false, "compute a read-only sync plan (default)")
	fs.BoolVar(&o.apply, "apply", false, "apply a verified sync plan atomically")
	fs.BoolVar(&o.verify, "verify", false, "verify installed links, rules, CLI, and ledger")
	fs.StringVar(&o.rollback, "rollback", "", "transaction ID to roll back")
	fs.BoolVar(&o.autoUpdate, "auto-update", false, "verify signed release descriptor and apply if 0 conflicts and 0 quarantines")
	fs.StringVar(&o.profile, "profile", "", "local host profile in hosts.json (hub, worker, laptop)")
	fs.StringVar(&o.hosts, "hosts", "", "path to hosts.json (default XDG config)")
	fs.BoolVar(&o.offline, "offline", false, "enforce offline operation")
	fs.StringVar(&o.planID, "plan-id", "", "expected plan digest for --apply")
	fs.StringVar(&o.approveQuarantine, "approve-quarantine", "", "owner approval digest matching --plan-id for quarantine ops")
	fs.StringVar(&o.quarantineBatch, "quarantine-batch", "", "reviewed legacy quarantine batch (batch-a, batch-b, all)")
	fs.Var(&o.adopt, "adopt", "explicitly reviewed legacy raw symlink target eligible for ADOPT (repeatable)")
	fs.StringVar(&o.releaseDir, "release-dir", "", "override pinned release directory")
	fs.StringVar(&o.cliBin, "cli-bin", "", "override verified release CLI binary path")
	fs.BoolVar(&o.allowLegacyV1, "allow-legacy-v1", false, "permit legacy v1 catalog layout during migration")
	fs.BoolVar(&o.allowLegacyLibraryV1, "allow-legacy-library-v1", false, "permit legacy library skills during migration")
	fs.BoolVar(&o.asJSON, "json", false, "print JSON output")
}

func (o syncFlags) validate() error {
	if o.allowLegacyV1 && o.allowLegacyLibraryV1 {
		return errors.New("choose at most one legacy migration flag")
	}
	modes := 0
	for _, set := range []bool{o.plan, o.apply, o.verify, o.rollback != "", o.autoUpdate} {
		if set {
			modes++
		}
	}
	if modes > 1 {
		return errors.New("choose at most one of --plan, --apply, --verify, --rollback, or --auto-update")
	}
	return nil
}

func (c *cli) syncCmd(o syncFlags) int {
	lintOpts := lint.Options{
		AllowLegacyV1:        o.allowLegacyV1,
		AllowLegacyLibraryV1: o.allowLegacyLibraryV1,
	}
	releaseDir := o.releaseDir
	if releaseDir == "" && c.root != "" {
		if abs, err := filepath.Abs(c.root); err == nil {
			releaseDir = abs
		}
	}

	switch {
	case o.rollback != "":
		res, err := catsync.Rollback(catsync.RollbackOptions{
			TxID:      o.rollback,
			Profile:   o.profile,
			HostsPath: o.hosts,
		})
		if err != nil {
			return c.fail(exitCodeFor(err), err)
		}
		if o.asJSON {
			return c.json(res)
		}
		fmt.Fprintf(c.out, "rollback %s: %s (%d ops restored, desired=%s)\n", res.TxID, res.Status, res.RestoredOps, res.DesiredRevision)
		return 0

	case o.verify:
		res, err := catsync.Verify(catsync.VerifyOptions{
			Profile:    o.profile,
			HostsPath:  o.hosts,
			ReleaseDir: releaseDir,
			CLIBinPath: o.cliBin,
		})
		if err != nil {
			return c.fail(exitCodeFor(err), err)
		}
		if o.asJSON {
			if code := c.json(res); code != 0 {
				return code
			}
		} else {
			if res.OK {
				fmt.Fprintf(c.out, "sync verify (%s): OK (installed=%s)\n", res.Profile, res.InstalledRevision)
			} else {
				fmt.Fprintf(c.out, "sync verify (%s): FAILED (%d issues)\n", res.Profile, len(res.Issues))
				for _, issue := range res.Issues {
					fmt.Fprintln(c.errOut, "  ISSUE:", issue)
				}
			}
		}
		if !res.OK {
			return conflict
		}
		return 0

	case o.autoUpdate:
		res, err := catsync.AutoUpdate(catsync.AutoUpdateOptions{
			Profile:     o.profile,
			HostsPath:   o.hosts,
			CLIBinPath:  o.cliBin,
			LintOptions: lintOpts,
		})
		if err != nil {
			return c.fail(exitCodeFor(err), err)
		}
		if o.asJSON {
			return c.json(res)
		}
		fmt.Fprintf(c.out, "auto-update: %s (seq=%d installed=%s desired=%s)\n", res.Status, res.ReleaseSeq, res.InstalledRevision, res.DesiredRevision)
		return 0

	case o.apply:
		res, err := catsync.Apply(catsync.ApplyOptions{
			PlanOptions: catsync.PlanOptions{
				Profile:         o.profile,
				HostsPath:       o.hosts,
				ReleaseDir:      releaseDir,
				CLIBinPath:      o.cliBin,
				QuarantineBatch: o.quarantineBatch,
				AdoptTargets:    o.adopt,
				Offline:         o.offline,
				LintOptions:     lintOpts,
			},
			PlanID:            o.planID,
			ApproveQuarantine: o.approveQuarantine,
			ClearRollbackPin:  true,
		})
		if err != nil {
			return c.fail(exitCodeFor(err), err)
		}
		if o.asJSON {
			return c.json(res)
		}
		fmt.Fprintf(c.out, "sync apply (%s): %s tx=%s mutations=%d quarantines=%d\n", res.Profile, res.Status, res.TxID, res.Mutations, res.Quarantines)
		return 0

	default: // --plan (read-only default)
		p, err := catsync.BuildPlan(catsync.PlanOptions{
			Profile:         o.profile,
			HostsPath:       o.hosts,
			ReleaseDir:      releaseDir,
			CLIBinPath:      o.cliBin,
			QuarantineBatch: o.quarantineBatch,
			AdoptTargets:    o.adopt,
			Offline:         true,
			LintOptions:     lintOpts,
		})
		if err != nil {
			return c.fail(exitCodeFor(err), err)
		}
		if o.asJSON {
			if code := c.json(p); code != 0 {
				return code
			}
		} else {
			fmt.Fprintf(c.out, "Plan ID: %s\nProfile: %s (%s)\nRelease: %s\nMutations: %d, Quarantines: %d, Conflicts: %d, Keep: %d\n",
				p.PlanID, p.Profile, p.Role, p.ReleaseCommit, p.MutationCount, p.QuarantineCount, p.ConflictCount, p.KeepCount)
			for _, op := range p.Operations {
				fmt.Fprintf(c.out, "  %-10s %-10s %s (%s)\n", op.Action, op.Kind, op.Destination, op.Reason)
			}
		}
		if p.ConflictCount > 0 {
			return conflict
		}
		return 0
	}
}

type releasePromoteFlags struct {
	binary               string
	keyFile              string
	pubkeyFile           string
	descriptor           string
	stageDir             string
	commit               string
	tree                 string
	releaseSeq           uint64
	allowLegacyV1        bool
	allowLegacyLibraryV1 bool
	asJSON               bool
}

func (c *cli) releaseCmd(subArgs []string) int {
	if len(subArgs) == 0 || subArgs[0] != "promote" {
		return c.fail(usageError, "usage: catalog release promote --binary PATH --key-file PATH --descriptor PATH [options]")
	}
	var o releasePromoteFlags
	fs := flag.NewFlagSet("catalog release promote", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	fs.StringVar(&c.root, "root", c.root, "catalog root")
	fs.StringVar(&o.binary, "binary", "", "path to verified release catalog binary")
	fs.StringVar(&o.keyFile, "key-file", "", "path to 0600 Ed25519 private release key")
	fs.StringVar(&o.pubkeyFile, "pubkey-file", "", "optional path to release-pub.ed25519 for cross-check")
	fs.StringVar(&o.descriptor, "descriptor", "", "output path for signed agent-catalog-latest.json")
	fs.StringVar(&o.stageDir, "stage-dir", "", "optional immutable release staging root")
	fs.StringVar(&o.commit, "commit", "", "expected Git commit SHA")
	fs.StringVar(&o.tree, "tree", "", "expected Git tree SHA")
	fs.Uint64Var(&o.releaseSeq, "release-seq", 0, "optional explicit monotonic release_seq")
	fs.BoolVar(&o.allowLegacyV1, "allow-legacy-v1", false, "permit legacy v1 layout")
	fs.BoolVar(&o.allowLegacyLibraryV1, "allow-legacy-library-v1", false, "permit legacy library layout")
	fs.BoolVar(&o.asJSON, "json", false, "print JSON output")
	if err := parseFlags(fs, subArgs[1:]); err != nil {
		return flagExit(err)
	}
	if fs.NArg() != 0 {
		return c.fail(usageError, "unexpected positional arguments for release promote")
	}
	if o.allowLegacyV1 && o.allowLegacyLibraryV1 {
		return c.fail(usageError, "choose at most one legacy migration flag")
	}
	root, err := catalogRoot(c.root)
	if err != nil {
		return c.fail(unavailable, err)
	}
	res, err := catsync.PromoteRelease(catsync.PromoteOptions{
		CatalogRoot:    root,
		BinaryPath:     o.binary,
		KeyFile:        o.keyFile,
		PubkeyFile:     o.pubkeyFile,
		DescriptorPath: o.descriptor,
		StageDir:       o.stageDir,
		Commit:         o.commit,
		Tree:           o.tree,
		ReleaseSeq:     o.releaseSeq,
		LintOptions: lint.Options{
			AllowLegacyV1:        o.allowLegacyV1,
			AllowLegacyLibraryV1: o.allowLegacyLibraryV1,
		},
	})
	if err != nil {
		return c.fail(integrity, err)
	}
	if o.asJSON {
		return c.json(res)
	}
	fmt.Fprintf(c.out, "promoted seq=%d commit=%s descriptor=%s\n", res.Descriptor.ReleaseSeq, res.Descriptor.Commit, res.DescriptorPath)
	return 0
}

type doctorFlags struct {
	profile              string
	hosts                string
	allowLegacyV1        bool
	allowLegacyLibraryV1 bool
	asJSON               bool
}

func (c *cli) doctorCmd(o doctorFlags) int {
	if o.allowLegacyV1 && o.allowLegacyLibraryV1 {
		return c.fail(usageError, "choose at most one legacy migration flag")
	}
	root := c.root
	if root == "" {
		if r, err := catalogRoot(""); err == nil {
			root = r
		} else if cfg, herr := runtime.LoadHosts(o.hosts); herr == nil {
			if _, prof, perr := cfg.ResolveProfile(o.profile); perr == nil {
				root = prof.CatalogPath
			}
		}
	}
	if root == "" {
		return c.fail(unavailable, "no catalog found, use --root DIR, CATALOG_ROOT, or hosts.json")
	}
	var err error
	root, err = filepath.Abs(root)
	if err != nil {
		return c.fail(unavailable, err)
	}
	dir, err := schema.OpenDir(root)
	if err != nil {
		return c.fail(integrity, err)
	}
	defer dir.Close()
	tree, err := schema.Snapshot(dir)
	if err != nil {
		return c.fail(integrity, err)
	}
	rep, err := doctor.Check(tree, doctor.Options{
		CatalogRoot: root,
		Profile:     o.profile,
		HostsPath:   o.hosts,
		LintOptions: lint.Options{
			AllowLegacyV1:        o.allowLegacyV1,
			AllowLegacyLibraryV1: o.allowLegacyLibraryV1,
		},
	})
	if err != nil {
		return c.fail(exitCodeFor(err), err)
	}
	if o.asJSON {
		if code := c.json(rep); code != 0 {
			return code
		}
	} else {
		fmt.Fprintf(c.out, "catalog doctor (%s): healthy=%v tokens=%d/%d installed=%s desired=%s collisions=%d stale=%d\n",
			rep.Profile, rep.Healthy, rep.StartupTokens, rep.StartupBudget, rep.InstalledRevision, rep.DesiredRevision, len(rep.PathCollisions), len(rep.StaleLinks))
		for _, cell := range rep.Matrix {
			if cell.Host == rep.HostRole {
				fmt.Fprintf(c.out, "  %s/%-9s -> %-15s active=%d dup=%d rule=%v\n",
					cell.Host, cell.Client, cell.Status, len(cell.ActiveIDs), cell.DuplicateCount, cell.RuleProvisioned)
			}
		}
	}
	if !rep.Healthy {
		if rep.PendingTxID != "" || len(rep.PathCollisions) > 0 {
			return conflict
		}
		return integrity
	}
	return 0
}

// Ensure os is referenced cleanly if needed.
var _ = os.ErrNotExist
