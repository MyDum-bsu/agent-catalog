package sync

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/MyDum-bsu/agent-catalog/internal/index"
	"github.com/MyDum-bsu/agent-catalog/internal/lint"
	"github.com/MyDum-bsu/agent-catalog/internal/runtime"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	"golang.org/x/sys/unix"
)

// Action classifies each planned operation per SPEC_CATALOG_V2 §5.
type Action string

const (
	ActionKeep       Action = "KEEP"
	ActionCreate     Action = "CREATE"
	ActionRelink     Action = "RELINK"
	ActionAdopt      Action = "ADOPT"
	ActionQuarantine Action = "QUARANTINE"
	ActionSkip       Action = "SKIP"
	ActionConflict   Action = "CONFLICT"
)

// PlanOp represents one deterministic entry in a sync plan.
type PlanOp struct {
	Action         Action    `json:"action"`
	Kind           string    `json:"kind"` // "skill_link" | "cli_link" | "rule_link" | "rule_block" | "quarantine"
	Client         string    `json:"client,omitempty"`
	Destination    string    `json:"destination"`
	Current        EntryStat `json:"current"`
	IntendedSource string    `json:"intended_source,omitempty"`
	IntendedSHA    string    `json:"intended_sha,omitempty"`
	Reason         string    `json:"reason"`
	// IntendedBytes is held in memory for rule_block updates and omitted from JSON.
	IntendedBytes []byte `json:"-"`
}

// Plan is the canonical read-only preview hashed into PlanID.
type Plan struct {
	Schema          int      `json:"schema"`
	PlanID          string   `json:"plan_id"`
	Profile         string   `json:"profile"`
	Role            string   `json:"role"`
	ProfileDigest   string   `json:"profile_digest"`
	ReleaseDir      string   `json:"release_dir"`
	ReleaseCommit   string   `json:"release_commit"`
	ReleaseDigest   string   `json:"release_digest"`
	ReleaseSeq      uint64   `json:"release_seq,omitempty"`
	CLIBinaryPath   string   `json:"cli_binary_path,omitempty"`
	CLIBinarySHA256 string   `json:"cli_binary_sha256,omitempty"`
	ActiveIDs       []string `json:"active_ids"`
	Clients         []string `json:"clients"`
	Operations      []PlanOp `json:"operations"`
	MutationCount   int      `json:"mutation_count"`
	KeepCount       int      `json:"keep_count"`
	QuarantineCount int      `json:"quarantine_count"`
	ConflictCount   int      `json:"conflict_count"`
	GeneratedAt     string   `json:"generated_at,omitempty"` // excluded from PlanID hash
}

type canonicalPlan struct {
	Schema          int      `json:"schema"`
	Profile         string   `json:"profile"`
	Role            string   `json:"role"`
	ProfileDigest   string   `json:"profile_digest"`
	ReleaseDir      string   `json:"release_dir"`
	ReleaseCommit   string   `json:"release_commit"`
	ReleaseDigest   string   `json:"release_digest"`
	ReleaseSeq      uint64   `json:"release_seq,omitempty"`
	CLIBinaryPath   string   `json:"cli_binary_path,omitempty"`
	CLIBinarySHA256 string   `json:"cli_binary_sha256,omitempty"`
	ActiveIDs       []string `json:"active_ids"`
	Clients         []string `json:"clients"`
	Operations      []PlanOp `json:"operations"`
}

func (p *Plan) computeID() error {
	cp := canonicalPlan{
		Schema:          p.Schema,
		Profile:         p.Profile,
		Role:            p.Role,
		ProfileDigest:   p.ProfileDigest,
		ReleaseDir:      p.ReleaseDir,
		ReleaseCommit:   p.ReleaseCommit,
		ReleaseDigest:   p.ReleaseDigest,
		ReleaseSeq:      p.ReleaseSeq,
		CLIBinaryPath:   p.CLIBinaryPath,
		CLIBinarySHA256: p.CLIBinarySHA256,
		ActiveIDs:       p.ActiveIDs,
		Clients:         p.Clients,
		Operations:      p.Operations,
	}
	raw, err := json.Marshal(cp, json.Deterministic(true))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	p.PlanID = hex.EncodeToString(sum[:])
	return nil
}

// PlanOptions configures read-only catalog sync --plan.
type PlanOptions struct {
	Profile          string
	HostsPath        string
	ReleaseDir       string
	ReleaseCommit    string
	CLIBinPath       string
	ExpectedCLISHA   string
	ReleaseSeq       uint64
	QuarantineBatch  string   // "" | "batch-a" | "batch-b" | "all"
	AdoptTargets     []string // explicitly reviewed legacy symlink raw targets eligible for ADOPT
	Offline          bool
	LintOptions      lint.Options
	SkipPendingCheck bool
}

// ApplyOptions configures transactional catalog sync --apply.
type ApplyOptions struct {
	PlanOptions
	PlanID            string
	ApproveQuarantine string                            // must equal PlanID when quarantine ops are present
	ForbidQuarantine  bool                              // true during --auto-update (0 conflicts & 0 quarantines)
	ClearRollbackPin  bool                              // true for manual apply or newer seq auto-update
	BeforePostOpSave  func(idx int, op JournalOp) error // fault-injection hook strictly between executeOp and post-op SaveJournal
	AfterOp           func(idx int, op JournalOp) error // crash-injection test hook after post-op SaveJournal
}

// ApplyResult summarizes a completed sync apply transaction.
type ApplyResult struct {
	TxID              string `json:"tx_id"`
	PlanID            string `json:"plan_id"`
	Profile           string `json:"profile"`
	Status            string `json:"status"` // "applied" | "noop"
	InstalledRevision string `json:"installed_revision"`
	DesiredRevision   string `json:"desired_revision"`
	ReleaseSeq        uint64 `json:"release_seq,omitempty"`
	Mutations         int    `json:"mutations"`
	Quarantines       int    `json:"quarantines"`
}

// RollbackOptions configures catalog sync --rollback.
type RollbackOptions struct {
	TxID      string
	Profile   string
	HostsPath string
}

// RollbackResult summarizes a completed rollback.
type RollbackResult struct {
	TxID              string `json:"tx_id"`
	Status            string `json:"status"`
	RestoredOps       int    `json:"restored_ops"`
	InstalledRevision string `json:"installed_revision"`
	DesiredRevision   string `json:"desired_revision"`
	RollbackPinSeq    uint64 `json:"rollback_pin_seq,omitempty"`
}

// VerifyOptions configures catalog sync --verify.
type VerifyOptions struct {
	Profile    string
	HostsPath  string
	ReleaseDir string
	CLIBinPath string
}

// VerifyResult reports the read-only verification outcome.
type VerifyResult struct {
	OK                bool     `json:"ok"`
	Profile           string   `json:"profile"`
	InstalledRevision string   `json:"installed_revision"`
	DesiredRevision   string   `json:"desired_revision"`
	PendingTxID       string   `json:"pending_tx_id,omitempty"`
	Issues            []string `json:"issues"`
}

// AutoUpdateOptions configures catalog sync --auto-update.
type AutoUpdateOptions struct {
	Profile     string
	HostsPath   string
	CLIBinPath  string // optional override when staging from local checkout
	LintOptions lint.Options
	AfterOp     func(idx int, op JournalOp) error
}

// AutoUpdateResult summarizes a signed auto-update cycle.
type AutoUpdateResult struct {
	Status            string `json:"status"` // "updated" | "noop" | "pinned_by_rollback"
	TxID              string `json:"tx_id,omitempty"`
	PlanID            string `json:"plan_id,omitempty"`
	ReleaseSeq        uint64 `json:"release_seq"`
	InstalledRevision string `json:"installed_revision"`
	DesiredRevision   string `json:"desired_revision"`
	RollbackPinSeq    uint64 `json:"rollback_pin_seq,omitempty"`
}

