package lint

import (
	"errors"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

var (
	fence  = regexp.MustCompile("(?s)```.*?```|~~~.*?~~~")
	inline = regexp.MustCompile("`[^`\\n]+`")
	// Like the v1 gate, scan the whole document. A link label can be
	// empty (including images without alt text) or span several lines.
	link  = regexp.MustCompile(`\[[^\]]*\]\(([^)]+)\)|(?m)^[ \t]{0,3}\[[^\]\n]+\]:\s*([^ \n]+)`)
	title = regexp.MustCompile(`\s+("[^"\n]*"|'[^'\n]*')$`)
)

type links struct {
	from      map[string]map[string]bool
	summaries map[string]string
}

func (l links) contains(from, to string) bool { return l.from[from][to] }

// The independent Python gate treats other destinations as literal paths.
func v1Local(raw string) bool {
	return raw != "" && !strings.HasPrefix(raw, "#") && !strings.HasPrefix(raw, "http://") &&
		!strings.HasPrefix(raw, "https://") && !strings.HasPrefix(raw, "mailto:")
}

func resolveLink(from, target string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" || strings.HasPrefix(target, "#") {
		return "", nil
	}
	u, err := url.Parse(target)
	if err != nil {
		return "", errors.New("invalid link")
	}
	switch u.Scheme {
	case "http", "https", "mailto":
		return "", nil
	case "":
	default:
		return "", errors.New("unsupported link scheme")
	}
	if u.Host != "" || strings.HasPrefix(u.Path, "/") || strings.Contains(u.Path, "\\") {
		return "", errors.New("absolute link")
	}
	name := path.Join(path.Dir(from), u.Path)
	if !schema.ValidPath(name) {
		return "", errors.New("link escapes repository")
	}
	// Require the same literal local filename the independent v1
	// Python gate resolves, even when URL decoding would recover it.
	if raw, _, _ := strings.Cut(target, "#"); raw != u.Path {
		return "", errors.New("nonportable local link")
	}
	if strings.HasPrefix(from, "active/") {
		parts := strings.SplitN(from, "/", 3)
		if !strings.HasPrefix(name, "active/"+parts[1]+"/") {
			return "", errors.New("link escapes active skill")
		}
	}
	return name, nil
}

func (c *checker) readLinks(name string, data []byte) {
	text := fence.ReplaceAllString(string(data), "")
	index := path.Base(name) == "INDEX.md"
	var summaries map[string]string
	if index {
		c.links.from[name] = make(map[string]bool)
		summaries = tableSummaries(text)
	}
	for _, m := range link.FindAllStringSubmatch(inline.ReplaceAllString(text, ""), -1) {
		raw := strings.TrimSpace(m[1] + m[2])
		target := title.ReplaceAllString(raw, "")
		if strings.HasPrefix(target, "<") && strings.HasSuffix(target, ">") {
			target = target[1 : len(target)-1]
		}
		to, err := resolveLink(name, target)
		if err != nil {
			c.problem(name, "%v", err)
			continue
		}
		if m[1] != "" && c.tree.Has("scripts/lint.py") && v1Local(raw) && (target != raw || to == "") {
			c.problem(name, "use a plain local link without angle brackets or titles for scripts/lint.py")
			continue
		}
		if to == "" {
			continue
		}
		if _, found := c.tree[to]; !found {
			c.problem(name, "broken link to %s", to)
			continue
		}
		if index && m[1] != "" {
			c.links.from[name][to] = true
			if summary := summaries[m[1]]; summary != "" {
				c.links.summaries[to] = summary
			}
		}
	}
}

// Keep inline code in the displayed summary, but never interpret it as
// evidence that an index links to a file.
func tableSummaries(text string) map[string]string {
	summaries := make(map[string]string)
	for line := range strings.SplitSeq(text, "\n") {
		if summary := tableSummary(line); summary != "" {
			for _, m := range link.FindAllStringSubmatch(inline.ReplaceAllString(line, ""), -1) {
				summaries[m[1]] = summary
			}
		}
	}
	return summaries
}

func tableSummary(line string) string {
	if !strings.HasPrefix(line, "|") {
		return ""
	}
	var text []string
	for cell := range strings.SplitSeq(line, "|") {
		if s := strings.TrimSpace(cell); s != "" && !link.MatchString(s) {
			text = append(text, strings.ReplaceAll(s, "`", ""))
		}
	}
	return strings.Join(text[:min(2, len(text))], " - ")
}
