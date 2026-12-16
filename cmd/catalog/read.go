package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/MyDum-bsu/agent-catalog/internal/eval"
	"github.com/MyDum-bsu/agent-catalog/internal/index"
	"github.com/MyDum-bsu/agent-catalog/internal/lint"
	"github.com/MyDum-bsu/agent-catalog/internal/runtime"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

func hostRole() string {
	if host := os.Getenv("CATALOG_HOST"); host != "" {
		return host
	}
	name, _ := os.Hostname()
	switch name {
	case "cloud-worker", "cloud-hub", "laptop":
		return strings.TrimPrefix(name, "cloud-")
	}
	return ""
}

func (c *cli) json(v any) int {
	if err := json.NewEncoder(c.out).Encode(v); err != nil {
		return c.fail(unavailable, err)
	}
	return 0
}

func (c *cli) search(query, cluster string, limit int, asJSON bool) int {
	if cluster != "" && !schema.ValidID(cluster) {
		return c.fail(usageError, "invalid cluster")
	}
	records, err := lint.Read(c.tree)
	if err != nil {
		return c.fail(integrity, err)
	}
	idx, err := index.Open(c.root, records)
	if err != nil {
		return c.fail(integrity, err)
	}
	defer idx.Close()
	res, err := idx.Search(index.Request{Query: query, Cluster: cluster, Limit: limit, Host: hostRole()})
	if err != nil {
		return c.fail(usageError, err)
	}
	if asJSON {
		return c.json(res)
	}
	fmt.Fprintf(c.out, "Root: %s\nSearch %q -> %d result(s) [%s]\n", c.root, query, len(res.Results), res.Engine)
	for _, r := range res.Results {
		fmt.Fprintf(c.out, "  %s [%s] %s\n    %s\n    %s\n", r.ID, r.Readiness, r.Entry, r.Summary, r.Snippet)
	}
	return 0
}

func lookup(records []schema.Record, key string) (schema.Record, error) {
	var chosen schema.Record
	best := 0
	ambiguous := false
	for _, r := range records {
		score := r.Exact(key)
		if score > best {
			chosen, best, ambiguous = r, score, false
		} else if score == best && score > 0 {
			ambiguous = true
		}
	}
	if best == 0 {
		// Colliding note stems are replaced with cluster-relative IDs
		// during discovery. Explain how to disambiguate the old stem.
		normalized := schema.Normalize(key)
		for _, r := range records {
			if r.Schema == 0 && strings.Contains(r.ID, "/") && schema.Normalize(strings.TrimSuffix(path.Base(r.Path), path.Ext(r.Path))) == normalized {
				ambiguous = true
				break
			}
		}
		if !ambiguous {
			return schema.Record{}, errors.New("no matching entry")
		}
	}
	if ambiguous {
		return schema.Record{}, errors.New("ambiguous entry, use a cluster-relative note path")
	}
	return chosen, nil
}

func (c *cli) show(key, resource string, asPath bool) int {
	if asPath && resource != "" || strings.TrimSpace(key) == "" {
		return c.fail(usageError, "show requires an ID and at most one of --resource and --path")
	}
	records, err := lint.Read(c.tree)
	if err != nil {
		return c.fail(integrity, err)
	}
	r, err := lookup(records, key)
	if err != nil {
		return c.fail(notFound, err)
	}
	if asPath {
		fmt.Fprintln(c.out, filepath.Join(c.root, r.Path))
		return 0
	}
	if resource != "" {
		return c.resource(r, resource)
	}
	pin := r.Source.Commit
	if pin == "" {
		pin, err = index.Revision(records)
		if err != nil {
			return c.fail(integrity, err)
		}
	}
	origin := strings.TrimSpace(r.Source.Mode + " " + r.Source.Repo)
	rr, readiness := runtime.FindReadiness(r, c.root, hostRole(), "")
	resources := slices.Clone(r.Resources)
	if rr != nil && len(rr.ExternalResources) > 0 {
		for _, er := range rr.ExternalResources {
			if !slices.Contains(resources, er) {
				resources = append(resources, er)
			}
		}
		slices.Sort(resources)
	}
	fmt.Fprintf(c.out, "ID: %s\nOrigin: %s\nPin: %s\nReadiness: %s\nResources: %s\n\n",
		r.ID, origin, pin, readiness, strings.Join(resources, ", "))
	return c.write(c.tree[r.Path].Data)
}