// BuildPlan computes a strictly read-only, deterministic sync plan for a local host profile.
func BuildPlan(opts PlanOptions) (Plan, error) {
	paths, err := runtime.ResolvePaths()
	if err != nil {
		return Plan{}, wrapSyncErr(runtime.ErrUnavailable, "resolve paths", err)
	}
	if !opts.SkipPendingCheck {
		if pendingTx, err := FindPendingJournal(paths.StateDir); err != nil {
			return Plan{}, wrapSyncErr(runtime.ErrConflict, "inspect pending journal", err)
		} else if pendingTx != "" {
			return Plan{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("unresolved pending transaction %s; run catalog sync --rollback %s first", pendingTx, pendingTx), nil)
		}
	}

	cfg, err := runtime.LoadHosts(opts.HostsPath)
	if err != nil {
		return Plan{}, err
	}
	profileName, profile, err := cfg.ResolveProfile(opts.Profile)
	if err != nil {
		return Plan{}, err
	}
	profDigest, err := profile.Digest()
	if err != nil {
		return Plan{}, wrapSyncErr(runtime.ErrIntegrity, "hash host profile", err)
	}

	// Resolve and validate the pinned catalog release directory.
	releaseDir := opts.ReleaseDir
	if releaseDir == "" {
		if profile.ExpectedCommit != "" {
			cand := filepath.Join(paths.Releases, profile.ExpectedCommit)
			if info, err := os.Lstat(cand); err == nil && info.IsDir() {
				releaseDir = cand
			}
		}
		if releaseDir == "" {
			releaseDir = profile.CatalogPath
		}
	}
	releaseDir, err = filepath.Abs(releaseDir)
	if err != nil {
		return Plan{}, wrapSyncErr(runtime.ErrIntegrity, "resolve release dir", err)
	}
	// Snapshot and lint the release tree.
	rfd, err := schema.OpenDir(releaseDir)
	if err != nil {
		return Plan{}, wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("open release dir %s", releaseDir), err)
	}
	tree, err := schema.Snapshot(rfd)
	rfd.Close()
	if err != nil {
		return Plan{}, wrapSyncErr(runtime.ErrIntegrity, "snapshot release tree", err)
	}
	// Staged release snapshots place the verified binary at bin/catalog; exclude bin/ from catalog lint/revision.
	catalogTree := make(schema.Tree, len(tree))
	for k, v := range tree {
		if k == "bin" || strings.HasPrefix(k, "bin/") {
			continue
		}
		catalogTree[k] = v
	}

	lintOpts := opts.LintOptions
	if !lintOpts.AllowLegacyV1 && !lintOpts.AllowLegacyLibraryV1 && !catalogTree.Has("active/catalog-router/catalog.json") {
		lintOpts.AllowLegacyV1 = true
	}
	lintRep := lint.Check(catalogTree, lintOpts)
	if err := lintRep.Err(); err != nil {
		return Plan{}, wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("release lint failed: %v", err), nil)
	}
	releaseDigest, err := index.Revision(lintRep.Records)
	if err != nil {
		return Plan{}, wrapSyncErr(runtime.ErrIntegrity, "compute release revision", err)
	}

	releaseCommit := opts.ReleaseCommit
	if releaseCommit == "" {
		releaseCommit = profile.ExpectedCommit
	}
	if _, err := os.Lstat(filepath.Join(releaseDir, ".git")); err == nil {
		dirty, err := runGit(releaseDir, "status", "--porcelain")
		if err != nil {
			return Plan{}, wrapSyncErr(runtime.ErrIntegrity, "check release git status", err)
		}
		if dirty != "" {
			return Plan{}, wrapSyncErr(runtime.ErrConflict, "refusing to sync from dirty checkout", nil)
		}
		head, err := runGit(releaseDir, "rev-parse", "--verify", "HEAD^{commit}")
		if err != nil {
			return Plan{}, wrapSyncErr(runtime.ErrIntegrity, "read release git HEAD", err)
		}
		if opts.ReleaseDir == "" && profile.ExpectedCommit != "" && head != profile.ExpectedCommit {
			return Plan{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("checkout HEAD %s != expected_commit %s", head, profile.ExpectedCommit), nil)
		}
		releaseCommit = head
	}
	if releaseCommit == "" {
		releaseCommit = releaseDigest
	}

	// Discover active skill IDs from validated tree.
	var activeIDs []string
	for _, name := range catalogTree.Names() {
		if path.Dir(name) == "active" && catalogTree[name].Mode.IsDir() {
			activeIDs = append(activeIDs, path.Base(name))
		}
	}
	slices.Sort(activeIDs)

	// Render the canonical catalog map block for ~/.agents/RULES.md and distinct adapters.
	mapBlock, err := RenderCatalogMap(catalogTree, lintRep.Records)
	if err != nil {
		return Plan{}, wrapSyncErr(runtime.ErrIntegrity, "render catalog map", err)
	}

	// Load existing ownership ledger.
	ledger, _, err := LoadLedger(paths.StateDir, profileName)
	if err != nil {
		return Plan{}, wrapSyncErr(runtime.ErrIntegrity, "load ownership ledger", err)
	}

	// Build normalized list of all 7 harnesses (preserving profile overrides while guaranteeing zero-duplicate pre-provisioning).
	clients := resolveAllClients(paths.Home, profile)

	var ops []PlanOp
	seenSkillRoots := make(map[string]bool)
	seenSkillDirID := make(map[string]bool) // dev:ino dedup for existing roots

	// 1. Active skill symlinks STRICTLY in ~/.agents/skills and ~/.claude/skills (zero duplicates!).
	// Plus any explicitly verified fallback skill root.
	primarySkillRoots := []string{
		filepath.Join(paths.Home, ".agents", "skills"),
		filepath.Join(paths.Home, ".claude", "skills"),
	}
	for _, cl := range clients {
		if cl.SkillRoot != "" {
			cleanRoot := filepath.Clean(cl.SkillRoot)
			if !slices.Contains(primarySkillRoots, cleanRoot) {
				// Only allow primary roots ~/.agents/skills, ~/.claude/skills, or explicitly configured profile roots.
				primarySkillRoots = append(primarySkillRoots, cleanRoot)
			}
		}
		if cl.FallbackSkillRoot != "" && cl.FallbackVerified {
			cleanFB := filepath.Clean(cl.FallbackSkillRoot)
			if !slices.Contains(primarySkillRoots, cleanFB) {
				primarySkillRoots = append(primarySkillRoots, cleanFB)
			}
		}
	}
	slices.Sort(primarySkillRoots)

	adoptSet := make(map[string]bool, len(opts.AdoptTargets))
	for _, t := range opts.AdoptTargets {
		adoptSet[filepath.Clean(t)] = true
	}

	for _, rootPath := range primarySkillRoots {
		cleanRoot := filepath.Clean(rootPath)
		if seenSkillRoots[cleanRoot] {
			continue
		}
		seenSkillRoots[cleanRoot] = true

		dir, st, openErr := openSafeDir(paths.Home, cleanRoot)
		if openErr != nil {
			if errors.Is(openErr, os.ErrNotExist) || errors.Is(openErr, syscall.ENOENT) {
				// Root doesn't exist yet: verify nearest existing parent chain is safe.
				if err := verifyCreatableParent(paths.Home, cleanRoot); err != nil {
					ops = append(ops, PlanOp{
						Action:      ActionConflict,
						Kind:        "skill_link",
						Destination: cleanRoot,
						Reason:      fmt.Sprintf("unsafe parent chain: %v", err),
					})
					continue
				}
				for _, id := range activeIDs {
					dst := filepath.Join(cleanRoot, id)
					target := filepath.Join(releaseDir, "active", id)
					ops = append(ops, PlanOp{
						Action:         ActionCreate,
						Kind:           "skill_link",
						Destination:    dst,
						Current:        EntryStat{Exists: false},
						IntendedSource: target,
						Reason:         "create managed active skill symlink",
					})
				}
				continue
			}
			// Parent symlink escape, loop, EACCES, or foreign writable parent -> CONFLICT!
			ops = append(ops, PlanOp{
				Action:      ActionConflict,
				Kind:        "skill_link",
				Destination: cleanRoot,
				Reason:      fmt.Sprintf("cannot safely open skill root: %v", openErr),
			})
			continue
		}

		// Deduplicate existing roots by (dev, ino) directory identity.
		dirID := fmt.Sprintf("%d:%d", st.Dev, st.Ino)
		if seenSkillDirID[dirID] {
			dir.Close()
			continue
		}
		seenSkillDirID[dirID] = true

		// Plan each active skill slot inside this deduplicated root.
		activeSet := make(map[string]bool, len(activeIDs))
		for _, id := range activeIDs {
			activeSet[id] = true
			dst := filepath.Join(cleanRoot, id)
			target := filepath.Join(releaseDir, "active", id)
			cur, err := inspectEntry(dir, cleanRoot, id, false)
			if err != nil {
				ops = append(ops, PlanOp{
					Action:         ActionConflict,
					Kind:           "skill_link",
					Destination:    dst,
					IntendedSource: target,
					Reason:         fmt.Sprintf("inspect failed: %v", err),
				})
				continue
			}
			op := classifySymlinkSlot(dst, "skill_link", target, cur, ledger, adoptSet)
			ops = append(ops, op)
		}

		// Inspect other entries in this root: check ledger-owned retired skills,
		// and preserve foreign/provider-managed/unowned dangling links untouched!
		entries, readErr := dir.ReadDir(-1)
		if readErr == nil {
			slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
			for _, e := range entries {
				name := e.Name()
				if activeSet[name] || strings.HasPrefix(name, ".catalog-sync-") {
					continue
				}
				dst := filepath.Join(cleanRoot, name)
				if IsProtectedEntry(name) {
					continue
				}
				entry, owned := ledger.Entries[dst]
				if !owned || entry.Kind != "skill_link" {
					// Unowned entry (directory, foreign link, or unowned dangling alias):
					// NEVER move on routine sync! Even if a dangling alias points through an
					// intermediate link into active/, a resolved path cannot establish ownership.
					continue
				}
				cur, err := inspectEntry(dir, cleanRoot, name, false)
				if err != nil {
					ops = append(ops, PlanOp{
						Action:      ActionConflict,
						Kind:        "quarantine",
						Destination: dst,
						Reason:      fmt.Sprintf("inspect retired managed link: %v", err),
					})
					continue
				}
				if cur.Exists && cur.IsSymlink && cur.Dev == entry.Dev && cur.Ino == entry.Ino && cur.RawTarget == entry.RawTarget {
					ops = append(ops, PlanOp{
						Action:      ActionQuarantine,
						Kind:        "quarantine",
						Client:      clientLabelForRoot(paths.Home, cleanRoot),
						Destination: dst,
						Current:     cur,
						Reason:      "quarantine retired ledger-owned active skill link",
					})
				} else if cur.Exists {
					ops = append(ops, PlanOp{
						Action:      ActionConflict,
						Kind:        "quarantine",
						Destination: dst,
						Current:     cur,
						Reason:      "ledger-owned retired entry changed externally",
					})
				}
			}
		}
		dir.Close()
	}

	// 2. Reviewed legacy quarantine batch (38 Batch A + 23 Batch B), strictly excluding the 2 archive links.
	if opts.QuarantineBatch != "" {
		qSpecs, err := LegacyQuarantineSpecs(paths.Home, opts.QuarantineBatch)
		if err != nil {
			return Plan{}, wrapSyncErr(runtime.ErrUsage, err.Error(), nil)
		}
		for _, spec := range qSpecs {
			rootDir := filepath.Join(paths.Home, spec.RootRel)
			dst := filepath.Join(rootDir, spec.Name)
			dir, _, openErr := openSafeDir(paths.Home, rootDir)
			if openErr != nil {
				if errors.Is(openErr, os.ErrNotExist) || errors.Is(openErr, syscall.ENOENT) {
					continue
				}
				ops = append(ops, PlanOp{
					Action:      ActionConflict,
					Kind:        "quarantine",
					Client:      spec.Client,
					Destination: dst,
					Reason:      fmt.Sprintf("unsafe quarantine root: %v", openErr),
				})
				continue
			}
			cur, err := inspectEntry(dir, rootDir, spec.Name, false)
			dir.Close()
			if err != nil {
				ops = append(ops, PlanOp{
					Action:      ActionConflict,
					Kind:        "quarantine",
					Client:      spec.Client,
					Destination: dst,
					Reason:      fmt.Sprintf("inspect quarantine candidate: %v", err),
				})
				continue
			}
			if !cur.Exists {
				continue
			}
			if !cur.IsSymlink {
				ops = append(ops, PlanOp{
					Action:      ActionConflict,
					Kind:        "quarantine",
					Client:      spec.Client,
					Destination: dst,
					Current:     cur,
					Reason:      "quarantine candidate is not a symlink",
				})
				continue
			}
			if cur.TargetStatus == "loop" {
				ops = append(ops, PlanOp{
					Action:      ActionConflict,
					Kind:        "quarantine",
					Client:      spec.Client,
					Destination: dst,
					Current:     cur,
					Reason:      "symlink loop at quarantine candidate",
				})
				continue
			}
			if cur.TargetStatus != "missing" {
				// Target actually exists -> NOT dangling; preserve untouched!
				ops = append(ops, PlanOp{
					Action:      ActionSkip,
					Kind:        "quarantine",
					Client:      spec.Client,
					Destination: dst,
					Current:     cur,
					Reason:      "target exists; not a dangling link",
				})
				continue
			}
			if cur.RawTarget != spec.ExpectedTarget {
				ops = append(ops, PlanOp{
					Action:      ActionConflict,
					Kind:        "quarantine",
					Client:      spec.Client,
					Destination: dst,
					Current:     cur,
					Reason:      fmt.Sprintf("raw target %q does not match reviewed quarantine target %q", cur.RawTarget, spec.ExpectedTarget),
				})
				continue
			}
			ops = append(ops, PlanOp{
				Action:      ActionQuarantine,
				Kind:        "quarantine",
				Client:      spec.Client,
				Destination: dst,
				Current:     cur,
				Reason:      fmt.Sprintf("quarantine reviewed %s dangling link", spec.Batch),
			})
		}
	}

	// 3. CLI binary symlink (~/.local/bin/catalog -> <release>/bin/catalog) in the same transaction.
	cliBinSrc, cliBinSHA, err := resolveCLIBinary(releaseDir, opts.CLIBinPath, opts.ExpectedCLISHA)
	if err != nil {
		return Plan{}, err
	}
	if cliBinSrc != "" {
		binDir := profile.CLIBinDir
		if binDir == "" {
			binDir = paths.DefaultBin
		}
		binDir = filepath.Clean(binDir)
		cliDst := filepath.Join(binDir, "catalog")
		if dir, _, openErr := openSafeDir(paths.Home, binDir); openErr == nil {
			cur, err := inspectEntry(dir, binDir, "catalog", false)
			dir.Close()
			if err != nil {
				ops = append(ops, PlanOp{
					Action:         ActionConflict,
					Kind:           "cli_link",
					Destination:    cliDst,
					IntendedSource: cliBinSrc,
					Reason:         fmt.Sprintf("inspect cli link: %v", err),
				})
			} else {
				ops = append(ops, classifySymlinkSlot(cliDst, "cli_link", cliBinSrc, cur, ledger, adoptSet))
			}
		} else if errors.Is(openErr, os.ErrNotExist) || errors.Is(openErr, syscall.ENOENT) {
			if err := verifyCreatableParent(paths.Home, binDir); err != nil {
				ops = append(ops, PlanOp{
					Action:      ActionConflict,
					Kind:        "cli_link",
					Destination: cliDst,
					Reason:      fmt.Sprintf("unsafe cli bin parent: %v", err),
				})
			} else {
				ops = append(ops, PlanOp{
					Action:         ActionCreate,
					Kind:           "cli_link",
					Destination:    cliDst,
					Current:        EntryStat{Exists: false},
					IntendedSource: cliBinSrc,
					Reason:         "create managed catalog CLI symlink",
				})
			}
		} else {
			ops = append(ops, PlanOp{
				Action:      ActionConflict,
				Kind:        "cli_link",
				Destination: cliDst,
				Reason:      fmt.Sprintf("cannot safely open cli bin dir: %v", openErr),
			})
		}
	}

	// 4. Shared ~/.agents/RULES.md managed block + non-destructive pre-provisioning of all 7 harness rule entrypoints.
	ruleOps := planRules(paths.Home, clients, mapBlock, ledger)
	ops = append(ops, ruleOps...)

	// Sort operations canonically by destination + kind for deterministic PlanID hashing.
	slices.SortFunc(ops, func(a, b PlanOp) int {
		if c := strings.Compare(a.Destination, b.Destination); c != 0 {
			return c
		}
		return strings.Compare(a.Kind, b.Kind)
	})

	p := Plan{
		Schema:          schema.Version,
		Profile:         profileName,
		Role:            profile.Role,
		ProfileDigest:   profDigest,
		ReleaseDir:      releaseDir,
		ReleaseCommit:   releaseCommit,
		ReleaseDigest:   releaseDigest,
		ReleaseSeq:      opts.ReleaseSeq,
		CLIBinaryPath:   cliBinSrc,
		CLIBinarySHA256: cliBinSHA,
		ActiveIDs:       activeIDs,
		Clients:         clientNames(clients),
		Operations:      ops,
		GeneratedAt:     time.Now().UTC().Format(time.RFC3339),
	}
	for _, op := range ops {
		switch op.Action {
		case ActionKeep, ActionSkip:
			p.KeepCount++
		case ActionConflict:
			p.ConflictCount++
		case ActionQuarantine:
			p.QuarantineCount++
			p.MutationCount++
		case ActionCreate, ActionRelink, ActionAdopt:
			p.MutationCount++
		}
	}
	if err := p.computeID(); err != nil {
		return Plan{}, wrapSyncErr(runtime.ErrIntegrity, "hash sync plan", err)
	}
	return p, nil
}

