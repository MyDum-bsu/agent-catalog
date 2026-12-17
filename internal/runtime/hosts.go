package runtime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

// AllHosts lists the 3 canonical fleet host roles in deterministic order.
var AllHosts = []string{"hub", "worker", "laptop"}

// AllClients lists the 7 canonical harnesses in deterministic order.
var AllClients = []string{"agy", "codex", "claude", "pi", "opencode", "zcode", "devin"}

var (
	sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)
	gitHex    = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
)

// HostsConfig is the private host configuration stored at ~/.config/agent-catalog/hosts.json.
type HostsConfig struct {
	Schema   int                    `json:"schema"`
	Profiles map[string]HostProfile `json:"profiles"`
}

// HostProfile defines a single local host role configuration.
type HostProfile struct {
	Role                  string                     `json:"role,omitempty"`
	CatalogPath           string                     `json:"catalog_path"`
	ExpectedCommit        string                     `json:"expected_commit,omitempty"`
	ReleaseDescriptorPath string                     `json:"release_descriptor_path,omitempty"`
	TrustedPubkeyPath     string                     `json:"trusted_pubkey_path,omitempty"`
	CLIBinDir             string                     `json:"cli_bin_dir,omitempty"`
	Clients               []ClientProfile            `json:"clients,omitempty"`
	Bindings              map[string]Binding         `json:"bindings,omitempty"`
	Policies              map[string]OperationPolicy `json:"policies,omitempty"`
	Caches                ToolchainCaches            `json:"caches,omitempty"`
}

// ClientProfile describes one local harness installation or pre-provisioned target.
type ClientProfile struct {
	ID                string   `json:"id,omitempty"`
	Client            string   `json:"client"`
	Enabled           bool     `json:"enabled"`
	LiveVerified      bool     `json:"live_verified,omitempty"`
	Build             string   `json:"build,omitempty"`
	Home              string   `json:"home,omitempty"`
	SkillRoot         string   `json:"skill_root,omitempty"`
	RuleFile          string   `json:"rule_file,omitempty"`
	FallbackSkillRoot string   `json:"fallback_skill_root,omitempty"`
	FallbackVerified  bool     `json:"fallback_verified,omitempty"`
	CompatRoots       []string `json:"compat_roots,omitempty"`
}

// Binding binds a host-local executable or wrapper by exact path, version, SHA-256, and allowed operations.
type Binding struct {
	Path              string              `json:"path"`
	Version           string              `json:"version"`
	SHA256            string              `json:"sha256"`
	Interpreter       *InterpreterBinding `json:"interpreter,omitempty"`
	AllowedOperations []string            `json:"allowed_operations"`
	Capabilities      []string            `json:"capabilities,omitempty"`
	AllowedEndpoints  []string            `json:"allowed_endpoints,omitempty"`
	SerializeLock     string              `json:"serialize_lock,omitempty"`
	MaxRuntimeSec     int                 `json:"max_runtime_sec,omitempty"`
	MaxOutputBytes    int                 `json:"max_output_bytes,omitempty"`
}

// InterpreterBinding pins a script wrapper's interpreter binary.
type InterpreterBinding struct {
	Path    string `json:"path"`
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
}

// ToolchainCaches configures offline toolchains and local package caches for catalog prepare.
type ToolchainCaches struct {
	SourcesDir  string `json:"sources_dir,omitempty"`
	UVCacheDir  string `json:"uv_cache_dir,omitempty"`
	WheelDir    string `json:"wheel_dir,omitempty"`
	NPMCacheDir string `json:"npm_cache_dir,omitempty"`
	GoModCache  string `json:"gomodcache,omitempty"`
	UVBin       string `json:"uv_bin,omitempty"`
	PythonBin   string `json:"python_bin,omitempty"`
	NodeBin     string `json:"node_bin,omitempty"`
	NPMBin      string `json:"npm_bin,omitempty"`
	GoBin       string `json:"go_bin,omitempty"`
}

// LoadHosts loads and validates hosts.json strictly.
func LoadHosts(path string) (HostsConfig, error) {
	if path == "" {
		p, err := ResolvePaths()
		if err != nil {
			return HostsConfig{}, fail(ErrUnavailable, "unavailable", "resolve paths", err)
		}
		path = p.HostsFile
	}
	data, _, err := ReadRegularLimit(path, 2<<20)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return HostsConfig{}, fail(ErrNotFound, "missing-hosts-config", fmt.Sprintf("hosts.json not found at %s", path), err)
		}
		return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("read hosts.json %s", path), err)
	}
	return ParseHosts(data)
}

