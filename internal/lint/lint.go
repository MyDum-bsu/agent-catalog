// Package lint validates a frozen catalog snapshot, including staged imports.
package lint

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

type Options struct {
	AllowLegacyV1        bool
	AllowLegacyLibraryV1 bool
}

type Report struct {
	Records []schema.Record
	Errors  []string
	Tokens  int
	Active  int
}

func (r Report) Err() error {
	if len(r.Errors) == 0 {
		return nil
	}
	return errors.New(strings.Join(r.Errors, "\n"))
}

type checker struct {
	Report
	opts     Options
	tree     schema.Tree
	links    links
	packages map[string]bool
	names    map[string]string
	active   map[string]string
	foreign  bool
	rejected map[string]bool
}

func (c *checker) problem(file, format string, args ...any) {
	msg := file + ": " + fmt.Sprintf(format, args...)
	if err := privateValue(msg); err != nil {
		msg = "redacted: " + err.Error()
	}
	c.Errors = append(c.Errors, msg)
}

func Check(t schema.Tree, opts Options) Report {
	c := inspect(t, opts, true)
	c.coverage()
	c.startup()
	slices.Sort(c.Errors)
	return c.Report
}

// Read validates public input and pins even during migration. It does not
// require a completed rollout or inspect unrelated repository documents.
func Read(t schema.Tree) ([]schema.Record, error) {
	c := inspect(t, Options{AllowLegacyV1: true}, false)
	return c.Records, c.Err()
}

func inspect(t schema.Tree, opts Options, full bool) *checker {
	c := &checker{
		opts: opts, tree: t, rejected: make(map[string]bool),
		links:    links{make(map[string]map[string]bool), make(map[string]string)},
		packages: make(map[string]bool), names: make(map[string]string), active: make(map[string]string),
	}
	names := t.Names()
	for _, name := range names {
		public := strings.HasPrefix(name, "active/") || strings.HasPrefix(name, "library/")
		if !full && !public && name != "docs/VENDOR_AUDIT.md" {
			continue
		}
		f := t[name]
		if err := CheckFile(name, f); err != nil {
			c.rejected[name] = true
			c.problem(name, "%v", err)
			continue
		}
		if public {
			c.discover(name, f)
		}
		if t.Has(name) && strings.EqualFold(path.Ext(name), ".md") {
			c.readLinks(name, f.Data)
		}
	}
	for _, name := range names {
		if c.packages[name] {
			c.skill(name)
		}
	}
	for _, name := range names {
		if strings.HasPrefix(name, "library/") && t.Has(name) && !c.inPackage(name) {
			c.note(name)
		}
	}
	c.resolveNoteIDs()
	if c.foreign && len(bytes.TrimSpace(t["docs/VENDOR_AUDIT.md"].Data)) == 0 {
		c.problem("docs/VENDOR_AUDIT.md", "required for vendor or external packages")
	}
	return c
}

func (c *checker) discover(name string, f schema.File) {
	parts := strings.Split(name, "/")
	active := parts[0] == "active"
	depth := 4
	if active {
		depth = 3
		if len(parts) == 2 {
			if f.Mode.IsDir() {
				c.packages[name] = true
				c.active[parts[1]] = ""
				c.Active++
			} else {
				c.problem(name, "only skill directories are allowed under active")
			}
		}
	}
	inVendor := len(parts) > depth && parts[depth-1] == "vendor"
	if inVendor && !c.tree.Has(strings.Join(parts[:depth-1], "/")+"/catalog.json") {
		c.problem(name, "vendor subtree requires a manifest")
	}
	if f.Mode.IsRegular() && !inVendor && f.Mode.Perm()&0111 != 0 {
		c.problem(name, "unreviewed executable")
	}
	base := path.Base(name)
	if base != "catalog.json" && (base != "SKILL.md" || inVendor) {
		return
	}
	if len(parts) != depth || !f.Mode.IsRegular() {
		c.problem(name, "misplaced %s", base)
		return
	}
	c.packages[path.Dir(name)] = true
}

func (c *checker) inPackage(name string) bool {
	parts := strings.SplitN(name, "/", 4)
	return len(parts) == 4 && c.packages[strings.Join(parts[:3], "/")]
}

func (c *checker) skill(dir string) {
	active := strings.HasPrefix(dir, "active/")
	id := path.Base(dir)
	entry, manifest := dir+"/SKILL.md", dir+"/catalog.json"
	if c.rejected[entry] || c.rejected[manifest] {
		return
	}
	h, err := schema.Frontmatter(c.tree[entry].Data)
	if err != nil {
		c.problem(entry, "%v", err)
	}
	if active {
		c.active[id] = h.Description
		c.checkRouter(entry, id)
	}
	if !schema.ValidID(id) {
		c.problem(dir, "invalid skill directory name")
	}
	files := c.tree.Sub(dir)
	var m schema.Manifest
	if c.tree.Has(manifest) {
		var parseErr error
		m, parseErr = schema.Parse(c.tree[manifest].Data)
		if parseErr != nil {
			c.problem(manifest, "%v", parseErr)
			return
		}
		c.validatePackage(dir, m, h, files)
	} else {
		if !(c.opts.AllowLegacyV1 || !active && c.opts.AllowLegacyLibraryV1) {
			c.problem(manifest, "missing catalog.json")
		}
		m = legacy(dir, h)
		if active && id != h.Name {
			c.problem(entry, "frontmatter name must match directory")
		}
	}
	c.register(dir, m)
	c.Records = append(c.Records, schema.Record{
		Manifest: m, Path: entry, Body: h.Body, Description: h.Description, Resources: c.resources(dir), Digest: files.Digest(),
	})
}