func resolveCLIBinary(releaseDir, explicitBin, expectedSHA string) (string, string, error) {
	binPath := explicitBin
	if binPath == "" {
		cand := filepath.Join(releaseDir, "bin", "catalog")
		if _, err := os.Lstat(cand); err == nil {
			binPath = cand
		}
	}
	if binPath == "" {
		if expectedSHA != "" {
			return "", "", wrapSyncErr(runtime.ErrIntegrity, "expected release binary missing", nil)
		}
		return "", "", nil
	}
	absBin, err := filepath.Abs(binPath)
	if err != nil {
		return "", "", wrapSyncErr(runtime.ErrIntegrity, "resolve cli binary path", err)
	}
	sha, info, err := runtime.FileSHA256(absBin)
	if err != nil {
		return "", "", wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("invalid release CLI binary %s", absBin), err)
	}
	if info.Mode().Perm()&0111 == 0 {
		return "", "", wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("release CLI binary %s is not executable", absBin), nil)
	}
	if expectedSHA != "" && sha != expectedSHA {
		return "", "", wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("release CLI binary sha256 mismatch: got %s, want %s", sha, expectedSHA), nil)
	}
	return absBin, sha, nil
}

func classifySymlinkSlot(dst, kind, target string, cur EntryStat, ledger Ledger, adoptSet map[string]bool) PlanOp {
	if !cur.Exists {
		return PlanOp{
			Action:         ActionCreate,
			Kind:           kind,
			Destination:    dst,
			Current:        cur,
			IntendedSource: target,
			Reason:         "create managed symlink",
		}
	}
	if !cur.IsSymlink {
		return PlanOp{
			Action:         ActionConflict,
			Kind:           kind,
			Destination:    dst,
			Current:        cur,
			IntendedSource: target,
			Reason:         "existing non-symlink entry conflicts with managed destination",
		}
	}
	if cur.TargetStatus == "loop" {
		return PlanOp{
			Action:         ActionConflict,
			Kind:           kind,
			Destination:    dst,
			Current:        cur,
			IntendedSource: target,
			Reason:         "symlink loop at destination",
		}
	}
	entry, owned := ledger.Entries[dst]
	if owned && entry.Kind == kind {
		if cur.RawTarget == target && cur.TargetStatus == "ok" && cur.Dev == entry.Dev && cur.Ino == entry.Ino {
			return PlanOp{
				Action:         ActionKeep,
				Kind:           kind,
				Destination:    dst,
				Current:        cur,
				IntendedSource: target,
				Reason:         "already synchronized and ledger-verified",
			}
		}
		if cur.Dev == entry.Dev && cur.Ino == entry.Ino && cur.RawTarget == entry.RawTarget {
			return PlanOp{
				Action:         ActionRelink,
				Kind:           kind,
				Destination:    dst,
				Current:        cur,
				IntendedSource: target,
				Reason:         "update managed symlink to new release",
			}
		}
		// Destination symlink was modified externally outside the ledger!
		return PlanOp{
			Action:         ActionConflict,
			Kind:           kind,
			Destination:    dst,
			Current:        cur,
			IntendedSource: target,
			Reason:         "managed symlink modified externally (inode/target mismatch with ledger)",
		}
	}
	// Not in ledger: allow ADOPT only if raw target is explicitly reviewed.
	if adoptSet[filepath.Clean(cur.RawTarget)] {
		return PlanOp{
			Action:         ActionAdopt,
			Kind:           kind,
			Destination:    dst,
			Current:        cur,
			IntendedSource: target,
			Reason:         "adopt explicitly reviewed legacy symlink",
		}
	}
	return PlanOp{
		Action:         ActionConflict,
		Kind:           kind,
		Destination:    dst,
		Current:        cur,
		IntendedSource: target,
		Reason:         fmt.Sprintf("unowned foreign symlink (-> %s); pass --adopt after review", cur.RawTarget),
	}
}

func planRules(home string, clients []runtime.ClientProfile, mapBlock string, ledger Ledger) []PlanOp {
	var ops []PlanOp
	sharedRules := filepath.Join(home, ".agents", "RULES.md")
	sharedDir := filepath.Dir(sharedRules)

	// 1. Plan shared ~/.agents/RULES.md managed block.
	sharedUpdated := planRuleFile(home, sharedRules, mapBlock)
	ops = append(ops, sharedUpdated)

	// Track canonical real path of ~/.agents/RULES.md so shared symlinks are updated once.
	sharedReal := sharedRules
	if r, err := filepath.EvalSymlinks(sharedRules); err == nil {
		sharedReal = r
	}
	seenRuleDests := map[string]bool{sharedRules: true}

	// 2. Plan all 7 harness rule entrypoints (including ~/.config/opencode/AGENTS.md pre-provisioning).
	for _, cl := range clients {
		rulePath := filepath.Clean(cl.RuleFile)
		if rulePath == "" || seenRuleDests[rulePath] {
			continue
		}
		seenRuleDests[rulePath] = true
		parent := filepath.Dir(rulePath)
		base := filepath.Base(rulePath)

		dir, _, openErr := openSafeDir(home, parent)
		if openErr != nil {
			if errors.Is(openErr, os.ErrNotExist) || errors.Is(openErr, syscall.ENOENT) {
				if err := verifyCreatableParent(home, parent); err != nil {
					ops = append(ops, PlanOp{
						Action:      ActionConflict,
						Kind:        "rule_link",
						Client:      cl.Client,
						Destination: rulePath,
						Reason:      fmt.Sprintf("unsafe rule parent directory: %v", err),
					})
					continue
				}
				// Pre-provision missing harness rule entrypoint as symlink to ~/.agents/RULES.md!
				ops = append(ops, PlanOp{
					Action:         ActionCreate,
					Kind:           "rule_link",
					Client:         cl.Client,
					Destination:    rulePath,
					Current:        EntryStat{Exists: false},
					IntendedSource: sharedRules,
					Reason:         fmt.Sprintf("pre-provision %s rule link to shared RULES.md", cl.Client),
				})
				continue
			}
			ops = append(ops, PlanOp{
				Action:      ActionConflict,
				Kind:        "rule_link",
				Client:      cl.Client,
				Destination: rulePath,
				Reason:      fmt.Sprintf("cannot safely open rule parent dir: %v", openErr),
			})
			continue
		}
		cur, err := inspectEntry(dir, parent, base, true)
		dir.Close()
		if err != nil {
			ops = append(ops, PlanOp{
				Action:      ActionConflict,
				Kind:        "rule_link",
				Client:      cl.Client,
				Destination: rulePath,
				Reason:      fmt.Sprintf("inspect rule file: %v", err),
			})
			continue
		}
		if !cur.Exists {
			ops = append(ops, PlanOp{
				Action:         ActionCreate,
				Kind:           "rule_link",
				Client:         cl.Client,
				Destination:    rulePath,
				Current:        cur,
				IntendedSource: sharedRules,
				Reason:         fmt.Sprintf("pre-provision %s rule link to shared RULES.md", cl.Client),
			})
			continue
		}
		if cur.IsSymlink {
			if cur.TargetStatus == "loop" {
				ops = append(ops, PlanOp{
					Action:      ActionConflict,
					Kind:        "rule_link",
					Client:      cl.Client,
					Destination: rulePath,
					Current:     cur,
					Reason:      "symlink loop at harness rule file",
				})
				continue
			}
			// Preserve symlink identity when it resolves to shared ~/.agents/RULES.md!
			rawResolved := cur.RawTarget
			if !filepath.IsAbs(rawResolved) {
				rawResolved = filepath.Join(parent, rawResolved)
			}
			rawResolved = filepath.Clean(rawResolved)
			if cur.ResolvedPath == sharedReal || rawResolved == sharedRules || rawResolved == filepath.Join(sharedDir, "RULES.md") {
				ops = append(ops, PlanOp{
					Action:         ActionKeep,
					Kind:           "rule_link",
					Client:         cl.Client,
					Destination:    rulePath,
					Current:        cur,
					IntendedSource: sharedRules,
					Reason:         "shared rule symlink preserved (updated once via RULES.md)",
				})
				continue
			}
			// Symlink to an unrecognized foreign rule file -> CONFLICT (never clobber!).
			ops = append(ops, PlanOp{
				Action:      ActionConflict,
				Kind:        "rule_link",
				Client:      cl.Client,
				Destination: rulePath,
				Current:     cur,
				Reason:      fmt.Sprintf("unrecognized rule symlink (-> %s)", cur.RawTarget),
			})
			continue
		}
		if cur.IsRegular {
			// Distinct regular rule adapter (e.g. separate Devin AGENTS.md): insert/update ONE managed block,
			// preserving all local content outside markers!
			op := planRuleFile(home, rulePath, mapBlock)
			op.Client = cl.Client
			ops = append(ops, op)
			continue
		}
		ops = append(ops, PlanOp{
			Action:      ActionConflict,
			Kind:        "rule_block",
			Client:      cl.Client,
			Destination: rulePath,
			Current:     cur,
			Reason:      "harness rule path is neither a regular file nor a symlink",
		})
	}
	_ = ledger
	return ops
}