// ParseHosts decodes and validates a hosts.json payload.
func ParseHosts(data []byte) (HostsConfig, error) {
	var cfg HostsConfig
	if err := schema.Decode(data, &cfg); err != nil {
		return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", "decode hosts.json", err)
	}
	if cfg.Schema != schema.Version {
		return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", "hosts.json schema must be 2", nil)
	}
	if len(cfg.Profiles) == 0 {
		return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", "hosts.json requires at least one profile", nil)
	}
	for name, prof := range cfg.Profiles {
		role := prof.Role
		if role == "" {
			role = name
		}
		if !ValidHostRole(role) {
			return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("profile %q has invalid role %q", name, role), nil)
		}
		prof.Role = role
		if prof.CatalogPath == "" || !filepath.IsAbs(prof.CatalogPath) {
			return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("profile %q requires absolute catalog_path", name), nil)
		}
		if prof.ExpectedCommit != "" && !gitHex.MatchString(prof.ExpectedCommit) {
			return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("profile %q has invalid expected_commit", name), nil)
		}
		if prof.ExpectedCommit == "" && prof.ReleaseDescriptorPath == "" {
			return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("profile %q requires expected_commit or release_descriptor_path", name), nil)
		}
		if prof.ReleaseDescriptorPath != "" && !filepath.IsAbs(prof.ReleaseDescriptorPath) {
			return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("profile %q release_descriptor_path must be absolute", name), nil)
		}
		if prof.ReleaseDescriptorPath != "" && prof.TrustedPubkeyPath == "" {
			return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("profile %q with release_descriptor_path requires explicit trusted_pubkey_path outside catalog_path", name), nil)
		}
		if prof.TrustedPubkeyPath != "" {
			if err := ValidateTrustedPubkeyOutsideCatalog(prof.CatalogPath, prof.TrustedPubkeyPath); err != nil {
				return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("profile %q invalid trusted_pubkey_path", name), err)
			}
		}
		for i, cl := range prof.Clients {
			if !slices.Contains(AllClients, cl.Client) {
				return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("profile %q client[%d] unknown client %q", name, i, cl.Client), nil)
			}
			if cl.ID == "" {
				prof.Clients[i].ID = cl.Client
			}
			if cl.SkillRoot != "" && !filepath.IsAbs(cl.SkillRoot) {
				return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("profile %q client %q skill_root must be absolute", name, cl.Client), nil)
			}
			if cl.RuleFile != "" && !filepath.IsAbs(cl.RuleFile) {
				return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("profile %q client %q rule_file must be absolute", name, cl.Client), nil)
			}
			if cl.FallbackSkillRoot != "" && !filepath.IsAbs(cl.FallbackSkillRoot) {
				return HostsConfig{}, fail(ErrIntegrity, "invalid-hosts-config", fmt.Sprintf("profile %q client %q fallback_skill_root must be absolute", name, cl.Client), nil)
			}
		}
		for bName, b := range prof.Bindings {
			if err := b.validateSyntax(bName); err != nil {
				return HostsConfig{}, err
			}
		}
		for pName, pol := range prof.Policies {
			if err := pol.ValidateSyntax(pName); err != nil {
				return HostsConfig{}, err
			}
		}
		cfg.Profiles[name] = prof
	}
	return cfg, nil
}

func (b Binding) validateSyntax(name string) error {
	if !filepath.IsAbs(b.Path) {
		return fail(ErrIntegrity, "invalid-binding", fmt.Sprintf("binding %q path must be absolute", name), nil)
	}
	if !schema.OneLine(b.Version) {
		return fail(ErrIntegrity, "invalid-binding", fmt.Sprintf("binding %q requires non-empty version", name), nil)
	}
	if !sha256Hex.MatchString(b.SHA256) {
		return fail(ErrIntegrity, "invalid-binding", fmt.Sprintf("binding %q requires 64-hex lowercase sha256", name), nil)
	}
	if len(b.AllowedOperations) == 0 {
		return fail(ErrIntegrity, "invalid-binding", fmt.Sprintf("binding %q requires non-empty allowed_operations", name), nil)
	}
	for _, op := range b.AllowedOperations {
		if op == "*" || !schema.OneLine(op) {
			return fail(ErrIntegrity, "invalid-binding", fmt.Sprintf("binding %q has invalid allowed operation %q", name, op), nil)
		}
	}
	if b.Interpreter != nil {
		if !filepath.IsAbs(b.Interpreter.Path) || !schema.OneLine(b.Interpreter.Version) || !sha256Hex.MatchString(b.Interpreter.SHA256) {
			return fail(ErrIntegrity, "invalid-binding", fmt.Sprintf("binding %q has invalid interpreter specification", name), nil)
		}
	}
	for _, capName := range b.Capabilities {
		if !schema.ValidID(capName) {
			return fail(ErrIntegrity, "invalid-binding", fmt.Sprintf("binding %q capability %q must be a capability ID, not a secret", name, capName), nil)
		}
	}
	return nil
}

