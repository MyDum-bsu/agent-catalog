// Package doctor performs read-only diagnostics for agent-catalog: installed vs desired
// revisions, startup token budget, router digest, collisions, stale links, package runtime
// readiness, and the full 21-cell (3 hosts x 7 harnesses) discovery/pre-provisioning matrix.
package doctor

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/MyDum-bsu/agent-catalog/internal/index"
	"github.com/MyDum-bsu/agent-catalog/internal/lint"
	"github.com/MyDum-bsu/agent-catalog/internal/runtime"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	catsync "github.com/MyDum-bsu/agent-catalog/internal/sync"
)

const StartupTokenBudget = 400

// Options configures catalog doctor inspection.
type Options struct {
	CatalogRoot string
	Profile     string
	HostsPath   string
	LintOptions lint.Options
}

// Collision reports a path conflict, shadowing duplicate, symlink loop, or rule marker error.
type Collision struct {
	Client string `json:"client,omitempty"`
	Path   string `json:"path"`
	Kind   string `json:"kind"` // "shadow" | "non_symlink" | "loop" | "rule_conflict" | "foreign_link"
	Detail string `json:"detail"`
}

// StaleLink reports a read-only observed dangling symlink under a skill root.
type StaleLink struct {
	Client    string `json:"client"`
	Path      string `json:"path"`
	RawTarget string `json:"raw_target"`
	Owned     bool   `json:"owned"`
}

// EnvReadiness reports runtime readiness for one package in the catalog.
type EnvReadiness struct {
	ID          string   `json:"id"`
	Cluster     string   `json:"cluster"`
	RuntimeKind string   `json:"runtime_kind"`
	Readiness   string   `json:"readiness"`
	Hosts       []string `json:"hosts"`
}

// MatrixCell represents one of the 21 host x client cells.
type MatrixCell struct {
	Host            string   `json:"host"`
	Client          string   `json:"client"`
	Status          string   `json:"status"` // "live_verified" | "pre_provisioned" | "not_installed" | "blocked"
	SkillRoot       string   `json:"skill_root"`
	RuleFile        string   `json:"rule_file"`
	ActiveIDs       []string `json:"active_ids"`
	DuplicateCount  int      `json:"duplicate_count"`
	RuleProvisioned bool     `json:"rule_provisioned"`
	InstalledBuild  string   `json:"installed_build,omitempty"`
	Reason          string   `json:"reason,omitempty"`
}

// Report is the complete machine-readable doctor report.
type Report struct {
	Schema            int            `json:"schema"`
	HostRole          string         `json:"host_role"`
	Profile           string         `json:"profile"`
	CatalogRoot       string         `json:"catalog_root"`
	InstalledRevision string         `json:"installed_revision"`
	DesiredRevision   string         `json:"desired_revision"`
	ReleaseSeq        uint64         `json:"release_seq"`
	RollbackPinSeq    uint64         `json:"rollback_pin_seq,omitempty"`
	PendingTxID       string         `json:"pending_tx_id,omitempty"`
	RouterDigest      string         `json:"router_digest"`
	StartupTokens     int            `json:"startup_tokens"`
	StartupBudget     int            `json:"startup_budget"`
	BudgetOK          bool           `json:"budget_ok"`
	LintErrors        []string       `json:"lint_errors"`
	PathCollisions    []Collision    `json:"path_collisions"`
	StaleLinks        []StaleLink    `json:"stale_links"`
	Environments      []EnvReadiness `json:"environments"`
	Matrix            []MatrixCell   `json:"matrix"`
	Healthy           bool           `json:"healthy"`
}