func planRuleFile(home, rulePath, mapBlock string) PlanOp {
	parent := filepath.Dir(rulePath)
	base := filepath.Base(rulePath)
	dir, _, openErr := openSafeDir(home, parent)
	if openErr != nil {
		if errors.Is(openErr, os.ErrNotExist) || errors.Is(openErr, syscall.ENOENT) {
			if err := verifyCreatableParent(home, parent); err != nil {
				return PlanOp{
					Action:      ActionConflict,
					Kind:        "rule_block",
					Destination: rulePath,
					Reason:      fmt.Sprintf("unsafe rule directory parent: %v", err),
				}
			}
			sum := sha256.Sum256([]byte(mapBlock))
			return PlanOp{
				Action:        ActionCreate,
				Kind:          "rule_block",
				Destination:   rulePath,
				Current:       EntryStat{Exists: false},
				IntendedSHA:   hex.EncodeToString(sum[:]),
				IntendedBytes: []byte(mapBlock),
				Reason:        "create rules file with managed catalog block",
			}
		}
		return PlanOp{
			Action:      ActionConflict,
			Kind:        "rule_block",
			Destination: rulePath,
			Reason:      fmt.Sprintf("cannot safely open rule dir: %v", openErr),
		}
	}
	defer dir.Close()

	cur, err := inspectEntry(dir, parent, base, true)
	if err != nil {
		return PlanOp{
			Action:      ActionConflict,
			Kind:        "rule_block",
			Destination: rulePath,
			Reason:      fmt.Sprintf("inspect rule file: %v", err),
		}
	}
	if !cur.Exists {
		sum := sha256.Sum256([]byte(mapBlock))
		return PlanOp{
			Action:        ActionCreate,
			Kind:          "rule_block",
			Destination:   rulePath,
			Current:       cur,
			IntendedSHA:   hex.EncodeToString(sum[:]),
			IntendedBytes: []byte(mapBlock),
			Reason:        "create rules file with managed catalog block",
		}
	}
	if !cur.IsRegular {
		return PlanOp{
			Action:      ActionConflict,
			Kind:        "rule_block",
			Destination: rulePath,
			Current:     cur,
			Reason:      "rules file must be a regular file",
		}
	}
	existing, _, err := readFileAt(int(dir.Fd()), base, 4<<20)
	if err != nil {
		return PlanOp{
			Action:      ActionConflict,
			Kind:        "rule_block",
			Destination: rulePath,
			Current:     cur,
			Reason:      fmt.Sprintf("read rule file: %v", err),
		}
	}
	updated, changed, err := ApplyManagedBlock(existing, true, mapBlock)
	if err != nil {
		return PlanOp{
			Action:      ActionConflict,
			Kind:        "rule_block",
			Destination: rulePath,
			Current:     cur,
			Reason:      err.Error(),
		}
	}
	sum := sha256.Sum256(updated)
	sha := hex.EncodeToString(sum[:])
	if !changed {
		return PlanOp{
			Action:      ActionKeep,
			Kind:        "rule_block",
			Destination: rulePath,
			Current:     cur,
			IntendedSHA: sha,
			Reason:      "managed catalog block up to date",
		}
	}
	return PlanOp{
		Action:        ActionRelink,
		Kind:          "rule_block",
		Destination:   rulePath,
		Current:       cur,
		IntendedSHA:   sha,
		IntendedBytes: updated,
		Reason:        "update managed catalog block preserving local rules",
	}
}

func resolveAllClients(home string, prof runtime.HostProfile) []runtime.ClientProfile {
	byClient := make(map[string]runtime.ClientProfile)
	for _, clName := range runtime.AllClients {
		byClient[clName] = runtime.DefaultClientSpec(home, clName)
	}
	for _, cl := range prof.Clients {
		def := byClient[cl.Client]
		merged := cl
		if merged.ID == "" {
			merged.ID = def.ID
		}
		if merged.Home == "" {
			merged.Home = def.Home
		}
		if merged.SkillRoot == "" {
			merged.SkillRoot = def.SkillRoot
		}
		if merged.RuleFile == "" {
			merged.RuleFile = def.RuleFile
		}
		if len(merged.CompatRoots) == 0 {
			merged.CompatRoots = def.CompatRoots
		}
		byClient[cl.Client] = merged
	}
	var out []runtime.ClientProfile
	for _, clName := range runtime.AllClients {
		out = append(out, byClient[clName])
	}
	return out
}

func clientNames(clients []runtime.ClientProfile) []string {
	out := make([]string, 0, len(clients))
	for _, c := range clients {
		out = append(out, c.Client)
	}
	return out
}

func clientLabelForRoot(home, root string) string {
	rel, err := filepath.Rel(home, root)
	if err != nil {
		return "shared"
	}
	switch filepath.ToSlash(rel) {
	case ".claude/skills":
		return "claude"
	case ".pi/agent/skills":
		return "pi"
	case ".config/opencode/skills":
		return "opencode"
	default:
		return "shared"
	}
}

func verifyCreatableParent(home, absDir string) error {
	clean := filepath.Clean(absDir)
	homeClean := filepath.Clean(home)
	if !pathWithin(homeClean, clean) {
		return fmt.Errorf("directory %s is outside user home %s", clean, homeClean)
	}
	// Walk upward until we reach an existing directory, then validate that existing chain via openSafeDir.
	cur := clean
	for {
		if _, err := os.Lstat(cur); err == nil {
			f, _, err := openSafeDir(homeClean, cur)
			if err != nil {
				return err
			}
			f.Close()
			return nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		next := filepath.Dir(cur)
		if next == cur {
			return fmt.Errorf("no existing parent for %s", absDir)
		}
		cur = next
	}
}

// Apply executes a verified plan transactionally under an exclusive per-user lock,
// recomputing plan preconditions, journaling preimages, applying via unix.Renameat2,
// verifying post-apply state, and atomically committing the 0600 ownership ledger.
func Apply(opts ApplyOptions) (ApplyResult, error) {
	if strings.TrimSpace(opts.PlanID) == "" {
		return ApplyResult{}, wrapSyncErr(runtime.ErrUsage, "apply requires --plan-id DIGEST", nil)
	}
	paths, err := runtime.ResolvePaths()
	if err != nil {
		return ApplyResult{}, wrapSyncErr(runtime.ErrUnavailable, "resolve paths", err)
	}
	lock, err := AcquireSyncLock(paths.StateDir)
	if err != nil {
		return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, err.Error(), nil)
	}
	defer lock.Close()

	return applyLocked(paths, opts)
}

