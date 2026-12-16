package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/MyDum-bsu/agent-catalog/internal/lint"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

type addOptions struct {
	cluster, slug, summary, title, clusterSummary string
	hintRU, hintEN                                string
	file, dir, expected                           string
	stdin, update, noCommit                       bool
}

func (o *addOptions) flags(f *flag.FlagSet) {
	f.StringVar(&o.cluster, "cluster", "", "destination library cluster")
	f.StringVar(&o.slug, "slug", "", "package ID or note slug with optional extension")
	f.StringVar(&o.summary, "summary", "", "one-line summary")
	f.StringVar(&o.title, "title", "", "display title")
	f.StringVar(&o.clusterSummary, "cluster-summary", "", "description for a new cluster")
	f.StringVar(&o.hintRU, "hint-ru", "", "reviewed Russian hint for a new cluster")
	f.StringVar(&o.hintEN, "hint-en", "", "reviewed English hint for a new cluster")
	f.StringVar(&o.file, "file", "", "single note to import")
	f.StringVar(&o.dir, "dir", "", "directory with a reviewed wrapper and catalog.json")
	f.BoolVar(&o.stdin, "stdin", false, "read one note from stdin")
	f.BoolVar(&o.update, "update", false, "replace an existing entry with a matching digest")
	f.StringVar(&o.expected, "expected-digest", "", "current SHA-256 for --update")
	f.BoolVar(&o.noCommit, "no-commit", false, "leave validated changes unstaged")
}

var noteSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*(\.(md|txt|yaml|yml|py))?$`)

func (o addOptions) validate() error {
	if !slices.Contains(schema.Clusters, o.cluster) || !noteSlug.MatchString(o.slug) || (o.dir != "" && !schema.ValidID(o.slug)) {
		return errors.New("invalid cluster or slug")
	}
	if !schema.OneLine(o.summary) || (o.title != "" && !schema.OneLine(o.title)) || (o.clusterSummary != "" && !schema.OneLine(o.clusterSummary)) {
		return errors.New("provide a nonempty single-line summary and single-line titles")
	}
	count := 0
	for _, selected := range []bool{o.file != "", o.dir != "", o.stdin} {
		if selected {
			count++
		}
	}
	if count != 1 {
		return errors.New("select exactly one of --dir, --file or --stdin")
	}
	if o.update != (o.expected != "") {
		return errors.New("replacement requires --update and --expected-digest together")
	}
	return nil
}

type plan struct {
	tree     schema.Tree
	target   string
	paths    []string
	excluded []string
}

// Keep v1 checkouts usable. Once active migration has begun, neither
// status nor add may silently waive a missing manifest.
func checkoutOptions(tree schema.Tree) lint.Options {
	for name := range tree {
		if strings.HasPrefix(name, "active/") && path.Base(name) == "catalog.json" {
			return lint.Options{}
		}
	}
	return lint.Options{AllowLegacyV1: true}
}

func validateImport(tree schema.Tree) error {
	return lint.Check(tree, checkoutOptions(tree)).Err()
}

func (c *cli) add(o addOptions) int {
	p, err := c.plan(o)
	if err != nil {
		return c.fail(integrity, err)
	}
	if err := validateImport(p.tree); err != nil {
		return c.fail(integrity, err)
	}
	if checkoutOptions(p.tree).AllowLegacyV1 {
		fmt.Fprintln(c.out, "Catalog compatibility: legacy v1")
	}
	for _, name := range p.excluded {
		fmt.Fprintf(c.out, "Excluded: %s\n", name)
	}
	for _, name := range p.tree.Names() {
		if (name == p.target || strings.HasPrefix(name, p.target+"/")) && p.tree.Has(name) {
			fmt.Fprintf(c.out, "%s (%d bytes)\n", name, len(p.tree[name].Data))
		}
	}
	fmt.Fprintf(c.out, "Previous: %s\nDigest: %s\n", digest(c.tree, p.target), digest(p.tree, p.target))
	if len(p.paths) == 0 {
		fmt.Fprintln(c.out, "No changes.")
		return 0
	}
	if err := c.publish(p, o); err != nil {
		return c.fail(conflict, err)
	}
	fmt.Fprintln(c.out, "Added and linted:", p.target)
	return 0
}

func digest(t schema.Tree, name string) string {
	f, ok := t[name]
	if !ok {
		return ""
	}
	if f.Mode.IsDir() {
		return t.Sub(name).Digest()
	}
	return fmt.Sprintf("%x", sha256.Sum256(f.Data))
}

func (c *cli) plan(o addOptions) (plan, error) {
	name := o.slug
	cluster := "library/" + o.cluster
	pkg := o.dir != ""
	if !pkg && path.Ext(name) == "" {
		name += ".md"
	}
	target := cluster + "/" + name
	if f, ok := c.tree[cluster]; ok && !f.Mode.IsDir() {
		return plan{}, errors.New("cluster must be a directory")
	}
	if f, exists := c.tree[target]; exists {
		if !o.update || f.Mode.IsDir() != pkg || digest(c.tree, target) != o.expected {
			return plan{}, errors.New("existing target: --update and matching --expected-digest required")
		}
		if pkg && !c.tree.Has(target+"/SKILL.md") {
			return plan{}, errors.New("refusing to replace a non-package directory")
		}
	} else if o.update {
		return plan{}, errors.New("cannot update a missing entry")
	}
	p := plan{tree: maps.Clone(c.tree), target: target}
	if pkg {
		if err := p.importPackage(o); err != nil {
			return plan{}, err
		}
	} else {
		data, err := o.readNote(c.in)
		if err != nil {
			return plan{}, err
		}
		mode := fs.FileMode(0644)
		if o.update {
			mode = c.tree[target].Mode.Perm()
		}
		p.tree[target] = schema.File{Mode: mode, Data: data}
	}
	if err := p.index(o, name); err != nil {
		return plan{}, err
	}
	if err := p.collisions(); err != nil {
		return plan{}, err
	}
	// Publish a brand-new cluster in one rename, including its index.
	candidates := []string{target, cluster + "/INDEX.md", "library/INDEX.md"}
	if _, exists := c.tree[cluster]; !exists {
		candidates = []string{cluster, "library/INDEX.md"}
	}
	for _, name := range candidates {
		if digest(c.tree, name) != digest(p.tree, name) {
			p.paths = append(p.paths, name)
		}
	}
	return p, nil
}

func (o addOptions) readNote(in io.Reader) ([]byte, error) {
	var data []byte
	if o.stdin {
		var err error
		data, err = io.ReadAll(in)
		if err != nil {
			return nil, err
		}
	} else {
		f, err := schema.ReadFile(o.file)
		if err != nil {
			return nil, err
		}
		if err := lint.CheckFile(path.Base(o.file), f); err != nil {
			return nil, err
		}
		if f.Mode&0111 != 0 {
			return nil, errors.New("unreviewed executable")
		}
		data = f.Data
	}
	if len(bytes.TrimSpace(data)) == 0 || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, errors.New("a nonempty UTF-8 note is required")
	}
	if data[len(data)-1] != '\n' {
		data = append(data, '\n')
	}
	return data, nil
}

func (p *plan) importPackage(o addOptions) error {
	files, excluded, err := schema.Import(o.dir)
	if err != nil {
		return err
	}
	p.excluded = excluded
	if err := lint.CheckFile("catalog.json", files["catalog.json"]); err != nil {
		return err
	}
	m, err := schema.Parse(files["catalog.json"].Data)
	if err != nil {
		return err
	}
	if m.ID != o.slug || m.Cluster != o.cluster || m.Summary != o.summary || m.Tier != "library" || !files.Has("SKILL.md") {
		return errors.New("package must match the library cluster, slug and summary and include SKILL.md")
	}
	for name := range p.tree {
		if strings.HasPrefix(name, p.target+"/") {
			delete(p.tree, name)
		}
	}
	p.tree[p.target] = schema.File{Mode: fs.ModeDir}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", o.slug)
	for _, name := range files.Names() {
		if name == "INDEX.md" {
			continue
		}
		p.tree[p.target+"/"+name] = files[name]
		if files.Has(name) {
			fmt.Fprintf(&b, "- [%s](%s)\n", name, name)
		}
	}
	p.tree[p.target+"/INDEX.md"] = schema.File{Mode: 0644, Data: []byte(b.String())}
	return nil
}

func (p *plan) index(o addOptions, name string) error {
	const master = "library/INDEX.md"
	if !p.tree.Has(master) {
		return errors.New("missing library/INDEX.md")
	}
	cluster := "library/" + o.cluster
	idx := cluster + "/INDEX.md"
	if !p.tree.Has(idx) {
		h := lint.Hint{Cluster: o.cluster, RU: o.hintRU, EN: o.hintEN}
		if !h.Valid() {
			return errors.New("a new cluster requires --hint-ru and --hint-en")
		}
		raw, err := json.Marshal(h)
		if err != nil {
			return err
		}
		p.tree[cluster] = schema.File{Mode: fs.ModeDir}
		header := fmt.Sprintf("# %s\n\n<!-- catalog-map %s -->\n\n| Entry | Summary | File |\n|---|---|---|\n", o.cluster, raw)
		p.tree[idx] = schema.File{Mode: 0644, Data: []byte(header)}
	}
	m := p.tree[master]
	target := o.cluster + "/INDEX.md"
	if !bytes.Contains(m.Data, []byte("("+target+")")) {
		summary := o.clusterSummary
		if summary == "" {
			summary = "Entries for " + o.cluster + "."
		}
		line := fmt.Sprintf("| %s | [%s](%s) | %s |", o.cluster, target, target, cell(summary))
		m.Data = []byte(strings.TrimRight(string(m.Data), "\n") + "\n" + line + "\n")
		p.tree[master] = m
	}
	title := o.title
	if title == "" {
		title = strings.TrimSuffix(name, path.Ext(name))
	}
	if o.dir != "" {
		name += "/INDEX.md"
	}
	f := p.tree[idx]
	f.Data = upsert(f.Data, name, title, o.summary)
	p.tree[idx] = f
	return nil
}

func cell(v string) string { return strings.ReplaceAll(v, "|", "/") }

func upsert(data []byte, target, title, summary string) []byte {
	row := fmt.Sprintf("| %s | %s | [%s](%s) |", cell(title), cell(summary), target, target)
	bullet := fmt.Sprintf("- [%s](%s) — %s", cell(title), target, cell(summary))
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	table := false
	for i, line := range lines {
		isRow := strings.HasPrefix(strings.TrimSpace(line), "|")
		table = table || isRow
		if !strings.Contains(line, "("+target+")") {
			continue
		}
		switch {
		case isRow:
			lines[i] = row
		case strings.HasPrefix(line, "- ["):
			lines[i] = bullet
		default:
			return data
		}
		return []byte(strings.Join(lines, "\n") + "\n")
	}
	if !table {
		row = bullet
	}
	return []byte(strings.Join(append(lines, row), "\n") + "\n")
}

func (p *plan) collisions() error {
	seen := make(map[string]bool)
	for name := range p.tree {
		if strings.HasPrefix(name, "library/") {
			k := schema.Fold(name)
			if seen[k] {
				return fmt.Errorf("case-folded path collision: %s", name)
			}
			seen[k] = true
		}
	}
	return nil
}
