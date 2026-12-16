package sync

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// Provider-managed or protected entries that catalog sync must never prune or overwrite.
var ProtectedEntries = []string{
	".system",
	".ripwire-manifest-v1",
	"synced",
	"anthropic-skills",
}

// IsProtectedEntry reports whether a skill-root entry name is provider-managed.
func IsProtectedEntry(name string) bool {
	return slices.Contains(ProtectedEntries, name) || strings.HasPrefix(name, "skills-archive")
}

// LegacyDanglingSpec describes one reviewed legacy dangling symlink from SPEC_CATALOG_V2 §5.
type LegacyDanglingSpec struct {
	Batch          string // "batch-a" | "batch-b"
	Client         string // "claude" | "pi" | "opencode"
	RootRel        string // relative to $HOME
	Name           string
	ExpectedTarget string // literal target template; "$HOME" expanded to user home
}

var commonDanglingNames = []string{
	"code-review",
	"codebase-design",
	"domain-modeling",
	"grill-with-docs",
	"grilling",
	"handoff",
	"implement",
	"prototype",
	"research",
	"retro",
	"setup-matt-pocock-skills",
	"tdd",
	"to-spec",
	"to-tickets",
	"wayfinder",
	"writing-for-agents",
}

var piExtraDanglingNames = []string{
	"browser-testing-with-devtools",
	"design",
	"design-critique",
	"design-taste-frontend",
	"frontend-design",
	"humanizer",
}

var opencodeExtraDanglingNames = []string{
	"morning-tab",
	"portrait-clone",
	"poster-studio",
	"presentation-design",
	"soviet-storybook-grotesque",
	"torn-paper-collage-poster",
	"video-poster-design",
}

// LegacyQuarantineSpecs returns the exact reviewed Batch A (38) and Batch B (23)
// dangling symlink inventory from SPEC_CATALOG_V2 lines 388-395.
// The 2 archived dangling links under ~/.agents/skills-archive-20261212/ are
// intentionally excluded and preserved untouched.
func LegacyQuarantineSpecs(home, batch string) ([]LegacyDanglingSpec, error) {
	home = filepath.Clean(home)
	var specs []LegacyDanglingSpec

	addBatchA := func() {
		// Batch A: ~/.claude/skills (16 common) + ~/.pi/agent/skills (16 common + 6 Pi extras) = 38.
		for _, name := range commonDanglingNames {
			specs = append(specs, LegacyDanglingSpec{
				Batch:          "batch-a",
				Client:         "claude",
				RootRel:        filepath.Join(".claude", "skills"),
				Name:           name,
				ExpectedTarget: filepath.Join(home, ".agents", "skills", name),
			})
		}
		for _, name := range commonDanglingNames {
			specs = append(specs, LegacyDanglingSpec{
				Batch:          "batch-a",
				Client:         "pi",
				RootRel:        filepath.Join(".pi", "agent", "skills"),
				Name:           name,
				ExpectedTarget: filepath.Join(home, ".agents", "skills", name),
			})
		}
		for _, name := range piExtraDanglingNames {
			specs = append(specs, LegacyDanglingSpec{
				Batch:          "batch-a",
				Client:         "pi",
				RootRel:        filepath.Join(".pi", "agent", "skills"),
				Name:           name,
				ExpectedTarget: "../../../.agents/skills/" + name,
			})
		}
	}

	addBatchB := func() {
		// Batch B: ~/.config/opencode/skills (16 common + 7 OpenCode extras) = 23.
		for _, name := range commonDanglingNames {
			specs = append(specs, LegacyDanglingSpec{
				Batch:          "batch-b",
				Client:         "opencode",
				RootRel:        filepath.Join(".config", "opencode", "skills"),
				Name:           name,
				ExpectedTarget: filepath.Join(home, ".agents", "skills", name),
			})
		}
		for _, name := range opencodeExtraDanglingNames {
			target := filepath.Join(home, ".agents", "skills", name)
			if name == "poster-studio" {
				target = filepath.Join(home, ".zcode", "workspace", "default", "poster-studio")
			}
			specs = append(specs, LegacyDanglingSpec{
				Batch:          "batch-b",
				Client:         "opencode",
				RootRel:        filepath.Join(".config", "opencode", "skills"),
				Name:           name,
				ExpectedTarget: target,
			})
		}
	}

	switch strings.ToLower(strings.TrimSpace(batch)) {
	case "":
		return nil, nil
	case "batch-a":
		addBatchA()
	case "batch-b":
		addBatchB()
	case "all":
		addBatchA()
		addBatchB()
	default:
		return nil, fmt.Errorf("unknown quarantine batch %q (expected batch-a, batch-b, or all)", batch)
	}
	return specs, nil
}