func applyLocked(paths runtime.Paths, opts ApplyOptions) (ApplyResult, error) {
	if pendingTx, err := FindPendingJournal(paths.StateDir); err != nil {
		return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, "check pending journal", err)
	} else if pendingTx != "" {
		return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("unresolved pending transaction %s; rollback required before apply", pendingTx), nil)
	}

	// Recompute fresh plan under the exclusive lock and require an identical PlanID!
	planOpts := opts.PlanOptions
	planOpts.SkipPendingCheck = true
	plan, err := BuildPlan(planOpts)
	if err != nil {
		return ApplyResult{}, err
	}
	if plan.PlanID != opts.PlanID {
		return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("plan drift detected (fresh %s != expected %s); regenerate plan", plan.PlanID, opts.PlanID), nil)
	}
	if plan.ConflictCount > 0 {
		return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("refusing apply: %d conflict(s) in plan", plan.ConflictCount), nil)
	}
	if plan.QuarantineCount > 0 {
		if opts.ForbidQuarantine {
			return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("auto-update refused: %d quarantine operation(s) require manual approval", plan.QuarantineCount), nil)
		}
		if opts.ApproveQuarantine != plan.PlanID {
			return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("quarantine operations require --approve-quarantine %s", plan.PlanID), nil)
		}
	}

	ledger, _, err := LoadLedger(paths.StateDir, plan.Profile)
	if err != nil {
		return ApplyResult{}, wrapSyncErr(runtime.ErrIntegrity, "load ledger", err)
	}

	// No-op plan: update revision metadata cleanly without creating a mutating transaction.
	if plan.MutationCount == 0 {
		ledger.Profile = plan.Profile
		ledger.InstalledRev = plan.ReleaseCommit
		ledger.DesiredRev = plan.ReleaseCommit
		if plan.ReleaseSeq > 0 {
			ledger.InstalledSeq = plan.ReleaseSeq
			if plan.ReleaseSeq > ledger.MinReleaseSeq {
				ledger.MinReleaseSeq = plan.ReleaseSeq
			}
		}
		if opts.ClearRollbackPin {
			ledger.RollbackPinSeq = 0
		}
		if err := SaveLedger(paths.StateDir, ledger); err != nil {
			return ApplyResult{}, wrapSyncErr(runtime.ErrUnavailable, "save ledger", err)
		}
		_ = SaveStatusFile(paths.StateDir, StatusFile{
			Profile:           plan.Profile,
			Status:            "ok",
			InstalledRevision: ledger.InstalledRev,
			DesiredRevision:   ledger.DesiredRev,
			ReleaseSeq:        ledger.InstalledSeq,
			MinReleaseSeq:     ledger.MinReleaseSeq,
			RollbackPinSeq:    ledger.RollbackPinSeq,
			LastTxID:          ledger.LastTxID,
		})
		return ApplyResult{
			PlanID:            plan.PlanID,
			Profile:           plan.Profile,
			Status:            "noop",
			InstalledRevision: ledger.InstalledRev,
			DesiredRevision:   ledger.DesiredRev,
			ReleaseSeq:        ledger.InstalledSeq,
		}, nil
	}

	txID := newTxID()
	recoveryDir := filepath.Join(paths.StateDir, "recovery", txID)
	if err := os.MkdirAll(recoveryDir, 0700); err != nil {
		return ApplyResult{}, wrapSyncErr(runtime.ErrUnavailable, "create recovery dir", err)
	}
	recFile, recSt, err := openSafeDir(paths.Home, recoveryDir)
	if err != nil {
		return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, "open recovery dir safely", err)
	}
	defer recFile.Close()

	// Build durable Journal with preimages and pre-verify same-filesystem recovery for every mutating op.
	j := Journal{
		Schema:         schema.Version,
		TxID:           txID,
		PlanID:         plan.PlanID,
		Profile:        plan.Profile,
		Status:         "pending",
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
		PrevLedger:     cloneLedger(ledger),
		NextRelease:    plan.ReleaseCommit,
		NextReleaseSeq: plan.ReleaseSeq,
		NextDesiredRev: plan.ReleaseCommit,
		RecoveryDir:    recoveryDir,
	}

	type execStep struct {
		planOp PlanOp
		jIdx   int
	}
	var steps []execStep

	for _, op := range plan.Operations {
		if op.Action == ActionKeep || op.Action == ActionSkip {
			continue
		}
		parent := filepath.Dir(op.Destination)
		base := filepath.Base(op.Destination)
		// Pre-check same-device requirement for displacement/quarantine before any mutation!
		if op.Action == ActionRelink || op.Action == ActionAdopt || op.Action == ActionQuarantine {
			pdir, pSt, err := openSafeDir(paths.Home, parent)
			if err != nil {
				return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("open parent %s", parent), err)
			}
			pdir.Close()
			if !sameDeviceCheck(pSt.Dev, recSt.Dev) {
				return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("cross-device recovery/quarantine refused for %s (%v)", op.Destination, syscall.EXDEV), nil)
			}
		}

		var recPath string
		switch op.Action {
		case ActionRelink, ActionAdopt:
			recPath = filepath.Join(recoveryDir, fmt.Sprintf("displaced-%04d-%s", len(j.Ops), base))
		case ActionQuarantine:
			clientSub := op.Client
			if clientSub == "" {
				clientSub = "shared"
			}
			recPath = filepath.Join(recoveryDir, "quarantine", clientSub, base)
		}

		jop := JournalOp{
			Index:          len(j.Ops),
			Action:         op.Action,
			Kind:           op.Kind,
			Client:         op.Client,
			Destination:    op.Destination,
			ParentDir:      parent,
			BaseName:       base,
			IntendedTarget: op.IntendedSource,
			IntendedSHA:    op.IntendedSHA,
			RecoveryPath:   recPath,
			Preimage: Preimage{
				Exists:     op.Current.Exists,
				IsSymlink:  op.Current.IsSymlink,
				IsRegular:  op.Current.IsRegular,
				RawTarget:  op.Current.RawTarget,
				ContentSHA: op.Current.ContentSHA,
				Mode:       op.Current.Mode,
				Dev:        op.Current.Dev,
				Ino:        op.Current.Ino,
				MtimeNsec:  op.Current.MtimeNsec,
			},
		}
		steps = append(steps, execStep{planOp: op, jIdx: len(j.Ops)})
		j.Ops = append(j.Ops, jop)
	}

	// Persist and fsync pending journal BEFORE mutating any target path.
	if err := SaveJournal(paths.StateDir, j); err != nil {
		return ApplyResult{}, wrapSyncErr(runtime.ErrUnavailable, "write pending journal", err)
	}

	// Execute every mutating step atomically via renameat2.
	newLedger := cloneLedger(ledger)
	newLedger.Profile = plan.Profile
	newLedger.InstalledRev = plan.ReleaseCommit
	newLedger.DesiredRev = plan.ReleaseCommit
	if plan.ReleaseSeq > 0 {
		newLedger.InstalledSeq = plan.ReleaseSeq
		if plan.ReleaseSeq > newLedger.MinReleaseSeq {
			newLedger.MinReleaseSeq = plan.ReleaseSeq
		}
	}
	if opts.ClearRollbackPin {
		newLedger.RollbackPinSeq = 0
	}
	newLedger.LastTxID = txID

	for _, step := range steps {
		jop := &j.Ops[step.jIdx]
		// WAL intent: persist InFlight=true BEFORE mutating disk so a crash between
		// executeOp and post-op SaveJournal is deterministically reconciled on rollback.
		jop.InFlight = true
		if err := SaveJournal(paths.StateDir, j); err != nil {
			_, rbErr := rollbackLocked(paths, txID, true)
			return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("persist WAL intent step %d: %v (rollback: %v)", step.jIdx, err, rbErr), nil)
		}
		if err := executeOp(paths.Home, recFile, recoveryDir, txID, step.planOp, jop); err != nil {
			// Automatically roll back completed prefix (including any partial in-flight step) on apply error!
			_, rbErr := rollbackLocked(paths, txID, true)
			return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("apply failed at %s: %v (rollback: %v)", jop.Destination, err, rbErr), nil)
		}
		// Fault-injection hook strictly between executeOp and post-op SaveJournal.
		if opts.BeforePostOpSave != nil {
			if hookErr := opts.BeforePostOpSave(step.jIdx, *jop); hookErr != nil {
				return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("interrupted before post-op journal flush at op %d (tx %s left pending): %v", step.jIdx, txID, hookErr), nil)
			}
		}
		// Persist post-apply identity and clear InFlight immediately after each step.
		jop.InFlight = false
		if err := SaveJournal(paths.StateDir, j); err != nil {
			_, rbErr := rollbackLocked(paths, txID, true)
			return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("persist journal step %d: %v (rollback: %v)", step.jIdx, err, rbErr), nil)
		}
		// Update staged ledger view.
		switch jop.Action {
		case ActionQuarantine:
			delete(newLedger.Entries, jop.Destination)
		case ActionCreate, ActionRelink, ActionAdopt:
			newLedger.Entries[jop.Destination] = LedgerEntry{
				Destination: jop.Destination,
				Kind:        jop.Kind,
				Release:     plan.ReleaseCommit,
				RawTarget:   jop.PostRawTarget,
				ContentSHA:  jop.PostContentSHA,
				Dev:         jop.PostDev,
				Ino:         jop.PostIno,
				Mode:        jop.PostMode,
				TxID:        txID,
			}
		}
		// Optional crash-injection hook (for crash-rollback tests!).
		if opts.AfterOp != nil {
			if hookErr := opts.AfterOp(step.jIdx, *jop); hookErr != nil {
				// Leave journal pending intentionally to test crash-restart recovery!
				return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("interrupted after op %d (tx %s left pending): %v", step.jIdx, txID, hookErr), nil)
			}
		}
	}

	// Post-apply re-read verification across all mutated destinations.
	if err := verifyAppliedOps(paths.Home, j.Ops); err != nil {
		_, rbErr := rollbackLocked(paths, txID, true)
		return ApplyResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("post-apply verification failed: %v (rollback: %v)", err, rbErr), nil)
	}

	// Atomically commit 0600 ledger, status file, journal, and receipt.
	if err := SaveLedger(paths.StateDir, newLedger); err != nil {
		_, rbErr := rollbackLocked(paths, txID, true)
		return ApplyResult{}, wrapSyncErr(runtime.ErrUnavailable, fmt.Sprintf("commit ledger failed: %v (rollback: %v)", err, rbErr), nil)
	}
	j.Status = "committed"
	if err := SaveJournal(paths.StateDir, j); err != nil {
		return ApplyResult{}, wrapSyncErr(runtime.ErrUnavailable, "mark journal committed", err)
	}
	_ = SaveReceipt(paths.StateDir, Receipt{
		TxID:              txID,
		PlanID:            plan.PlanID,
		Profile:           plan.Profile,
		InstalledRevision: newLedger.InstalledRev,
		DesiredRevision:   newLedger.DesiredRev,
		ReleaseSeq:        newLedger.InstalledSeq,
		Mutations:         plan.MutationCount,
		Quarantines:       plan.QuarantineCount,
		CommittedAt:       time.Now().UTC().Format(time.RFC3339),
	})
	_ = SaveStatusFile(paths.StateDir, StatusFile{
		Profile:           plan.Profile,
		Status:            "ok",
		InstalledRevision: newLedger.InstalledRev,
		DesiredRevision:   newLedger.DesiredRev,
		ReleaseSeq:        newLedger.InstalledSeq,
		MinReleaseSeq:     newLedger.MinReleaseSeq,
		RollbackPinSeq:    newLedger.RollbackPinSeq,
		LastTxID:          txID,
		Quarantines:       plan.QuarantineCount,
	})
	return ApplyResult{
		TxID:              txID,
		PlanID:            plan.PlanID,
		Profile:           plan.Profile,
		Status:            "applied",
		InstalledRevision: newLedger.InstalledRev,
		DesiredRevision:   newLedger.DesiredRev,
		ReleaseSeq:        newLedger.InstalledSeq,
		Mutations:         plan.MutationCount,
		Quarantines:       plan.QuarantineCount,
	}, nil
}

