package lint

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	"github.com/MyDum-bsu/agent-catalog/internal/tokenizer"
)

const (
	begin     = "<!-- catalog:begin -->"
	end       = "<!-- catalog:end -->"
	intro     = `Find reusable skills before answering or assuming absence. Run catalog search "<intent>" then catalog show <id>. Read the full match.`
	router    = "active/catalog-router/SKILL.md"
	maxTokens = 400
)

var comment = regexp.MustCompile(`<!--\s*catalog-map\s+(\{[^\r\n]*?\})\s*-->`)

type Hint struct {
	Cluster string `json:"cluster"`
	RU      string `json:"hint_ru"`
	EN      string `json:"hint_en"`
	Example string `json:"example_id,omitempty"`
}

func (h Hint) Valid() bool {
	for _, v := range []string{h.RU, h.EN} {
		if !schema.OneLine(v) || v != strings.TrimSpace(v) || strings.ContainsAny(v, "<>[]\x60*_~|") {
			return false
		}
	}
	return slices.Contains(schema.Clusters, h.Cluster)
}

func (c *checker) checkRouter(entry, id string) {
	data := c.tree[entry].Data
	if entry != router && (bytes.Contains(data, []byte(begin)) || bytes.Contains(data, []byte(end))) {
		c.problem(entry, "unexpected catalog map outside catalog-router")
	}
	if !strings.HasSuffix(id, "-router") {
		return
	}
	n := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	limit := 70
	if c.opts.AllowLegacyV1 && !c.tree.Has(path.Dir(entry)+"/catalog.json") {
		limit = 80
	}
	if n > limit {
		c.problem(entry, "%d lines exceed router limit %d", n, limit)
	}
}

func (c *checker) startup() {
	strict := !c.opts.AllowLegacyV1 || c.tree.Has("active/catalog-router/catalog.json")
	if strict {
		want := []string{"catalog-router", "design-router", "sdlc-router"}
		if !slices.Equal(slices.Sorted(maps.Keys(c.active)), want) {
			c.problem("active", "expected exactly catalog-router, design-router and sdlc-router")
		}
	} else if c.Active > 12 {
		c.problem("active", "more than 12 active skills")
	}

	var block string
	if strict || bytes.Contains(c.tree[router].Data, []byte(begin)) {
		block = c.render()
		body := string(c.tree[router].Data)
		if strings.Count(body, begin) != 1 || strings.Count(body, end) != 1 ||
			!strings.Contains("\n"+body, "\n"+block) {
			c.problem(router, "missing, duplicate or stale rendered catalog map")
		}
	}
	home, err := os.UserHomeDir()
	if err != nil || !path.IsAbs(home) {
		c.problem("active", "cannot expand skill paths")
		return
	}
	listings := serialize(c.active, home)
	c.Tokens = c.budget("startup", block+listings, maxTokens)
	if strict {
		c.budget("map", block, 100)
		c.budget("listings", listings, 200)
	}
}

func (c *checker) budget(part, text string, limit int) int {
	n, err := tokenizer.Count(text)
	if err != nil {
		c.problem("active", "tokenization failed: %v", err)
	} else if n > limit {
		c.problem("active", "%s budget exceeded: %d > %d expanded tokens", part, n, limit)
	}
	return n
}

func serialize(active map[string]string, home string) string {
	var rows strings.Builder
	for _, id := range slices.Sorted(maps.Keys(active)) {
		location := path.Join(home, ".agents", "skills", id, "SKILL.md")
		fmt.Fprintf(&rows, "<skill><name>%s</name><description>", id)
		xml.EscapeText(&rows, []byte(active[id]))
		rows.WriteString("</description><location>")
		xml.EscapeText(&rows, []byte(location))
		rows.WriteString("</location></skill>\n")
	}
	return rows.String()
}

func (c *checker) render() string {
	var b strings.Builder
	fmt.Fprintln(&b, begin)
	fmt.Fprintln(&b, intro)
	for _, cluster := range schema.Clusters {
		name := "library/" + cluster + "/INDEX.md"
		text := string(c.tree[name].Data)
		matches := comment.FindAllStringSubmatch(text, -1)
		if len(matches) != 1 || strings.Count(text, "catalog-map") != 1 {
			c.problem(name, "expected one catalog-map comment")
			continue
		}
		var h Hint
		if err := schema.Decode([]byte(matches[0][1]), &h); err != nil || h.Cluster != cluster || !h.Valid() {
			c.problem(name, "invalid catalog-map metadata")
			continue
		}
		fmt.Fprintf(&b, "%s %s %s", cluster, h.RU, h.EN)
		if h.Example != "" {
			if !slices.ContainsFunc(c.Records, func(r schema.Record) bool {
				return r.Schema == 2 && r.ID == h.Example && r.Cluster == cluster && r.Discovery == "search"
			}) {
				c.problem(name, "missing or explicit-only catalog-map example")
			}
			fmt.Fprintf(&b, " → %s", h.Example)
		}
		b.WriteByte('\n')
	}
	fmt.Fprintln(&b, end)
	return b.String()
}
