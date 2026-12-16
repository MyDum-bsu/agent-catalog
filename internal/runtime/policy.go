package runtime

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

// FlagSpec defines one allowlisted CLI option for a reviewed operation.
type FlagSpec struct {
	TakesValue bool     `json:"takes_value,omitempty"`
	Enum       []string `json:"enum,omitempty"`
	IsInput    bool     `json:"is_input,omitempty"`
	IsOutput   bool     `json:"is_output,omitempty"`
	MaxCount   int      `json:"max_count,omitempty"`
}

// OperationPolicy defines the reviewed allowlist for a single (package, operation) pair.
type OperationPolicy struct {
	Disabled       bool                `json:"disabled,omitempty"`
	DisableReason  string              `json:"disable_reason,omitempty"`
	AllowedFlags   map[string]FlagSpec `json:"allowed_flags,omitempty"`
	MinPositional  int                 `json:"min_positional,omitempty"`
	MaxPositional  int                 `json:"max_positional,omitempty"`
	PositionalKind string              `json:"positional_kind,omitempty"` // "none" | "regular-file" | "dir" | "file-or-dir" | "string"
	MaxRuntimeSec  int                 `json:"max_runtime_sec,omitempty"`
	MaxOutputBytes int                 `json:"max_output_bytes,omitempty"`
}

// ValidateSyntax validates a host-configured OperationPolicy.
func (p OperationPolicy) ValidateSyntax(name string) error {
	if p.MinPositional < 0 || p.MaxPositional < 0 || p.MinPositional > p.MaxPositional {
		return fail(ErrIntegrity, "invalid-policy", fmt.Sprintf("policy %q has invalid positional bounds", name), nil)
	}
	switch p.PositionalKind {
	case "", "none", "regular-file", "dir", "file-or-dir", "string":
	default:
		return fail(ErrIntegrity, "invalid-policy", fmt.Sprintf("policy %q has unknown positional_kind %q", name, p.PositionalKind), nil)
	}
	for flagName, spec := range p.AllowedFlags {
		if !strings.HasPrefix(flagName, "-") || flagName == "-" || flagName == "--" || strings.ContainsAny(flagName, " \t\r\n=*") {
			return fail(ErrIntegrity, "invalid-policy", fmt.Sprintf("policy %q has invalid flag %q", name, flagName), nil)
		}
		if isForbiddenFlag(flagName) {
			return fail(ErrIntegrity, "invalid-policy", fmt.Sprintf("policy %q cannot allow forbidden flag %q", name, flagName), nil)
		}
		if spec.IsInput && !spec.TakesValue || spec.IsOutput && !spec.TakesValue {
			return fail(ErrIntegrity, "invalid-policy", fmt.Sprintf("policy %q path flag %q must take a value", name, flagName), nil)
		}
	}
	return nil
}

// Hard-denied helper operation names and script names. Deployment, publishing,
// uploading, and plugin installation helpers stay inert regardless of manifest claims.
var deniedHelperTokens = []string{
	"deploy",
	"publish",
	"upload",
	"install-plugin",
	"plugin-install",
	"install-hook",
	"postinstall",
	"self-update",
	"remote-push",
	"gdrive-sync",
	"sync-upload",
}

var deniedExactOps = []string{
	"push",
	"ship",
	"install",
	"uninstall",
	"upgrade",
}

var deniedExecutables = []string{
	"vercel",
	"netlify",
	"surge",
	"gh-pages",
	"wrangler",
	"flyctl",
	"firebase",
}

var forbiddenCallerFlags = []string{
	"--deploy",
	"--publish",
	"--upload",
	"--sync",
	"--push",
	"--auto-approve",
	"--confirm",
	"--confirm-write",
	"--allow-write",
	"--force-write",
	"--install",
	"--install-plugin",
	"--download",
	"--fetch",
	"--allow-network",
	"--paid",
	"--send",
}

func isForbiddenFlag(flagName string) bool {
	lower := strings.ToLower(strings.TrimSpace(flagName))
	return slices.Contains(forbiddenCallerFlags, lower)
}