func executeOp(home string, recRoot *os.File, recoveryDir, txID string, planOp PlanOp, jop *JournalOp) error {
	switch jop.Action {
	case ActionCreate:
		parent, _, err := ensureSafeDir(home, jop.ParentDir, 0755)
		if err != nil {
			return err
		}
		defer parent.Close()
		var st EntryStat
		if jop.Kind == "rule_block" {
			st, err = atomicCreateFile(parent, jop.BaseName, planOp.IntendedBytes, 0600, txID, jop.Index)
		} else {
			st, err = atomicCreateSymlink(parent, jop.BaseName, jop.IntendedTarget, txID, jop.Index)
		}
		if err != nil {
			return err
		}
		jop.Applied = true
		jop.PostDev = st.Dev
		jop.PostIno = st.Ino
		jop.PostMode = st.Mode
		jop.PostRawTarget = st.RawTarget
		jop.PostContentSHA = st.ContentSHA
		return nil

	case ActionRelink, ActionAdopt:
		parent, _, err := openSafeDir(home, jop.ParentDir)
		if err != nil {
			return err
		}
		defer parent.Close()
		recName := fmt.Sprintf("displaced-%04d-%s", jop.Index, jop.BaseName)
		var st EntryStat
		if jop.Kind == "rule_block" {
			perm := fs.FileMode(jop.Preimage.Mode).Perm()
			if perm == 0 {
				perm = 0600
			}
			st, err = atomicExchangeFile(parent, jop.BaseName, planOp.IntendedBytes, perm, jop.Preimage, recRoot, recName, txID, jop.Index)
		} else {
			st, err = atomicExchangeSymlink(parent, jop.BaseName, jop.IntendedTarget, jop.Preimage, recRoot, recName, txID, jop.Index)
		}
		if err != nil {
			return err
		}
		jop.Applied = true
		jop.RecoveryPath = filepath.Join(recoveryDir, recName)
		jop.PostDev = st.Dev
		jop.PostIno = st.Ino
		jop.PostMode = st.Mode
		jop.PostRawTarget = st.RawTarget
		jop.PostContentSHA = st.ContentSHA
		return nil

	case ActionQuarantine:
		parent, _, err := openSafeDir(home, jop.ParentDir)
		if err != nil {
			return err
		}
		defer parent.Close()
		// Recheck identity without following symlink.
		cur, err := inspectEntry(parent, jop.ParentDir, jop.BaseName, false)
		if err != nil {
			return err
		}
		if !cur.Exists || !cur.IsSymlink || cur.Dev != jop.Preimage.Dev || cur.Ino != jop.Preimage.Ino || cur.RawTarget != jop.Preimage.RawTarget {
			return fmt.Errorf("quarantine entry %s drifted before move", jop.Destination)
		}
		clientSub := jop.Client
		if clientSub == "" {
			clientSub = "shared"
		}
		quarSubDir := filepath.Join(recoveryDir, "quarantine", clientSub)
		qDir, _, err := ensureSafeDir(home, quarSubDir, 0700)
		if err != nil {
			return err
		}
		defer qDir.Close()
		dstName := jop.BaseName
		if err := atomicMoveNoReplace(parent, jop.BaseName, qDir, dstName); err != nil {
			return err
		}
		jop.Applied = true
		jop.RecoveryPath = filepath.Join(quarSubDir, dstName)
		return nil

	default:
		return fmt.Errorf("unsupported action %q", jop.Action)
	}
}

func verifyAppliedOps(home string, ops []JournalOp) error {
	for _, op := range ops {
		if !op.Applied {
			continue
		}
		parent, _, err := openSafeDir(home, op.ParentDir)
		if err != nil {
			return err
		}
		cur, err := inspectEntry(parent, op.ParentDir, op.BaseName, op.Kind == "rule_block")
		parent.Close()
		if err != nil {
			return err
		}
		switch op.Action {
		case ActionQuarantine:
			if cur.Exists {
				return fmt.Errorf("quarantined entry %s still present", op.Destination)
			}
			// Confirm quarantined link exists safely in recovery with exact raw target.
			qParent, _, err := openSafeDir(home, filepath.Dir(op.RecoveryPath))
			if err != nil {
				return err
			}
			qCur, err := inspectEntry(qParent, filepath.Dir(op.RecoveryPath), filepath.Base(op.RecoveryPath), false)
			qParent.Close()
			if err != nil || !qCur.Exists || !qCur.IsSymlink || qCur.RawTarget != op.Preimage.RawTarget {
				return fmt.Errorf("quarantined copy missing or altered at %s", op.RecoveryPath)
			}
		case ActionCreate, ActionRelink, ActionAdopt:
			if !cur.Exists || cur.Dev != op.PostDev || cur.Ino != op.PostIno {
				return fmt.Errorf("post-apply identity mismatch at %s", op.Destination)
			}
			if op.Kind == "rule_block" {
				if !cur.IsRegular || cur.ContentSHA != op.PostContentSHA {
					return fmt.Errorf("post-apply rule content mismatch at %s", op.Destination)
				}
			} else {
				if !cur.IsSymlink || cur.RawTarget != op.PostRawTarget {
					return fmt.Errorf("post-apply symlink target mismatch at %s", op.Destination)
				}
			}
		}
	}
	return nil
}

// Rollback reverses a pending or committed transaction in exact reverse order,
// restoring symlinks, rule files, CLI binary link, quarantined links, ownership ledger,
// desired_revision, and rollback_pin_seq. If a third party modified a path, both versions
// are preserved and rollback stops with a conflict.
func Rollback(opts RollbackOptions) (RollbackResult, error) {
	if strings.TrimSpace(opts.TxID) == "" {
		return RollbackResult{}, wrapSyncErr(runtime.ErrUsage, "rollback requires a transaction ID", nil)
	}
	paths, err := runtime.ResolvePaths()
	if err != nil {
		return RollbackResult{}, wrapSyncErr(runtime.ErrUnavailable, "resolve paths", err)
	}
	lock, err := AcquireSyncLock(paths.StateDir)
	if err != nil {
		return RollbackResult{}, wrapSyncErr(runtime.ErrConflict, err.Error(), nil)
	}
	defer lock.Close()
	return rollbackLocked(paths, opts.TxID, false)
}

func rollbackLocked(paths runtime.Paths, txID string, fromFailedApply bool) (RollbackResult, error) {
	j, err := LoadJournal(paths.StateDir, txID)
	if err != nil {
		return RollbackResult{}, wrapSyncErr(runtime.ErrNotFound, fmt.Sprintf("load transaction %s", txID), err)
	}
	if j.Status == "rolled_back" {
		return RollbackResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("transaction %s was already rolled back", txID), nil)
	}
	wasCommitted := j.Status == "committed"

	undoTrash := filepath.Join(j.RecoveryDir, "undo-trash")
	_ = os.MkdirAll(undoTrash, 0700)
	trashDir, _, err := openSafeDir(paths.Home, undoTrash)
	if err != nil {
		return RollbackResult{}, wrapSyncErr(runtime.ErrConflict, "open undo recovery dir", err)
	}
	defer trashDir.Close()

	restored := 0
	for i := len(j.Ops) - 1; i >= 0; i-- {
		op := &j.Ops[i]
		if op.Applied {
			cleanupStrayTemp(paths.Home, txID, op)
			if err := undoOp(paths.Home, trashDir, txID, op); err != nil {
				return RollbackResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("rollback conflict at %s (preserving both versions): %v", op.Destination, err), nil)
			}
			op.Applied = false
			op.InFlight = false
			restored++
			_ = SaveJournal(paths.StateDir, j)
			continue
		}
		if op.InFlight || opHasMutationEvidence(paths.Home, txID, op) {
			undone, err := reconcileInFlightOp(paths.Home, trashDir, txID, op)
			if err != nil {
				return RollbackResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("crash-recovery conflict at %s (preserving both versions): %v", op.Destination, err), nil)
			}
			op.Applied = false
			op.InFlight = false
			if undone {
				restored++
			}
			_ = SaveJournal(paths.StateDir, j)
			continue
		}
		cleanupStrayTemp(paths.Home, txID, op)
	}

	// Restore previous ledger, desired_revision, and set rollback_pin_seq when rolling back a committed release.
	restoredLedger := cloneLedger(j.PrevLedger)
	if restoredLedger.Entries == nil {
		restoredLedger.Entries = make(map[string]LedgerEntry)
	}
	if wasCommitted && !fromFailedApply && j.NextReleaseSeq > 0 {
		if j.NextReleaseSeq > restoredLedger.RollbackPinSeq {
			restoredLedger.RollbackPinSeq = j.NextReleaseSeq
		}
	}
	if err := SaveLedger(paths.StateDir, restoredLedger); err != nil {
		return RollbackResult{}, wrapSyncErr(runtime.ErrUnavailable, "restore ledger on rollback", err)
	}
	j.Status = "rolled_back"
	if err := SaveJournal(paths.StateDir, j); err != nil {
		return RollbackResult{}, wrapSyncErr(runtime.ErrUnavailable, "mark journal rolled_back", err)
	}
	_ = SaveStatusFile(paths.StateDir, StatusFile{
		Profile:           restoredLedger.Profile,
		Status:            "rolled_back",
		InstalledRevision: restoredLedger.InstalledRev,
		DesiredRevision:   restoredLedger.DesiredRev,
		ReleaseSeq:        restoredLedger.InstalledSeq,
		MinReleaseSeq:     restoredLedger.MinReleaseSeq,
		RollbackPinSeq:    restoredLedger.RollbackPinSeq,
		LastTxID:          txID,
	})
	return RollbackResult{
		TxID:              txID,
		Status:            "rolled_back",
		RestoredOps:       restored,
		InstalledRevision: restoredLedger.InstalledRev,
		DesiredRevision:   restoredLedger.DesiredRev,
		RollbackPinSeq:    restoredLedger.RollbackPinSeq,
	}, nil
}

func undoOp(home string, trashDir *os.File, txID string, op *JournalOp) error {
	parent, _, err := openSafeDir(home, op.ParentDir)
	if err != nil {
		return err
	}
	defer parent.Close()
	cur, err := inspectEntry(parent, op.ParentDir, op.BaseName, op.Kind == "rule_block")
	if err != nil {
		return err
	}

	switch op.Action {
	case ActionCreate:
		if !cur.Exists {
			return nil
		}
		// Only remove if current identity still matches this transaction!
		if cur.Dev != op.PostDev || cur.Ino != op.PostIno {
			return errors.New("destination was replaced by a third party")
		}
		if op.Kind == "rule_block" {
			if !cur.IsRegular || cur.ContentSHA != op.PostContentSHA {
				return errors.New("created rule file was modified by a third party")
			}
		} else {
			if !cur.IsSymlink || cur.RawTarget != op.PostRawTarget {
				return errors.New("created symlink was modified by a third party")
			}
		}
		// Move created entry into undo-trash atomically (never blind unlink).
		trashName := fmt.Sprintf("undone-%04d-%s", op.Index, op.BaseName)
		return atomicMoveNoReplace(parent, op.BaseName, trashDir, trashName)

	case ActionRelink, ActionAdopt:
		if !cur.Exists || cur.Dev != op.PostDev || cur.Ino != op.PostIno {
			return errors.New("destination changed since transaction; preserving both copies")
		}
		if op.Kind == "rule_block" {
			if !cur.IsRegular || cur.ContentSHA != op.PostContentSHA {
				return errors.New("rule file modified since transaction; preserving both copies")
			}
		} else {
			if !cur.IsSymlink || cur.RawTarget != op.PostRawTarget {
				return errors.New("symlink target modified since transaction; preserving both copies")
			}
		}
		// Move saved displaced preimage from recovery back into parent temp slot, then RENAME_EXCHANGE!
		recParent, _, err := openSafeDir(home, filepath.Dir(op.RecoveryPath))
		if err != nil {
			return fmt.Errorf("open recovery parent: %w", err)
		}
		defer recParent.Close()
		tmpName := fmt.Sprintf(".catalog-undo-%s-%d", txID, op.Index)
		if err := atomicMoveNoReplace(recParent, filepath.Base(op.RecoveryPath), parent, tmpName); err != nil {
			return fmt.Errorf("stage preimage from recovery: %w", err)
		}
		pfd := int(parent.Fd())
		if err := unix.Renameat2(pfd, tmpName, pfd, op.BaseName, unix.RENAME_EXCHANGE); err != nil {
			_ = atomicMoveNoReplace(parent, tmpName, recParent, filepath.Base(op.RecoveryPath))
			return err
		}
		// Move undone new entry out of parent into undo-trash.
		trashName := fmt.Sprintf("undone-%04d-%s", op.Index, op.BaseName)
		if err := atomicMoveNoReplace(parent, tmpName, trashDir, trashName); err != nil {
			return err
		}
		return parent.Sync()

	case ActionQuarantine:
		if cur.Exists {
			return errors.New("third party created an entry at quarantined path")
		}
		recParent, _, err := openSafeDir(home, filepath.Dir(op.RecoveryPath))
		if err != nil {
			return fmt.Errorf("open quarantine dir: %w", err)
		}
		defer recParent.Close()
		qCur, err := inspectEntry(recParent, filepath.Dir(op.RecoveryPath), filepath.Base(op.RecoveryPath), false)
		if err != nil || !qCur.Exists || !qCur.IsSymlink || qCur.RawTarget != op.Preimage.RawTarget {
			return errors.New("quarantined symlink missing or modified in recovery")
		}
		return atomicMoveNoReplace(recParent, filepath.Base(op.RecoveryPath), parent, op.BaseName)

	default:
		return fmt.Errorf("cannot undo unknown action %q", op.Action)
	}
}