var activeClusters = map[string]string{
	"catalog-router": "ops", "design-router": "design", "sdlc-router": "ops", "bsu-cabinet": "academic",
}

func legacy(dir string, h schema.Header) schema.Manifest {
	id, tier, cluster := path.Base(dir), "library", path.Base(path.Dir(dir))
	if strings.HasPrefix(dir, "active/") {
		tier, cluster = "active", activeClusters[id]
	}
	m := schema.Manifest{
		Schema: 1, ID: id, Tier: tier, Cluster: cluster, Discovery: "search", Entry: "SKILL.md",
		Summary: strings.Join(strings.Fields(h.Description), " "), Source: schema.Source{Mode: "local"},
		Runtime: schema.Runtime{Kind: "none"},
	}
	if h.Name != "" && h.Name != id {
		m.Aliases = []string{h.Name}
	}
	return m
}

func (c *checker) validatePackage(dir string, m schema.Manifest, h schema.Header, files schema.Tree) {
	name := dir + "/catalog.json"
	tier, cluster, _ := strings.Cut(dir, "/")
	cluster, _, _ = strings.Cut(cluster, "/")
	if tier == "active" {
		cluster = activeClusters[m.ID]
	}
	if m.ID != path.Base(dir) || (h.Name != "" && h.Name != m.ID) || tier != m.Tier || cluster != m.Cluster {
		c.problem(name, "id, tier and cluster must match path and frontmatter name")
	}
	if m.Source.Mode != "local" {
		c.foreign = true
	}
	if err := m.VerifyFiles(files); err != nil {
		c.problem(name, "%v", err)
	}
}

func (c *checker) register(dir string, m schema.Manifest) {
	for _, name := range append([]string{m.ID}, m.Aliases...) {
		key := schema.Normalize(name)
		if other, ok := c.names[key]; ok {
			c.problem(dir, "duplicate ID or alias (also in %s)", other)
		}
		c.names[key] = dir
	}
}

func (c *checker) resources(dir string) []string {
	var names []string
	for name := range c.links.from[dir+"/INDEX.md"] {
		relative, inside := strings.CutPrefix(name, dir+"/")
		if !inside || !c.tree.Has(name) || relative == "SKILL.md" || relative == "INDEX.md" || relative == "catalog.json" {
			continue
		}
		names = append(names, relative)
	}
	slices.Sort(names)
	return names
}

func (c *checker) note(name string) {
	ext := path.Ext(name)
	if path.Base(name) == "INDEX.md" || !slices.Contains([]string{".md", ".txt", ".yaml", ".yml", ".py"}, strings.ToLower(ext)) {
		return
	}
	parts := strings.Split(name, "/")
	if len(parts) < 3 || !utf8.Valid(c.tree[name].Data) {
		return
	}
	id := strings.TrimSuffix(path.Base(name), ext)
	summary := c.links.summaries[name]
	if summary == "" {
		summary = id
	}
	c.Records = append(c.Records, schema.Record{
		Manifest: schema.Manifest{ID: id, Cluster: parts[1], Summary: summary, Tier: "library", Discovery: "search", Source: schema.Source{Mode: "local"}},
		Path:     name, Body: string(c.tree[name].Data),
	})
}

// Some existing notes share a stem with a skill (for example the design
// preset and skill named engineering-sketchnote). Keep both addressable.
func (c *checker) resolveNoteIDs() {
	count := make(map[string]int)
	for _, r := range c.Records {
		if r.Schema == 0 {
			count[schema.Normalize(r.ID)]++
		}
	}
	for i := range c.Records {
		r := &c.Records[i]
		if r.Schema != 0 {
			continue
		}
		key := schema.Normalize(r.ID)
		if count[key] > 1 || c.names[key] != "" {
			r.ID = strings.TrimPrefix(r.Path, "library/")
		}
	}
}

func (c *checker) coverage() {
	const master = "library/INDEX.md"
	if !c.tree.Has(master) {
		c.problem(master, "missing master index")
	}
	for _, name := range c.tree.Names() {
		if name == master || !strings.HasPrefix(name, "library/") {
			continue
		}
		parts := strings.Split(name, "/")
		if len(parts) == 2 && !c.tree[name].Mode.IsDir() {
			c.problem(name, "library files must be in a cluster")
			continue
		}
		cluster := "library/" + parts[1] + "/INDEX.md"
		if len(parts) == 2 && c.tree[name].Mode.IsDir() {
			if !slices.Contains(schema.Clusters, parts[1]) {
				c.problem(name, "unrecognized cluster")
			}
			if !c.tree.Has(cluster) || !c.links.contains(master, cluster) {
				c.problem(cluster, "missing cluster index or master link")
			}
			continue
		}
		if c.packages[name] && (!c.tree.Has(name+"/INDEX.md") || !c.links.contains(cluster, name+"/INDEX.md")) {
			c.problem(name, "missing package INDEX.md or cluster link")
		}
		if !c.tree.Has(name) || name == cluster {
			continue
		}
		if c.inPackage(name) {
			pkg := strings.Join(parts[:3], "/") + "/INDEX.md"
			if name != pkg && !c.links.contains(pkg, name) {
				c.problem(name, "not linked from package INDEX.md")
			}
			continue
		}
		if !c.indexed(name) {
			c.problem(name, "unindexed library file")
		}
	}
}

func (c *checker) indexed(name string) bool {
	// The nearest enclosing index owns the note. The library master
	// registers clusters and cannot stand in for a missing cluster link.
	for dir := path.Dir(name); dir != "library" && dir != "."; dir = path.Dir(dir) {
		from := dir + "/INDEX.md"
		if from != name && c.tree.Has(from) {
			return c.links.contains(from, name)
		}
	}
	return false
}