// IsDisabledHelper reports whether an operation ID or command argv references a
// disabled deploy, publish, upload, or plugin-install helper.
func IsDisabledHelper(op string, argv []string) (bool, string) {
	normOp := strings.ToLower(strings.TrimSpace(op))
	if slices.Contains(deniedExactOps, normOp) {
		return true, fmt.Sprintf("operation %q is a disabled deploy/install helper", op)
	}
	for _, tok := range deniedHelperTokens {
		if strings.Contains(normOp, tok) {
			return true, fmt.Sprintf("operation %q matches disabled deploy/install helper pattern %q", op, tok)
		}
	}
	for _, arg := range argv {
		// Inspect executable and script paths (skipping safe opt-out flags like --no-sync / --no-upload).
		if strings.HasPrefix(arg, "--no-") {
			continue
		}
		lower := strings.ToLower(filepath.Base(arg))
		if slices.Contains(deniedExecutables, lower) {
			return true, fmt.Sprintf("command %q is a disabled deployment executable", lower)
		}
		for _, tok := range deniedHelperTokens {
			if strings.Contains(lower, tok) {
				return true, fmt.Sprintf("command argument %q references disabled deploy/install helper %q", lower, tok)
			}
		}
	}
	return false, ""
}

// BuiltinPolicies returns the reviewed local operation policies defined by SPEC_CATALOG_V2.
func BuiltinPolicies() map[string]OperationPolicy {
	aiwContexts := []string{"vak", "habr", "article", "tg", "academic", "business", "general", "default", "essay", "letter", "prose"}
	return map[string]OperationPolicy{
		"avoid-ai-writing-russian:scan": {
			AllowedFlags: map[string]FlagSpec{
				"--json":    {TakesValue: false, MaxCount: 1},
				"--context": {TakesValue: true, Enum: aiwContexts, MaxCount: 1},
			},
			MinPositional:  1,
			MaxPositional:  1,
			PositionalKind: "regular-file",
		},
		"avoid-ai-writing-russian:validate": {
			AllowedFlags: map[string]FlagSpec{
				"--json":    {TakesValue: false, MaxCount: 1},
				"--context": {TakesValue: true, Enum: aiwContexts, MaxCount: 1},
			},
			MinPositional:  2,
			MaxPositional:  2,
			PositionalKind: "regular-file",
		},
		"visual-story:lint": {
			AllowedFlags: map[string]FlagSpec{
				"--mode": {TakesValue: true, Enum: []string{"deck", "story", "slides", "single"}, MaxCount: 1},
				"--json": {TakesValue: false, MaxCount: 1},
			},
			MinPositional:  1,
			MaxPositional:  1,
			PositionalKind: "file-or-dir",
		},
		"visual-story:story-lint": {
			AllowedFlags: map[string]FlagSpec{
				"--mode": {TakesValue: true, Enum: []string{"deck", "story", "slides", "single"}, MaxCount: 1},
				"--json": {TakesValue: false, MaxCount: 1},
			},
			MinPositional:  1,
			MaxPositional:  1,
			PositionalKind: "file-or-dir",
		},
		"visual-story:pack-assets": {
			AllowedFlags: map[string]FlagSpec{
				"--out":  {TakesValue: true, IsOutput: true, MaxCount: 1},
				"--json": {TakesValue: false, MaxCount: 1},
			},
			MinPositional:  1,
			MaxPositional:  1,
			PositionalKind: "dir",
		},
		"visual-story:deploy": {
			Disabled:      true,
			DisableReason: "deploy scripts are permanently disabled",
		},
		"bookkit-textbook:build": {
			AllowedFlags: map[string]FlagSpec{
				"--out":        {TakesValue: true, IsOutput: true, MaxCount: 1},
				"--json":       {TakesValue: false, MaxCount: 1},
				"--check-only": {TakesValue: false, MaxCount: 1},
			},
			MinPositional:  1,
			MaxPositional:  1,
			PositionalKind: "file-or-dir",
		},
		"bookkit-textbook:layout-gate": {
			AllowedFlags: map[string]FlagSpec{
				"--json": {TakesValue: false, MaxCount: 1},
				"--dpi":  {TakesValue: true, Enum: []string{"72", "150", "300"}, MaxCount: 1},
			},
			MinPositional:  1,
			MaxPositional:  1,
			PositionalKind: "regular-file",
		},
		"bsu-cabinet:parse": {
			AllowedFlags: map[string]FlagSpec{
				"--json":   {TakesValue: false, MaxCount: 1},
				"--format": {TakesValue: true, Enum: []string{"html", "json", "xlsx", "csv"}, MaxCount: 1},
			},
			MinPositional:  1,
			MaxPositional:  1,
			PositionalKind: "regular-file",
		},
		"bsu-cabinet:read": {
			AllowedFlags: map[string]FlagSpec{
				"--json": {TakesValue: false, MaxCount: 1},
			},
			MinPositional:  0,
			MaxPositional:  1,
			PositionalKind: "string",
		},
		"manimgl-3b1b:render": {
			AllowedFlags: map[string]FlagSpec{
				"--low":       {TakesValue: false, MaxCount: 1},
				"--no-sync":   {TakesValue: false, MaxCount: 1},
				"--no-upload": {TakesValue: false, MaxCount: 1},
				"--scene":     {TakesValue: true, MaxCount: 1},
				"--out":       {TakesValue: true, IsOutput: true, MaxCount: 1},
			},
			MinPositional:  1,
			MaxPositional:  1,
			PositionalKind: "regular-file",
		},
		"session-recall:stats": {
			AllowedFlags: map[string]FlagSpec{
				"--json": {TakesValue: false, MaxCount: 1},
			},
			MinPositional:  0,
			MaxPositional:  0,
			PositionalKind: "none",
		},
		"session-recall:search": {
			AllowedFlags: map[string]FlagSpec{
				"--json":  {TakesValue: false, MaxCount: 1},
				"--limit": {TakesValue: true, Enum: []string{"1", "3", "5", "10", "20"}, MaxCount: 1},
			},
			MinPositional:  1,
			MaxPositional:  1,
			PositionalKind: "string",
		},
	}
}