func matchesPreimage(st EntryStat, pre Preimage, isRuleBlock bool) bool {
	if !st.Exists || st.Dev != pre.Dev || st.Ino != pre.Ino {
		return false
	}
	if isRuleBlock {
		return st.IsRegular && st.ContentSHA == pre.ContentSHA
	}
	return st.IsSymlink && st.RawTarget == pre.RawTarget
}

func matchesIntended(st EntryStat, op *JournalOp) bool {
	if !st.Exists {
		return false
	}
	if op.Kind == "rule_block" {
		return st.IsRegular && st.ContentSHA == op.IntendedSHA
	}
	return st.IsSymlink && st.RawTarget == op.IntendedTarget
}

// cleanupStrayTemp removes a leftover .catalog-sync-<tx>-<idx> temp sibling ONLY when
// it does NOT hold the displaced preimage.
func cleanupStrayTemp(home, txID string, op *JournalOp) {
	pDir, _, err := openSafeDir(home, op.ParentDir)
	if err != nil {
		return
	}
	defer pDir.Close()
	tmpName := fmt.Sprintf(".catalog-sync-%s-%d", txID, op.Index)
	tmpSt, err := inspectEntry(pDir, op.ParentDir, tmpName, op.Kind == "rule_block")
	if err != nil || !tmpSt.Exists {
		return
	}
	if op.Preimage.Exists && matchesPreimage(tmpSt, op.Preimage, op.Kind == "rule_block") {
		// Never delete a temp slot holding a displaced preimage!
		return
	}
	_ = unix.Unlinkat(int(pDir.Fd()), tmpName, 0)
}

// opHasMutationEvidence detects whether a nominally unapplied op left recovery/destination
// evidence of a completed or partial mutation.
func opHasMutationEvidence(home, txID string, op *JournalOp) bool {
	if op.RecoveryPath != "" {
		if _, err := os.Lstat(op.RecoveryPath); err == nil {
			return true
		}
	}
	pDir, _, err := openSafeDir(home, op.ParentDir)
	if err != nil {
		return false
	}
	defer pDir.Close()
	tmpName := fmt.Sprintf(".catalog-sync-%s-%d", txID, op.Index)
	if tmpSt, err := inspectEntry(pDir, op.ParentDir, tmpName, op.Kind == "rule_block"); err == nil && tmpSt.Exists {
		if op.Preimage.Exists && matchesPreimage(tmpSt, op.Preimage, op.Kind == "rule_block") {
			return true
		}
	}
	cur, err := inspectEntry(pDir, op.ParentDir, op.BaseName, op.Kind == "rule_block")
	if err != nil {
		return false
	}
	switch op.Action {
	case ActionCreate:
		return cur.Exists && matchesIntended(cur, op)
	case ActionRelink, ActionAdopt:
		return cur.Exists && !matchesPreimage(cur, op.Preimage, op.Kind == "rule_block") && matchesIntended(cur, op)
	case ActionQuarantine:
		return !cur.Exists
	}
	return false
}

// reconcileInFlightOp reconciles an operation that crashed before post-op SaveJournal
// (either before mutation, between RENAME_EXCHANGE and recovery move, or after executeOp)
// cleanly back to its exact preimage.
func reconcileInFlightOp(home string, trashDir *os.File, txID string, op *JournalOp) (bool, error) {
	isRule := op.Kind == "rule_block"
	parent, _, err := openSafeDir(home, op.ParentDir)
	if err != nil {
		if op.Action == ActionCreate && (errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOENT)) {
			return false, nil
		}
		return false, err
	}
	defer parent.Close()

	cur, err := inspectEntry(parent, op.ParentDir, op.BaseName, isRule)
	if err != nil {
		return false, err
	}
	tmpName := fmt.Sprintf(".catalog-sync-%s-%d", txID, op.Index)
	tmpSt, _ := inspectEntry(parent, op.ParentDir, tmpName, isRule)

	switch op.Action {
	case ActionCreate:
		if tmpSt.Exists {
			_ = unix.Unlinkat(int(parent.Fd()), tmpName, 0)
		}
		if !cur.Exists {
			return false, nil
		}
		if !matchesIntended(cur, op) {
			return false, errors.New("destination holds unrecognized third-party entry during create recovery")
		}
		trashName := fmt.Sprintf("undone-%04d-%s", op.Index, op.BaseName)
		if err := atomicMoveNoReplace(parent, op.BaseName, trashDir, trashName); err != nil {
			return false, err
		}
		return true, nil

	case ActionRelink, ActionAdopt:
		// Subcase 1: crash happened before RENAME_EXCHANGE (destination still equals exact preimage).
		if matchesPreimage(cur, op.Preimage, isRule) {
			if tmpSt.Exists && !matchesPreimage(tmpSt, op.Preimage, isRule) {
				_ = unix.Unlinkat(int(parent.Fd()), tmpName, 0)
			}
			return false, nil
		}
		// Subcase 2: crash happened strictly between RENAME_EXCHANGE and move to RecoveryPath
		// (preimage sits at tmpName, our intended entry sits at op.BaseName).
		if tmpSt.Exists && matchesPreimage(tmpSt, op.Preimage, isRule) {
			if !matchesIntended(cur, op) {
				return false, errors.New("destination modified by third party after exchange; preserving both copies")
			}
			pfd := int(parent.Fd())
			if err := unix.Renameat2(pfd, tmpName, pfd, op.BaseName, unix.RENAME_EXCHANGE); err != nil {
				return false, err
			}
			trashName := fmt.Sprintf("undone-%04d-%s", op.Index, op.BaseName)
			if err := atomicMoveNoReplace(parent, tmpName, trashDir, trashName); err != nil {
				return false, err
			}
			return true, parent.Sync()
		}
		// Subcase 3: crash happened strictly between executeOp (displaced moved to RecoveryPath) and post-op SaveJournal.
		if op.RecoveryPath != "" {
			if recParent, _, rerr := openSafeDir(home, filepath.Dir(op.RecoveryPath)); rerr == nil {
				recSt, ierr := inspectEntry(recParent, filepath.Dir(op.RecoveryPath), filepath.Base(op.RecoveryPath), isRule)
				recParent.Close()
				if ierr == nil && matchesPreimage(recSt, op.Preimage, isRule) {
					if !matchesIntended(cur, op) {
						return false, errors.New("destination modified by third party after exchange; preserving both copies")
					}
					if tmpSt.Exists && !matchesPreimage(tmpSt, op.Preimage, isRule) {
						_ = unix.Unlinkat(int(parent.Fd()), tmpName, 0)
					}
					op.PostDev = cur.Dev
					op.PostIno = cur.Ino
					op.PostMode = cur.Mode
					op.PostRawTarget = cur.RawTarget
					op.PostContentSHA = cur.ContentSHA
					if err := undoOp(home, trashDir, txID, op); err != nil {
						return false, err
					}
					return true, nil
				}
			}
		}
		return false, errors.New("in-flight relink/adopt state does not match preimage or recovery; preserving both copies")

	case ActionQuarantine:
		// Subcase 1: crash happened before quarantine Renameat2.
		if matchesPreimage(cur, op.Preimage, false) {
			return false, nil
		}
		// Subcase 2: crash happened strictly between quarantine Renameat2 and post-op SaveJournal.
		if !cur.Exists && op.RecoveryPath != "" {
			if recParent, _, rerr := openSafeDir(home, filepath.Dir(op.RecoveryPath)); rerr == nil {
				qSt, ierr := inspectEntry(recParent, filepath.Dir(op.RecoveryPath), filepath.Base(op.RecoveryPath), false)
				recParent.Close()
				if ierr == nil && matchesPreimage(qSt, op.Preimage, false) {
					if err := undoOp(home, trashDir, txID, op); err != nil {
						return false, err
					}
					return true, nil
				}
			}
		}
		return false, errors.New("in-flight quarantine state does not match preimage or recovery; preserving both copies")

	default:
		return false, fmt.Errorf("cannot reconcile unknown action %q", op.Action)
	}
}

// Verify checks live symlink/rule/CLI/ledger state without mutating disk.
func Verify(opts VerifyOptions) (VerifyResult, error) {
	paths, err := runtime.ResolvePaths()
	if err != nil {
		return VerifyResult{}, wrapSyncErr(runtime.ErrUnavailable, "resolve paths", err)
	}
	pendingTx, err := FindPendingJournal(paths.StateDir)
	if err != nil {
		return VerifyResult{OK: false, PendingTxID: pendingTx, Issues: []string{err.Error()}}, nil
	}
	res := VerifyResult{OK: true, PendingTxID: pendingTx, Issues: []string{}}
	if pendingTx != "" {
		res.OK = false
		res.Issues = append(res.Issues, "unresolved pending transaction: "+pendingTx)
	}

	releaseDir := opts.ReleaseDir
	releaseCommit := ""
	if releaseDir == "" {
		if l, ok, lerr := LoadLedger(paths.StateDir, opts.Profile); lerr == nil && ok && l.InstalledRev != "" {
			cand := filepath.Join(paths.Releases, l.InstalledRev)
			if info, err := os.Lstat(cand); err == nil && info.IsDir() {
				releaseDir = cand
				releaseCommit = l.InstalledRev
			}
		}
	}

	plan, err := BuildPlan(PlanOptions{
		Profile:          opts.Profile,
		HostsPath:        opts.HostsPath,
		ReleaseDir:       releaseDir,
		ReleaseCommit:    releaseCommit,
		CLIBinPath:       opts.CLIBinPath,
		Offline:          true,
		SkipPendingCheck: true,
	})
	if err != nil {
		return VerifyResult{}, err
	}
	res.Profile = plan.Profile
	ledger, _, err := LoadLedger(paths.StateDir, plan.Profile)
	if err != nil {
		res.OK = false
		res.Issues = append(res.Issues, "ledger error: "+err.Error())
	} else {
		res.InstalledRevision = ledger.InstalledRev
		res.DesiredRevision = ledger.DesiredRev
	}
	for _, op := range plan.Operations {
		if op.Action != ActionKeep && op.Action != ActionSkip {
			res.OK = false
			res.Issues = append(res.Issues, fmt.Sprintf("%s %s: %s", op.Action, op.Destination, op.Reason))
		}
	}
	return res, nil
}