func (c *cli) resource(r schema.Record, name string) int {
	if !schema.ValidPath(name) {
		return c.fail(integrity, "unsafe resource path")
	}
	if !slices.Contains(r.Resources, name) {
		if r.Source.Mode == "external" {
			data, err := runtime.ReadExternalResource(r, c.root, hostRole(), "", name)
			if err != nil {
				return c.fail(exitCodeFor(err), err)
			}
			return c.write(data)
		}
		return c.fail(notFound, "resource is not listed in the package index")
	}
	data := c.tree[path.Join(path.Dir(r.Path), name)].Data
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return c.fail(integrity, "resource is not text")
	}
	return c.write(data)
}

func (c *cli) write(data []byte) int {
	if _, err := c.out.Write(data); err != nil {
		return c.fail(unavailable, err)
	}
	return 0
}

func (c *cli) list(cluster string) int {
	if cluster != "" && !schema.ValidPath(cluster) {
		return c.fail(usageError, "invalid cluster")
	}
	if _, err := lint.Read(c.tree); err != nil {
		return c.fail(integrity, err)
	}
	dir := path.Join("library", cluster)
	name := dir + "/INDEX.md"
	if c.tree.Has(name) {
		fmt.Fprintln(c.out, strings.TrimRight(string(c.tree[name].Data), " \n\r\t"))
		return 0
	}
	if cluster == "" || !c.tree[dir].Mode.IsDir() {
		return c.fail(notFound, "index or cluster not found")
	}
	for _, p := range c.tree.Names() {
		if strings.HasPrefix(p, dir+"/") && c.tree.Has(p) {
			fmt.Fprintln(c.out, strings.TrimPrefix(p, "library/"))
		}
	}
	return 0
}

func (c *cli) lint(opts lint.Options) int {
	r := lint.Check(c.tree, opts)
	fmt.Fprintf(c.out, "catalog lint: %d active skills, %d records, %d/400 expanded tokens (o200k_base)\n", r.Active, len(r.Records), r.Tokens)
	for _, msg := range r.Errors {
		fmt.Fprintln(c.errOut, "  ERROR:", msg)
	}
	if len(r.Errors) > 0 {
		fmt.Fprintf(c.errOut, "FAILED (%d errors)\n", len(r.Errors))
		return integrity
	}
	fmt.Fprintln(c.out, "PASS (0 errors)")
	return 0
}

func (c *cli) evaluate(name string, asJSON bool) int {
	if name == "" {
		return c.fail(usageError, "eval requires --suite PATH")
	}
	f, err := schema.ReadFile(name)
	if err != nil {
		return c.fail(unavailable, err)
	}
	if err := lint.CheckFile(filepath.Base(name), f); err != nil {
		return c.fail(integrity, err)
	}
	s, err := eval.Parse(f.Data)
	if err != nil {
		return c.fail(usageError, err)
	}
	records, err := lint.Read(c.tree)
	if err != nil {
		return c.fail(integrity, err)
	}
	idx, err := index.Open(c.root, records)
	if err != nil {
		return c.fail(integrity, err)
	}
	defer idx.Close()
	report, err := s.Run(idx, records)
	if err != nil {
		return c.fail(usageError, err)
	}
	if asJSON {
		if code := c.json(report); code != 0 {
			return code
		}
	} else {
		fmt.Fprintf(c.out, "catalog eval: %d/%d passed\n", report.Passed, report.Total)
		for _, failure := range report.Failures {
			fmt.Fprintln(c.errOut, failure)
		}
	}
	if report.Passed != report.Total {
		return integrity
	}
	return 0
}
