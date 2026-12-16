// Package eval runs routing assertions against the same index used by search.
// Suites are inert JSON. They cannot override roots, supply documents or run commands.
package eval

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/MyDum-bsu/agent-catalog/internal/index"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

type Suite struct {
	Name        string   `json:"name,omitempty"`
	RequiredIDs []string `json:"required_ids,omitempty"`
	Cases       []Case   `json:"cases"`
}

type Case struct {
	Name    string   `json:"name,omitempty"`
	Query   string   `json:"query"`
	Cluster string   `json:"cluster,omitempty"`
	Expect  string   `json:"expect,omitempty"`
	TopK    *int     `json:"top_k,omitempty"`
	Empty   bool     `json:"expect_empty,omitempty"`
	Exclude []string `json:"exclude,omitempty"`
}

type Result struct {
	Passed   int      `json:"passed"`
	Total    int      `json:"total"`
	Failures []string `json:"failures"`
}

func Parse(data []byte) (Suite, error) {
	var s Suite
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("[")) {
		data = append(append([]byte(`{"cases":`), data...), '}')
	}
	if err := schema.Decode(data, &s); err != nil {
		return Suite{}, err
	}
	if len(s.Cases) == 0 {
		return Suite{}, errors.New("suite requires at least one case")
	}
	for _, id := range s.RequiredIDs {
		if !schema.ValidID(id) {
			return Suite{}, errors.New("invalid required ID")
		}
	}
	for i := range s.Cases {
		if err := s.Cases[i].validate(); err != nil {
			return Suite{}, fmt.Errorf("case %d: %w", i+1, err)
		}
	}
	return s, nil
}

func (c Case) limit() int {
	if c.TopK == nil {
		return 1
	}
	return *c.TopK
}

func (c Case) validate() error {
	if strings.TrimSpace(c.Query) == "" || (c.Cluster != "" && !slices.Contains(schema.Clusters, c.Cluster)) {
		return errors.New("missing query or unknown cluster")
	}
	if c.Empty && (c.Expect != "" || len(c.Exclude) > 0 || c.TopK != nil) {
		return errors.New("expect_empty cannot be combined with a ranking assertion")
	}
	if !c.Empty && c.Expect == "" && len(c.Exclude) == 0 {
		return errors.New("expected expect, exclude or expect_empty")
	}
	if c.TopK != nil && c.Expect == "" {
		return errors.New("top_k requires expect")
	}
	if c.limit() < 1 || c.limit() > index.MaxLimit || slices.Contains(c.Exclude, c.Expect) {
		return errors.New("invalid top_k or contradictory assertion")
	}
	for _, id := range c.Exclude {
		if !schema.OneLine(id) {
			return errors.New("invalid excluded ID")
		}
	}
	return nil
}

func (s Suite) Run(idx *index.Index, records []schema.Record) (Result, error) {
	r := Result{Total: len(s.RequiredIDs) + len(s.Cases), Failures: []string{}}
	for _, id := range s.RequiredIDs {
		if slices.ContainsFunc(records, func(doc schema.Record) bool { return doc.Schema == schema.Version && doc.ID == id }) {
			r.Passed++
		} else {
			r.Failures = append(r.Failures, "missing package "+id)
		}
	}
	for n, c := range s.Cases {
		out, err := idx.Search(index.Request{Query: c.Query, Cluster: c.Cluster, Limit: index.MaxLimit})
		if err != nil {
			return Result{}, err
		}
		if issue := c.check(out.Results); issue != "" {
			r.Failures = append(r.Failures, fmt.Sprintf("case %d: %s", n+1, issue))
		} else {
			r.Passed++
		}
	}
	return r, nil
}

func (c Case) check(results []index.Result) string {
	if c.Empty && len(results) > 0 {
		return "expected no results, got " + results[0].ID
	}
	found := c.Expect == ""
	for n, r := range results {
		if slices.Contains(c.Exclude, r.ID) {
			return "unexpected result " + r.ID
		}
		if n < c.limit() && c.Expect == r.ID {
			found = true
		}
	}
	if !found {
		first := "(none)"
		if len(results) > 0 {
			first = results[0].ID
		}
		return fmt.Sprintf("expected %s in top %d, first %s", c.Expect, c.limit(), first)
	}
	return ""
}
