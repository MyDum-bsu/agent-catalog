package sync

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/MyDum-bsu/agent-catalog/internal/lint"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

const (
	// RuleBegin and RuleEnd delimit the managed catalog routing block in RULES.md and adapters.
	RuleBegin = "<!-- catalog:begin -->"
	RuleEnd   = "<!-- catalog:end -->"
	ruleIntro = `Find reusable skills before answering or assuming absence. Run catalog search "<intent>" then catalog show <id>. Read the full match.`
)

var mapCommentRe = regexp.MustCompile(`<!--\s*catalog-map\s+(\{[^\r\n]*?\})\s*-->`)

// RenderCatalogMap renders the deterministic bilingual startup routing block
// from library/<cluster>/INDEX.md catalog-map comments, matching internal/lint/startup.go.
func RenderCatalogMap(tree schema.Tree, records []schema.Record) (string, error) {
	var b strings.Builder
	fmt.Fprintln(&b, RuleBegin)
	fmt.Fprintln(&b, ruleIntro)
	haveAny := false
	for _, cluster := range schema.Clusters {
		name := "library/" + cluster + "/INDEX.md"
		f, ok := tree[name]
		if !ok || !f.Mode.IsRegular() {
			continue
		}
		text := string(f.Data)
		matches := mapCommentRe.FindAllStringSubmatch(text, -1)
		if len(matches) == 0 {
			continue
		}
		if len(matches) != 1 || strings.Count(text, "catalog-map") != 1 {
			return "", fmt.Errorf("%s: expected exactly one catalog-map comment", name)
		}
		var h lint.Hint
		if err := schema.Decode([]byte(matches[0][1]), &h); err != nil || h.Cluster != cluster || !h.Valid() {
			return "", fmt.Errorf("%s: invalid catalog-map metadata", name)
		}
		haveAny = true
		fmt.Fprintf(&b, "%s %s %s", cluster, h.RU, h.EN)
		if h.Example != "" {
			if !slices.ContainsFunc(records, func(r schema.Record) bool {
				return r.Schema == 2 && r.ID == h.Example && r.Cluster == cluster && r.Discovery == "search"
			}) {
				return "", fmt.Errorf("%s: catalog-map example %q missing or explicit-only", name, h.Example)
			}
			fmt.Fprintf(&b, " → %s", h.Example)
		}
		b.WriteByte('\n')
	}
	if !haveAny {
		// Legacy v1 fallback: extract verbatim marker block from active/catalog-router/SKILL.md if present.
		if router, ok := tree["active/catalog-router/SKILL.md"]; ok && router.Mode.IsRegular() {
			body := string(router.Data)
			if block, ok := ExtractManagedBlock(body); ok {
				return block, nil
			}
		}
		return "", errors.New("cannot render catalog map: no catalog-map cluster metadata found")
	}
	fmt.Fprintln(&b, RuleEnd)
	return b.String(), nil
}

// ExtractManagedBlock returns the exact <!-- catalog:begin --> ... <!-- catalog:end -->\n block
// if exactly one well-formed pair of markers exists.
func ExtractManagedBlock(text string) (string, bool) {
	if strings.Count(text, RuleBegin) != 1 || strings.Count(text, RuleEnd) != 1 {
		return "", false
	}
	start := strings.Index(text, RuleBegin)
	end := strings.Index(text, RuleEnd)
	if start < 0 || end < start {
		return "", false
	}
	block := text[start : end+len(RuleEnd)]
	if !strings.HasSuffix(block, "\n") {
		block += "\n"
	}
	return block, true
}

// ApplyManagedBlock updates or inserts the managed catalog block in existing rule content,
// preserving all user content outside markers byte-for-byte.
// Returns (updatedContent, changed, error). Fails on duplicate or malformed markers.
func ApplyManagedBlock(existing []byte, hasExisting bool, block string) ([]byte, bool, error) {
	if !strings.HasSuffix(block, "\n") {
		block += "\n"
	}
	if !hasExisting {
		return []byte(block), true, nil
	}
	text := string(existing)
	begins := strings.Count(text, RuleBegin)
	ends := strings.Count(text, RuleEnd)
	if begins > 1 || ends > 1 || begins != ends {
		return nil, false, errors.New("duplicate or mismatched catalog rule markers")
	}
	if begins == 0 {
		sep := "\n"
		if len(text) == 0 || strings.HasSuffix(text, "\n") {
			sep = ""
		}
		if len(text) > 0 && !strings.HasSuffix(text, "\n\n") {
			sep += "\n"
		}
		return []byte(text + sep + block), true, nil
	}
	start := strings.Index(text, RuleBegin)
	end := strings.Index(text, RuleEnd)
	if end < start {
		return nil, false, errors.New("catalog:end precedes catalog:begin")
	}
	afterEnd := end + len(RuleEnd)
	if afterEnd < len(text) && text[afterEnd] == '\n' {
		afterEnd++
	}
	updated := text[:start] + block + text[afterEnd:]
	if updated == text {
		return existing, false, nil
	}
	return []byte(updated), true, nil
}