// ResolveOperationPolicy resolves the reviewed policy keyed by (release, pkgID, op).
// Returns (policy, true) if found, or (_, false) when no reviewed policy exists.
func ResolveOperationPolicy(profile HostProfile, release, pkgID, op string) (OperationPolicy, bool) {
	if len(profile.Policies) > 0 {
		for _, k := range []string{
			release + ":" + pkgID + ":" + op,
			pkgID + ":" + op,
		} {
			if p, ok := profile.Policies[k]; ok {
				return p, true
			}
		}
	}
	builtins := BuiltinPolicies()
	if p, ok := builtins[pkgID+":"+op]; ok {
		return p, true
	}
	return OperationPolicy{}, false
}

// ValidatedArgs holds caller arguments validated against an OperationPolicy,
// with caller-relative input/output paths already resolved to absolute paths.
type ValidatedArgs struct {
	Argv        []string
	ReadOnlyIn  []string
	WritableOut []string
}

// ValidateCallerArgs enforces the reviewed OperationPolicy allowlist on caller arguments
// and resolves caller-relative input/output paths against cwd before changing directories.
func ValidateCallerArgs(pol OperationPolicy, manifest schema.Manifest, cwd string, rawArgs []string) (ValidatedArgs, error) {
	if pol.Disabled {
		reason := pol.DisableReason
		if reason == "" {
			reason = "operation is disabled by policy"
		}
		return ValidatedArgs{}, fail(ErrPolicy, "blocked", reason, nil)
	}
	var out ValidatedArgs
	seenCount := make(map[string]int)
	var positionals []string
	endOfFlags := false

	for i := 0; i < len(rawArgs); i++ {
		arg := rawArgs[i]
		if strings.IndexByte(arg, 0) >= 0 {
			return ValidatedArgs{}, fail(ErrPolicy, "blocked", "NUL byte in argument", nil)
		}
		if !endOfFlags && arg == "--" {
			endOfFlags = true
			continue
		}
		if !endOfFlags && strings.HasPrefix(arg, "-") && arg != "-" {
			name, inlineVal, hasInline := strings.Cut(arg, "=")
			if isForbiddenFlag(name) {
				return ValidatedArgs{}, fail(ErrPolicy, "blocked", fmt.Sprintf("flag %q cannot authorize deploy, write, network, or paid actions", name), nil)
			}
			spec, ok := pol.AllowedFlags[name]
			if !ok {
				return ValidatedArgs{}, fail(ErrPolicy, "blocked", fmt.Sprintf("flag %q is not allowlisted for this operation", name), nil)
			}
			seenCount[name]++
			limit := spec.MaxCount
			if limit <= 0 {
				limit = 1
			}
			if seenCount[name] > limit {
				return ValidatedArgs{}, fail(ErrPolicy, "blocked", fmt.Sprintf("flag %q repeated too many times", name), nil)
			}
			if !spec.TakesValue {
				if hasInline {
					return ValidatedArgs{}, fail(ErrPolicy, "blocked", fmt.Sprintf("flag %q does not accept a value", name), nil)
				}
				out.Argv = append(out.Argv, name)
				continue
			}
			val := inlineVal
			if !hasInline {
				if i+1 >= len(rawArgs) {
					return ValidatedArgs{}, fail(ErrPolicy, "blocked", fmt.Sprintf("flag %q requires a value", name), nil)
				}
				i++
				val = rawArgs[i]
				if strings.IndexByte(val, 0) >= 0 {
					return ValidatedArgs{}, fail(ErrPolicy, "blocked", "NUL byte in flag value", nil)
				}
			}
			if len(spec.Enum) > 0 && !slices.Contains(spec.Enum, val) {
				return ValidatedArgs{}, fail(ErrPolicy, "blocked", fmt.Sprintf("value %q not in allowlist for %s", val, name), nil)
			}
			if spec.IsInput {
				abs, err := resolveInputPath(cwd, val, "file-or-dir")
				if err != nil {
					return ValidatedArgs{}, err
				}
				out.ReadOnlyIn = append(out.ReadOnlyIn, abs)
				val = abs
			}
			if spec.IsOutput {
				if manifest.Effects != "workspace" {
					return ValidatedArgs{}, fail(ErrPolicy, "blocked", fmt.Sprintf("output flag %q requires effects=workspace (got %s)", name, manifest.Effects), nil)
				}
				abs, err := resolveOutputPath(cwd, val)
				if err != nil {
					return ValidatedArgs{}, err
				}
				out.WritableOut = append(out.WritableOut, abs)
				val = abs
			}
			out.Argv = append(out.Argv, name, val)
			continue
		}
		positionals = append(positionals, arg)
	}

	if len(positionals) < pol.MinPositional || len(positionals) > pol.MaxPositional {
		return ValidatedArgs{}, fail(ErrPolicy, "blocked", fmt.Sprintf("expected %d..%d positional argument(s), got %d", pol.MinPositional, pol.MaxPositional, len(positionals)), nil)
	}
	kind := pol.PositionalKind
	if kind == "" {
		kind = "none"
	}
	for _, pos := range positionals {
		switch kind {
		case "none":
			return ValidatedArgs{}, fail(ErrPolicy, "blocked", "positional arguments are not allowed", nil)
		case "string":
			if !schema.OneLine(pos) {
				return ValidatedArgs{}, fail(ErrPolicy, "blocked", "positional string must be a single line", nil)
			}
			out.Argv = append(out.Argv, pos)
		case "regular-file", "dir", "file-or-dir":
			abs, err := resolveInputPath(cwd, pos, kind)
			if err != nil {
				return ValidatedArgs{}, err
			}
			out.ReadOnlyIn = append(out.ReadOnlyIn, abs)
			out.Argv = append(out.Argv, abs)
		default:
			return ValidatedArgs{}, fail(ErrPolicy, "blocked", fmt.Sprintf("unsupported positional kind %q", kind), nil)
		}
	}
	return out, nil
}