// Check runs all read-only catalog diagnostics without mutating disk.
func Check(tree schema.Tree, opts Options) (Report, error) {
	paths, err := runtime.ResolvePaths()
	if err != nil {
		return Report{}, err
	}

	// Strip bin/ if inspecting a staged release directory.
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
	catalogRev, err := index.Revision(lintRep.Records)
	if err != nil {
		return Report{}, err
	}

	// Compute router digest over catalog-router SKILL.md + rendered map block.
	mapBlock, mapErr := catsync.RenderCatalogMap(catalogTree, lintRep.Records)
	h := sha256.New()
	h.Write(catalogTree["active/catalog-router/SKILL.md"].Data)
	h.Write([]byte("\x00"))
	h.Write([]byte(mapBlock))
	routerDigest := hex.EncodeToString(h.Sum(nil))

	// Load optional hosts.json and select current host role/profile.
	var cfg runtime.HostsConfig
	hasCfg := false
	if loaded, loadErr := runtime.LoadHosts(opts.HostsPath); loadErr == nil {
		cfg = loaded
		hasCfg = true
	} else if opts.HostsPath != "" {
		return Report{}, loadErr
	}

	profileName := strings.TrimSpace(opts.Profile)
	role := profileName
	if role == "" {
		role = runtime.HostRole()
	}
	var currentProf runtime.HostProfile
	hasCurrentProf := false
	if hasCfg {
		if profileName != "" {
			if p, ok := cfg.Profiles[profileName]; ok {
				currentProf = p
				role = p.Role
				hasCurrentProf = true
			} else {
				return Report{}, &runtime.Error{Kind: runtime.ErrUsage, Status: "unknown-profile", Message: fmt.Sprintf("unknown host profile %q", profileName)}
			}
		} else if role != "" {
			if p, ok := cfg.Profiles[role]; ok {
				currentProf = p
				profileName = role
				role = p.Role
				hasCurrentProf = true
			}
		}
	}
	if role == "" {
		role = "worker"
	}
	if profileName == "" {
		profileName = role
	}

	// Read ownership ledger and pending journal state.
	ledger, hasLedger, ledgerErr := catsync.LoadLedger(paths.StateDir, profileName)
	pendingTx, pendingErr := catsync.FindPendingJournal(paths.StateDir)

	installedRev := ""
	desiredRev := catalogRev
	var releaseSeq, rollbackPinSeq uint64
	if hasLedger && ledgerErr == nil {
		installedRev = ledger.InstalledRev
		if ledger.DesiredRev != "" {
			desiredRev = ledger.DesiredRev
		}
		releaseSeq = ledger.InstalledSeq
		rollbackPinSeq = ledger.RollbackPinSeq
	}
	if hasCurrentProf && currentProf.ExpectedCommit != "" && desiredRev == catalogRev {
		desiredRev = currentProf.ExpectedCommit
	}
	if hasCurrentProf && currentProf.ReleaseDescriptorPath != "" {
		pubPath := currentProf.TrustedPubkeyPath
		if err := runtime.ValidateTrustedPubkeyOutsideCatalog(currentProf.CatalogPath, pubPath); err == nil {
			if desc, derr := catsync.LoadAndVerifyDescriptor(currentProf.ReleaseDescriptorPath, pubPath); derr == nil {
				desiredRev = desc.Commit
				if releaseSeq == 0 {
					releaseSeq = desc.ReleaseSeq
				}
			}
		}
	}

	// Collect active IDs.
	var activeIDs []string
	for _, name := range catalogTree.Names() {
		if path.Dir(name) == "active" && catalogTree[name].Mode.IsDir() {
			activeIDs = append(activeIDs, path.Base(name))
		}
	}
	slices.Sort(activeIDs)

	// Environment readiness per package.
	envs := make([]EnvReadiness, 0)
	for _, rec := range lintRep.Records {
		if rec.Schema == 0 {
			continue
		}
		_, ready := runtime.FindReadiness(rec, opts.CatalogRoot, role, opts.HostsPath)
		hosts := slices.Clone(rec.Runtime.Hosts)
		if hosts == nil {
			hosts = []string{}
		}
		envs = append(envs, EnvReadiness{
			ID:          rec.ID,
			Cluster:     rec.Cluster,
			RuntimeKind: rec.Runtime.Kind,
			Readiness:   ready,
			Hosts:       hosts,
		})
	}
	slices.SortFunc(envs, func(a, b EnvReadiness) int { return strings.Compare(a.ID, b.ID) })

	// Inspect local host clients, collisions, and stale links; build full 21-cell matrix.
	collisions := make([]Collision, 0)
	staleLinks := make([]StaleLink, 0)
	seenStale := make(map[string]bool)
	seenCollision := make(map[string]bool)
	addCollision := func(c Collision) {
		key := c.Client + "\x00" + c.Path + "\x00" + c.Kind
		if !seenCollision[key] {
			seenCollision[key] = true
			collisions = append(collisions, c)
		}
	}
	addStale := func(s StaleLink) {
		key := s.Path
		if !seenStale[key] {
			seenStale[key] = true
			staleLinks = append(staleLinks, s)
		}
	}

	if ledgerErr != nil {
		addCollision(Collision{Path: catsync.LedgerPath(paths.StateDir), Kind: "rule_conflict", Detail: ledgerErr.Error()})
	}
	if pendingErr != nil {
		addCollision(Collision{Path: filepath.Join(paths.StateDir, "transactions"), Kind: "rule_conflict", Detail: pendingErr.Error()})
	}

	// Pre-check shared ~/.agents/RULES.md state once.
	sharedRules := filepath.Join(paths.Home, ".agents", "RULES.md")
	sharedRuleOK, sharedRuleConflict := checkRuleFileContent(sharedRules, mapBlock, mapErr == nil)
	if sharedRuleConflict != "" {
		addCollision(Collision{Path: sharedRules, Kind: "rule_conflict", Detail: sharedRuleConflict})
	}

	matrix := make([]MatrixCell, 0, len(runtime.AllHosts)*len(runtime.AllClients))
	localBlocked := false

	for _, hRole := range runtime.AllHosts {
		var hProf runtime.HostProfile
		hasHProf := false
		if hasCfg {
			if p, ok := cfg.Profiles[hRole]; ok {
				hProf = p
				hasHProf = true
			} else if hRole == role && hasCurrentProf {
				hProf = currentProf
				hasHProf = true
			}
		}
		clientByName := make(map[string]runtime.ClientProfile)
		if hasHProf {
			for _, cl := range hProf.Clients {
				clientByName[cl.Client] = cl
			}
		}

		for _, clName := range runtime.AllClients {
			def := runtime.DefaultClientSpec(paths.Home, clName)
			clCfg, hasClCfg := clientByName[clName]
			skillRoot := def.SkillRoot
			ruleFile := def.RuleFile
			compatRoots := def.CompatRoots
			if hasClCfg {
				if clCfg.SkillRoot != "" {
					skillRoot = clCfg.SkillRoot
				}
				if clCfg.RuleFile != "" {
					ruleFile = clCfg.RuleFile
				}
				if len(clCfg.CompatRoots) > 0 {
					compatRoots = clCfg.CompatRoots
				}
			}

			if hRole != role {
				// Non-local host cell: report honest status from hosts.json without fabricating live local checks.
				status := "not_installed"
				reason := "remote host not inspected locally"
				if hasClCfg && clCfg.Enabled {
					if clCfg.LiveVerified {
						status = "live_verified"
						reason = "attested in hosts.json"
					} else {
						status = "pre_provisioned"
						reason = "configured in hosts.json, awaiting remote verification"
					}
				}
				matrix = append(matrix, MatrixCell{
					Host:           hRole,
					Client:         clName,
					Status:         status,
					SkillRoot:      skillRoot,
					RuleFile:       ruleFile,
					ActiveIDs:      []string{},
					InstalledBuild: clCfg.Build,
					Reason:         reason,
				})
				continue
			}

			// Local host cell inspection (strictly read-only).
			cell := inspectLocalCell(
				hRole, clName, skillRoot, ruleFile, compatRoots,
				sharedRules, sharedRuleOK, sharedRuleConflict,
				mapBlock, mapErr == nil, activeIDs, ledger, pendingTx,
				clCfg, hasClCfg, addCollision, addStale,
			)
			if cell.Status == "blocked" {
				localBlocked = true
			}
			matrix = append(matrix, cell)
		}
	}

	slices.SortFunc(collisions, func(a, b Collision) int {
		if c := strings.Compare(a.Path, b.Path); c != 0 {
			return c
		}
		return strings.Compare(a.Kind, b.Kind)
	})
	slices.SortFunc(staleLinks, func(a, b StaleLink) int {
		return strings.Compare(a.Path, b.Path)
	})

	lintErrors := lintRep.Errors
	if lintErrors == nil {
		lintErrors = []string{}
	}
	budgetOK := lintRep.Tokens <= StartupTokenBudget && len(lintErrors) == 0
	healthy := len(lintErrors) == 0 && budgetOK && pendingTx == "" && ledgerErr == nil && pendingErr == nil && len(collisions) == 0 && !localBlocked

	return Report{
		Schema:            schema.Version,
		HostRole:          role,
		Profile:           profileName,
		CatalogRoot:       opts.CatalogRoot,
		InstalledRevision: installedRev,
		DesiredRevision:   desiredRev,
		ReleaseSeq:        releaseSeq,
		RollbackPinSeq:    rollbackPinSeq,
		PendingTxID:       pendingTx,
		RouterDigest:      routerDigest,
		StartupTokens:     lintRep.Tokens,
		StartupBudget:     StartupTokenBudget,
		BudgetOK:          budgetOK,
		LintErrors:        lintErrors,
		PathCollisions:    collisions,
		StaleLinks:        staleLinks,
		Environments:      envs,
		Matrix:            matrix,
		Healthy:           healthy,
	}, nil
}