// ResolveProfile selects a profile by name (or defaults to HostRole).
// Unknown profile IDs are always rejected fail-closed.
func (c HostsConfig) ResolveProfile(profileName string) (string, HostProfile, error) {
	key := strings.TrimSpace(profileName)
	if key == "" {
		key = HostRole()
	}
	if key == "" {
		return "", HostProfile{}, fail(ErrUsage, "unknown-profile", "specify --profile (hub, worker, laptop) or CATALOG_HOST", nil)
	}
	prof, ok := c.Profiles[key]
	if !ok {
		return "", HostProfile{}, fail(ErrUsage, "unknown-profile", fmt.Sprintf("unknown host profile %q in hosts.json", key), nil)
	}
	return key, prof, nil
}

// Digest returns a deterministic SHA-256 over the host profile settings.
func (p HostProfile) Digest() (string, error) {
	raw, err := json.Marshal(p, json.Deterministic(true))
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// DefaultClientSpec returns the canonical skill root, rule file, and compatibility roots
// for a client under the given user home directory (honoring client env overrides).
func DefaultClientSpec(home, client string) ClientProfile {
	home = filepath.Clean(home)
	xdgConfig := filepath.Join(home, ".config")
	if v := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); v != "" && filepath.IsAbs(v) {
		xdgConfig = filepath.Clean(v)
	}
	codexHome := filepath.Join(home, ".codex")
	if v := strings.TrimSpace(os.Getenv("CODEX_HOME")); v != "" && filepath.IsAbs(v) {
		codexHome = filepath.Clean(v)
	}
	piDir := filepath.Join(home, ".pi", "agent")
	if v := strings.TrimSpace(os.Getenv("PI_CODING_AGENT_DIR")); v != "" && filepath.IsAbs(v) {
		piDir = filepath.Clean(v)
	}
	sharedSkills := filepath.Join(home, ".agents", "skills")
	switch client {
	case "agy":
		return ClientProfile{
			ID: "agy", Client: "agy", Home: home,
			SkillRoot: sharedSkills,
			RuleFile:  filepath.Join(home, ".gemini", "config", "GEMINI.md"),
			CompatRoots: []string{
				filepath.Join(home, ".gemini", "config", "skills"),
				filepath.Join(home, ".gemini", "antigravity-cli", "skills"),
				filepath.Join(home, ".gemini", "skills"),
			},
		}
	case "codex":
		return ClientProfile{
			ID: "codex", Client: "codex", Home: home,
			SkillRoot:   sharedSkills,
			RuleFile:    filepath.Join(codexHome, "AGENTS.md"),
			CompatRoots: []string{filepath.Join(codexHome, "skills")},
		}
	case "claude":
		return ClientProfile{
			ID: "claude", Client: "claude", Home: home,
			SkillRoot: filepath.Join(home, ".claude", "skills"),
			RuleFile:  filepath.Join(home, ".claude", "CLAUDE.md"),
		}
	case "pi":
		return ClientProfile{
			ID: "pi", Client: "pi", Home: home,
			SkillRoot:   sharedSkills,
			RuleFile:    filepath.Join(piDir, "AGENTS.md"),
			CompatRoots: []string{filepath.Join(piDir, "skills")},
		}
	case "opencode":
		return ClientProfile{
			ID: "opencode", Client: "opencode", Home: home,
			SkillRoot:   sharedSkills,
			RuleFile:    filepath.Join(xdgConfig, "opencode", "AGENTS.md"),
			CompatRoots: []string{filepath.Join(xdgConfig, "opencode", "skills")},
		}
	case "zcode":
		return ClientProfile{
			ID: "zcode", Client: "zcode", Home: home,
			SkillRoot:   sharedSkills,
			RuleFile:    filepath.Join(home, ".zcode", "AGENTS.md"),
			CompatRoots: []string{filepath.Join(home, ".zcode", "skills")},
		}
	case "devin":
		return ClientProfile{
			ID: "devin", Client: "devin", Home: home,
			SkillRoot:   sharedSkills,
			RuleFile:    filepath.Join(xdgConfig, "devin", "AGENTS.md"),
			CompatRoots: []string{filepath.Join(xdgConfig, "devin", "skills")},
		}
	default:
		return ClientProfile{ID: client, Client: client, Home: home, SkillRoot: sharedSkills}
	}
}