func resolveInputPath(cwd, raw, kind string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", fail(ErrPolicy, "blocked", "empty input path", nil)
	}
	abs := raw
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(cwd, raw)
	}
	abs = filepath.Clean(abs)
	info, err := os.Lstat(abs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fail(ErrUnavailable, "missing-input", fmt.Sprintf("input path does not exist: %s", abs), err)
		}
		return "", fail(ErrPolicy, "blocked", fmt.Sprintf("cannot inspect input path %s", abs), err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fail(ErrPolicy, "blocked", fmt.Sprintf("symlink input path rejected: %s", abs), nil)
	}
	switch kind {
	case "regular-file":
		if !info.Mode().IsRegular() {
			return "", fail(ErrPolicy, "blocked", fmt.Sprintf("input must be a regular file: %s", abs), nil)
		}
	case "dir":
		if !info.IsDir() {
			return "", fail(ErrPolicy, "blocked", fmt.Sprintf("input must be a directory: %s", abs), nil)
		}
	case "file-or-dir":
		if !info.Mode().IsRegular() && !info.IsDir() {
			return "", fail(ErrPolicy, "blocked", fmt.Sprintf("input must be a regular file or directory: %s", abs), nil)
		}
	}
	return abs, nil
}

func resolveOutputPath(cwd, raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", fail(ErrPolicy, "blocked", "empty output path", nil)
	}
	abs := raw
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(cwd, raw)
	}
	abs = filepath.Clean(abs)
	if abs == "/" {
		return "", fail(ErrPolicy, "blocked", "cannot write to filesystem root", nil)
	}
	if info, err := os.Lstat(abs); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fail(ErrPolicy, "blocked", fmt.Sprintf("symlink output path rejected: %s", abs), nil)
		}
		if !info.IsDir() {
			return "", fail(ErrPolicy, "blocked", fmt.Sprintf("output path must be a directory: %s", abs), nil)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fail(ErrPolicy, "blocked", fmt.Sprintf("cannot inspect output path %s", abs), err)
	} else {
		parent := filepath.Dir(abs)
		pinfo, err := os.Lstat(parent)
		if err != nil || !pinfo.IsDir() {
			return "", fail(ErrPolicy, "blocked", fmt.Sprintf("output parent directory missing: %s", parent), err)
		}
	}
	return abs, nil
}