// AutoUpdate verifies the signed out-of-tree release descriptor (Ed25519 + monotonic release_seq),
// checks rollback_pin_seq, stages & verifies commit/tree/lint/binary SHA-256, and applies ONLY
// when the plan has 0 conflicts and 0 quarantines.
func AutoUpdate(opts AutoUpdateOptions) (AutoUpdateResult, error) {
	paths, err := runtime.ResolvePaths()
	if err != nil {
		return AutoUpdateResult{}, wrapSyncErr(runtime.ErrUnavailable, "resolve paths", err)
	}
	lock, err := AcquireSyncLock(paths.StateDir)
	if err != nil {
		return AutoUpdateResult{}, wrapSyncErr(runtime.ErrConflict, err.Error(), nil)
	}
	defer lock.Close()

	if pendingTx, err := FindPendingJournal(paths.StateDir); err != nil {
		return AutoUpdateResult{}, wrapSyncErr(runtime.ErrConflict, "check pending journal", err)
	} else if pendingTx != "" {
		return AutoUpdateResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("unresolved pending transaction %s; rollback required before auto-update", pendingTx), nil)
	}

	cfg, err := runtime.LoadHosts(opts.HostsPath)
	if err != nil {
		return AutoUpdateResult{}, err
	}
	profileName, profile, err := cfg.ResolveProfile(opts.Profile)
	if err != nil {
		return AutoUpdateResult{}, err
	}
	if profile.ReleaseDescriptorPath == "" {
		return AutoUpdateResult{}, wrapSyncErr(runtime.ErrUsage, "profile requires release_descriptor_path for --auto-update", nil)
	}
	pubPath := profile.TrustedPubkeyPath
	if err := runtime.ValidateTrustedPubkeyOutsideCatalog(profile.CatalogPath, pubPath); err != nil {
		return AutoUpdateResult{}, wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("untrusted release public key configuration: %v", err), nil)
	}
	if err := runtime.ValidateTrustedPubkeyOutsideCatalog(paths.Releases, pubPath); err != nil {
		return AutoUpdateResult{}, wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("release public key must reside outside staged releases: %v", err), nil)
	}

	// 1. Verify Ed25519 signature on out-of-tree release descriptor.
	desc, err := LoadAndVerifyDescriptor(profile.ReleaseDescriptorPath, pubPath)
	if err != nil {
		return AutoUpdateResult{}, wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("release descriptor verification failed: %v", err), nil)
	}

	// 2. Enforce monotonic anti-rollback release_seq and rollback_pin_seq!
	ledger, _, err := LoadLedger(paths.StateDir, profileName)
	if err != nil {
		return AutoUpdateResult{}, wrapSyncErr(runtime.ErrIntegrity, "load ledger", err)
	}
	if desc.ReleaseSeq < ledger.MinReleaseSeq {
		return AutoUpdateResult{}, wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("stale release_seq %d < min_release_seq %d", desc.ReleaseSeq, ledger.MinReleaseSeq), nil)
	}
	if ledger.RollbackPinSeq > 0 && desc.ReleaseSeq <= ledger.RollbackPinSeq {
		_ = SaveStatusFile(paths.StateDir, StatusFile{
			Profile:           profileName,
			Status:            "pinned_by_rollback",
			InstalledRevision: ledger.InstalledRev,
			DesiredRevision:   ledger.DesiredRev,
			ReleaseSeq:        ledger.InstalledSeq,
			MinReleaseSeq:     ledger.MinReleaseSeq,
			RollbackPinSeq:    ledger.RollbackPinSeq,
			LastTxID:          ledger.LastTxID,
		})
		return AutoUpdateResult{
			Status:            "pinned_by_rollback",
			ReleaseSeq:        desc.ReleaseSeq,
			InstalledRevision: ledger.InstalledRev,
			DesiredRevision:   ledger.DesiredRev,
			RollbackPinSeq:    ledger.RollbackPinSeq,
		}, nil
	}

	// 3. Locate or stage immutable release directory for desc.Commit and verify tree/manifest/binary.
	releaseDir, cliBinPath, err := resolveAndVerifySignedRelease(paths, profile, desc, opts)
	if err != nil {
		return AutoUpdateResult{}, err
	}

	// 4. Plan and strictly gate: 0 conflicts AND 0 quarantines!
	planOpts := PlanOptions{
		Profile:          profileName,
		HostsPath:        opts.HostsPath,
		ReleaseDir:       releaseDir,
		ReleaseCommit:    desc.Commit,
		CLIBinPath:       cliBinPath,
		ExpectedCLISHA:   desc.BinarySHA256,
		ReleaseSeq:       desc.ReleaseSeq,
		Offline:          true,
		LintOptions:      opts.LintOptions,
		SkipPendingCheck: true,
	}
	plan, err := BuildPlan(planOpts)
	if err != nil {
		return AutoUpdateResult{}, err
	}
	if plan.ConflictCount > 0 || plan.QuarantineCount > 0 {
		_ = SaveStatusFile(paths.StateDir, StatusFile{
			Profile:           profileName,
			Status:            "conflict",
			InstalledRevision: ledger.InstalledRev,
			DesiredRevision:   ledger.DesiredRev,
			ReleaseSeq:        ledger.InstalledSeq,
			MinReleaseSeq:     ledger.MinReleaseSeq,
			RollbackPinSeq:    ledger.RollbackPinSeq,
			LastTxID:          ledger.LastTxID,
			Conflicts:         plan.ConflictCount,
			Quarantines:       plan.QuarantineCount,
		})
		return AutoUpdateResult{}, wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("auto-update blocked: %d conflict(s), %d quarantine(s) (both must be 0)", plan.ConflictCount, plan.QuarantineCount), nil)
	}

	// 5. Apply transactionally (forbid quarantine, clear rollback pin since desc.ReleaseSeq > RollbackPinSeq).
	applyRes, err := applyLocked(paths, ApplyOptions{
		PlanOptions:      planOpts,
		PlanID:           plan.PlanID,
		ForbidQuarantine: true,
		ClearRollbackPin: true,
		AfterOp:          opts.AfterOp,
	})
	if err != nil {
		return AutoUpdateResult{}, err
	}
	status := "updated"
	if applyRes.Status == "noop" {
		status = "noop"
	}
	return AutoUpdateResult{
		Status:            status,
		TxID:              applyRes.TxID,
		PlanID:            applyRes.PlanID,
		ReleaseSeq:        desc.ReleaseSeq,
		InstalledRevision: applyRes.InstalledRevision,
		DesiredRevision:   applyRes.DesiredRevision,
	}, nil
}

func resolveAndVerifySignedRelease(paths runtime.Paths, profile runtime.HostProfile, desc ReleaseDescriptor, opts AutoUpdateOptions) (string, string, error) {
	stagedDir := filepath.Join(paths.Releases, desc.Commit)
	stagedBin := filepath.Join(stagedDir, "bin", "catalog")

	if info, err := os.Lstat(stagedDir); err != nil || !info.IsDir() {
		// Stage from local Git mirror/checkout if it matches desc.Commit and desc.Tree cleanly.
		if _, gerr := os.Lstat(filepath.Join(profile.CatalogPath, ".git")); gerr == nil {
			head, err := runGit(profile.CatalogPath, "rev-parse", "--verify", "HEAD^{commit}")
			if err != nil || head != desc.Commit {
				return "", "", wrapSyncErr(runtime.ErrConflict, fmt.Sprintf("local mirror commit %q != descriptor commit %s", head, desc.Commit), err)
			}
			headTree, err := runGit(profile.CatalogPath, "rev-parse", "--verify", "HEAD^{tree}")
			if err != nil || headTree != desc.Tree {
				return "", "", wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("local mirror tree %q != descriptor tree %s", headTree, desc.Tree), err)
			}
			dirty, err := runGit(profile.CatalogPath, "status", "--porcelain")
			if err != nil || dirty != "" {
				return "", "", wrapSyncErr(runtime.ErrConflict, "refusing to stage from dirty local mirror", err)
			}
		}
		srcBin := opts.CLIBinPath
		if srcBin == "" {
			srcBin = filepath.Join(profile.CatalogPath, "bin", "catalog")
		}
		if err := stageReleaseSnapshot(profile.CatalogPath, srcBin, desc.BinarySHA256, stagedDir); err != nil {
			return "", "", wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("stage signed release: %v", err), nil)
		}
	}

	// Independently verify the staged release tree, manifest SHA-256, tree OID, and binary SHA-256!
	rfd, err := schema.OpenDir(stagedDir)
	if err != nil {
		return "", "", wrapSyncErr(runtime.ErrIntegrity, "open staged release", err)
	}
	tree, err := schema.Snapshot(rfd)
	rfd.Close()
	if err != nil {
		return "", "", wrapSyncErr(runtime.ErrIntegrity, "snapshot staged release", err)
	}
	// Strip bin/catalog from tree OID and lint checks (staged release adds bin/catalog outside catalog tree).
	catalogOnly := make(schema.Tree, len(tree))
	for k, v := range tree {
		if k == "bin" || strings.HasPrefix(k, "bin/") {
			continue
		}
		catalogOnly[k] = v
	}
	gotTree := runtime.GitTreeOID(catalogOnly, len(desc.Tree) == 64)
	if gotTree != desc.Tree {
		return "", "", wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("staged release tree OID mismatch: got %s, want %s", gotTree, desc.Tree), nil)
	}
	lintOpts := opts.LintOptions
	if !lintOpts.AllowLegacyV1 && !lintOpts.AllowLegacyLibraryV1 && !catalogOnly.Has("active/catalog-router/catalog.json") {
		lintOpts.AllowLegacyV1 = true
	}
	rep := lint.Check(catalogOnly, lintOpts)
	if err := rep.Err(); err != nil {
		return "", "", wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("staged release lint failed: %v", err), nil)
	}
	gotManifestSHA, err := index.Revision(rep.Records)
	if err != nil || gotManifestSHA != desc.ManifestSHA256 {
		return "", "", wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("staged release manifest_sha256 mismatch: got %s, want %s", gotManifestSHA, desc.ManifestSHA256), err)
	}
	gotBinSHA, binInfo, err := runtime.FileSHA256(stagedBin)
	if err != nil || binInfo.Mode().Perm()&0111 == 0 || gotBinSHA != desc.BinarySHA256 {
		return "", "", wrapSyncErr(runtime.ErrIntegrity, fmt.Sprintf("staged release binary_sha256 mismatch: got %s, want %s", gotBinSHA, desc.BinarySHA256), err)
	}
	return stagedDir, stagedBin, nil
}

func newTxID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("tx-%s-%s", time.Now().UTC().Format("20060102-150405"), hex.EncodeToString(b[:]))
}

func wrapSyncErr(kind runtime.ErrorKind, msg string, err error) error {
	return &runtime.Error{Kind: kind, Status: string(kind), Message: msg, Err: err}
}