func inspectLocalCell(
	host, client, skillRoot, ruleFile string,
	compatRoots []string,
	sharedRules string, sharedRuleOK bool, sharedRuleConflict string,
	mapBlock string, haveMap bool,
	activeIDs []string,
	ledger catsync.Ledger,
	pendingTx string,
	clCfg runtime.ClientProfile, hasClCfg bool,
	addCollision func(Collision),
	addStale func(StaleLink),
) MatrixCell {
	cell := MatrixCell{
		Host:           host,
		Client:         client,
		SkillRoot:      skillRoot,
		RuleFile:       ruleFile,
		ActiveIDs:      []string{},
		InstalledBuild: clCfg.Build,
	}

	var blockReasons []string
	if pendingTx != "" {
		blockReasons = append(blockReasons, "pending transaction "+pendingTx)
	}

	activeSet := make(map[string]bool, len(activeIDs))
	for _, id := range activeIDs {
		activeSet[id] = true
	}

	// 1. Inspect primary skill root.
	presentActive := make(map[string]bool)
	if entries, err := os.ReadDir(skillRoot); err == nil {
		for _, e := range entries {
			name := e.Name()
			if catsync.IsProtectedEntry(name) {
				continue
			}
			full := filepath.Join(skillRoot, name)
			info, lerr := os.Lstat(full)
			if lerr != nil {
				continue
			}
			if info.Mode()&os.ModeSymlink != 0 {
				raw, _ := os.Readlink(full)
				status := probeLinkStatus(full)
				if status == "loop" {
					addCollision(Collision{Client: client, Path: full, Kind: "loop", Detail: "symlink loop -> " + raw})
					if activeSet[name] {
						blockReasons = append(blockReasons, "symlink loop at "+name)
					}
					continue
				}
				if status == "missing" {
					_, owned := ledger.Entries[full]
					addStale(StaleLink{Client: client, Path: full, RawTarget: raw, Owned: owned})
					if activeSet[name] {
						blockReasons = append(blockReasons, "dangling active link "+name)
					}
					continue
				}
				if activeSet[name] {
					presentActive[name] = true
				}
			} else if activeSet[name] {
				addCollision(Collision{Client: client, Path: full, Kind: "non_symlink", Detail: "non-symlink blocks active skill " + name})
				blockReasons = append(blockReasons, "non-symlink conflict at "+name)
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		addCollision(Collision{Client: client, Path: skillRoot, Kind: "rule_conflict", Detail: err.Error()})
		blockReasons = append(blockReasons, "unreadable skill root")
	}

	// 2. Inspect compatibility roots for duplicate active copies (shadowing) and stale links.
	for _, cRoot := range compatRoots {
		if filepath.Clean(cRoot) == filepath.Clean(skillRoot) {
			continue
		}
		entries, err := os.ReadDir(cRoot)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if catsync.IsProtectedEntry(name) {
				continue
			}
			full := filepath.Join(cRoot, name)
			info, lerr := os.Lstat(full)
			if lerr != nil {
				continue
			}
			if info.Mode()&os.ModeSymlink != 0 {
				raw, _ := os.Readlink(full)
				status := probeLinkStatus(full)
				if status == "loop" {
					addCollision(Collision{Client: client, Path: full, Kind: "loop", Detail: "symlink loop in compat root -> " + raw})
					continue
				}
				if status == "missing" {
					_, owned := ledger.Entries[full]
					addStale(StaleLink{Client: client, Path: full, RawTarget: raw, Owned: owned})
					continue
				}
			}
			if activeSet[name] {
				cell.DuplicateCount++
				addCollision(Collision{Client: client, Path: full, Kind: "shadow", Detail: "duplicate active skill in compat root"})
				blockReasons = append(blockReasons, "duplicate active skill "+name+" in compat root")
			}
		}
	}

	for _, id := range activeIDs {
		if presentActive[id] {
			cell.ActiveIDs = append(cell.ActiveIDs, id)
		}
	}
	allActivePresent := len(activeIDs) > 0 && len(cell.ActiveIDs) == len(activeIDs)

	// 3. Inspect harness rule file.
	ruleOK, ruleConflict := checkHarnessRule(ruleFile, sharedRules, sharedRuleOK, sharedRuleConflict, mapBlock, haveMap)
	cell.RuleProvisioned = ruleOK
	if ruleConflict != "" {
		addCollision(Collision{Client: client, Path: ruleFile, Kind: "rule_conflict", Detail: ruleConflict})
		blockReasons = append(blockReasons, ruleConflict)
	}

	// 4. Classify cell into live_verified | pre_provisioned | not_installed | blocked.
	if len(blockReasons) > 0 {
		cell.Status = "blocked"
		cell.Reason = strings.Join(blockReasons, "; ")
		return cell
	}
	if hasClCfg && clCfg.Enabled {
		if allActivePresent && ruleOK && cell.DuplicateCount == 0 {
			if clCfg.LiveVerified {
				cell.Status = "live_verified"
				return cell
			}
			cell.Status = "pre_provisioned"
			cell.Reason = "synced locally; awaiting live client session verification"
			return cell
		}
		cell.Status = "blocked"
		cell.Reason = "enabled client missing active links or managed rule block"
		return cell
	}
	if allActivePresent && ruleOK && cell.DuplicateCount == 0 {
		cell.Status = "pre_provisioned"
		cell.Reason = "pre-provisioned for zero-duplicate discovery upon install"
		return cell
	}
	cell.Status = "not_installed"
	return cell
}

func checkRuleFileContent(rulePath, mapBlock string, haveMap bool) (bool, string) {
	info, err := os.Lstat(rulePath)
	if errors.Is(err, os.ErrNotExist) {
		return false, ""
	}
	if err != nil {
		return false, err.Error()
	}
	if !info.Mode().IsRegular() {
		return false, "shared RULES.md is not a regular file"
	}
	data, _, err := runtime.ReadRegularLimit(rulePath, 4<<20)
	if err != nil {
		return false, err.Error()
	}
	text := string(data)
	begins := strings.Count(text, catsync.RuleBegin)
	ends := strings.Count(text, catsync.RuleEnd)
	if begins > 1 || ends > 1 || begins != ends {
		return false, "duplicate or mismatched catalog rule markers"
	}
	block, ok := catsync.ExtractManagedBlock(text)
	if !ok {
		return false, ""
	}
	if haveMap && block != mapBlock {
		return false, ""
	}
	return true, ""
}

func checkHarnessRule(ruleFile, sharedRules string, sharedOK bool, sharedConflict, mapBlock string, haveMap bool) (bool, string) {
	if ruleFile == "" {
		return false, ""
	}
	info, err := os.Lstat(ruleFile)
	if errors.Is(err, os.ErrNotExist) {
		return false, ""
	}
	if err != nil {
		return false, err.Error()
	}
	if info.Mode()&os.ModeSymlink != 0 {
		status := probeLinkStatus(ruleFile)
		if status == "loop" {
			return false, "symlink loop at harness rule file"
		}
		raw, _ := os.Readlink(ruleFile)
		target := raw
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(ruleFile), target)
		}
		target = filepath.Clean(target)
		resolved, rerr := filepath.EvalSymlinks(ruleFile)
		sharedResolved, _ := filepath.EvalSymlinks(sharedRules)
		if target == filepath.Clean(sharedRules) || (rerr == nil && sharedResolved != "" && resolved == sharedResolved) {
			return sharedOK, sharedConflict
		}
		return false, fmt.Sprintf("unrecognized rule symlink (-> %s)", raw)
	}
	if info.Mode().IsRegular() {
		return checkRuleFileContent(ruleFile, mapBlock, haveMap)
	}
	return false, "harness rule file is neither regular file nor symlink"
}

func probeLinkStatus(linkPath string) string {
	cur := filepath.Clean(linkPath)
	seen := map[string]bool{cur: true}
	for hops := 0; hops < 40; hops++ {
		info, err := os.Lstat(cur)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ENOTDIR) {
				return "missing"
			}
			if errors.Is(err, syscall.ELOOP) {
				return "loop"
			}
			return "error"
		}
		if info.Mode()&os.ModeSymlink == 0 {
			if _, err := filepath.EvalSymlinks(cur); err != nil {
				if errors.Is(err, syscall.ELOOP) {
					return "loop"
				}
				if errors.Is(err, os.ErrNotExist) {
					return "missing"
				}
				return "error"
			}
			return "ok"
		}
		raw, err := os.Readlink(cur)
		if err != nil {
			return "error"
		}
		if !filepath.IsAbs(raw) {
			raw = filepath.Join(filepath.Dir(cur), raw)
		}
		cur = filepath.Clean(raw)
		if seen[cur] {
			return "loop"
		}
		seen[cur] = true
	}
	return "loop"
}