// LookupBinding finds a host binding for (pkgID, op, program) in priority order.
func (p HostProfile) LookupBinding(pkgID, op, program string) (Binding, bool) {
	if len(p.Bindings) == 0 {
		return Binding{}, false
	}
	candidates := []string{
		pkgID + ":" + op,
		pkgID + ":" + program,
		pkgID,
		program,
	}
	for _, k := range candidates {
		if b, ok := p.Bindings[k]; ok {
			return b, true
		}
	}
	return Binding{}, false
}

// AllowsOperation reports whether the binding explicitly allows op (or pkgID:op).
func (b Binding) AllowsOperation(pkgID, op string) bool {
	return slices.Contains(b.AllowedOperations, op) || slices.Contains(b.AllowedOperations, pkgID+":"+op)
}

// VerifyBinding verifies that the bound binary (and optional interpreter) exists on disk,
// is an executable regular non-symlink file, is not world-writable, and matches its pinned SHA-256.
func VerifyBinding(b Binding) error {
	if err := b.validateSyntax(b.Path); err != nil {
		return err
	}
	if err := verifyExecutableFile(b.Path, b.SHA256, "binding"); err != nil {
		return err
	}
	if b.Interpreter != nil {
		if err := verifyExecutableFile(b.Interpreter.Path, b.Interpreter.SHA256, "interpreter"); err != nil {
			return err
		}
	}
	return nil
}

func verifyExecutableFile(absPath, wantSHA, label string) error {
	gotSHA, info, err := FileSHA256(absPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fail(ErrNeedsBinding, "needs-binding", fmt.Sprintf("%s binary missing at %s", label, absPath), err)
		}
		return fail(ErrIntegrity, "blocked", fmt.Sprintf("cannot open %s %s", label, absPath), err)
	}
	if info.Mode().Perm()&0111 == 0 {
		return fail(ErrIntegrity, "blocked", fmt.Sprintf("%s %s is not executable", label, absPath), nil)
	}
	if err := VerifyOwnedNonWorldWritable(info); err != nil {
		return fail(ErrIntegrity, "blocked", fmt.Sprintf("%s %s unsafe permissions", label, absPath), err)
	}
	if gotSHA != wantSHA {
		return fail(ErrIntegrity, "blocked", fmt.Sprintf("%s %s sha256 mismatch: got %s, want %s", label, absPath, gotSHA, wantSHA), nil)
	}
	return nil
}

// ValidateTrustedPubkeyOutsideCatalog enforces that a release signing public key is
// explicitly configured, absolute, not a symlink, and resolves strictly outside treePath
// (checked both lexically and after realpath symlink resolution).
func ValidateTrustedPubkeyOutsideCatalog(treePath, pubkeyPath string) error {
	if strings.TrimSpace(pubkeyPath) == "" {
		return errors.New("trusted_pubkey_path is required")
	}
	if !filepath.IsAbs(pubkeyPath) {
		return fmt.Errorf("trusted_pubkey_path %q must be absolute", pubkeyPath)
	}
	cleanTree := filepath.Clean(treePath)
	cleanPub := filepath.Clean(pubkeyPath)
	if isInside(cleanTree, cleanPub) {
		return fmt.Errorf("trusted_pubkey_path %q must reside strictly outside %q", cleanPub, cleanTree)
	}
	if info, err := os.Lstat(cleanPub); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("trusted_pubkey_path %q must not be a symlink", cleanPub)
	}
	realTree := resolveRealPathBestEffort(cleanTree)
	realPub := resolveRealPathBestEffort(cleanPub)
	if isInside(realTree, realPub) {
		return fmt.Errorf("trusted_pubkey_path %q resolves to %q inside %q", cleanPub, realPub, realTree)
	}
	return nil
}

// resolveRealPathBestEffort resolves symlinks for as much of absPath as currently exists on disk.
func resolveRealPathBestEffort(absPath string) string {
	clean := filepath.Clean(absPath)
	if real, err := filepath.EvalSymlinks(clean); err == nil {
		return filepath.Clean(real)
	}
	cur := clean
	var tail []string
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			return clean
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
		if real, err := filepath.EvalSymlinks(cur); err == nil {
			out := real
			for i := len(tail) - 1; i >= 0; i-- {
				out = filepath.Join(out, tail[i])
			}
			return filepath.Clean(out)
		}
	}
}
