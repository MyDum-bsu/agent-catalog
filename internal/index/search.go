package index

import (
	"cmp"
	"errors"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

const (
	DefaultLimit = 5
	MaxLimit     = 20
)

type Request struct {
	Query   string
	Cluster string
	Limit   int
	Host    string
}

type Response struct {
	Schema   int      `json:"schema"`
	Revision string   `json:"revision"`
	Engine   string   `json:"engine"`
	Results  []Result `json:"results"`
}

type Result struct {
	ID        string   `json:"id"`
	Cluster   string   `json:"cluster"`
	Summary   string   `json:"summary"`
	Matched   []string `json:"matched"`
	Snippet   string   `json:"snippet"`
	Entry     string   `json:"entry"`
	Readiness string   `json:"readiness"`
}

type phraseGroup struct {
	cluster string
	terms   []string
}

var phrases = []phraseGroup{
	{"writing", []string{"очеловечить", "humanize Russian", "humanizer ru"}},
	{"writing", []string{"канцелярит", "bureaucratic prose"}},
	{"design", []string{"презентация", "slide deck"}},
	{"ops", []string{"история сессий", "session recall"}},
}

var fieldNames = [...]string{"id", "aliases", "tags", "summary", "body"}
var weights = [...]int{12, 9, 6, 3, 1}

func fields(r schema.Record) [5]string {
	norm := func(items []string) string {
		var words []string
		for _, item := range items {
			words = append(words, schema.Normalize(item))
		}
		// Keep adjacent array elements from looking like a single phrase.
		return strings.Join(words, "  ")
	}
	f := [5]string{schema.Normalize(r.ID), norm(r.Aliases)}
	if r.Discovery != "explicit" {
		f[2] = norm(slices.Concat(r.Tags.EN, r.Tags.RU))
		f[3] = schema.Normalize(r.Summary)
		f[4] = schema.Normalize(r.Body)
	}
	return f
}

type query struct {
	raw        string
	normalized string
	terms      []string
	expansions map[string][]string
}

func parseQuery(raw string) query {
	q := query{raw: strings.TrimSpace(raw), normalized: schema.Normalize(raw), expansions: make(map[string][]string)}
	// A calculation is not an intent. Preserve numeric IDs and mixed
	// searches such as tool versions, but never route on bare operands.
	if !schema.ValidID(q.raw) && strings.ContainsAny(q.raw, "+-*/=×÷−") && strings.IndexFunc(q.raw, unicode.IsLetter) < 0 {
		return q
	}
	for _, term := range strings.Fields(q.normalized) {
		if !slices.Contains(q.terms, term) {
			q.terms = append(q.terms, term)
		}
		if len(q.terms) == 16 {
			break
		}
	}
	count := 0
	for _, group := range phrases {
		if !slices.ContainsFunc(group.terms, func(p string) bool { return contains(q.normalized, schema.Normalize(p)) }) {
			continue
		}
		for _, p := range group.terms {
			p = schema.Normalize(p)
			if count < 16 && !contains(q.normalized, p) && !slices.Contains(q.expansions[group.cluster], p) {
				q.expansions[group.cluster] = append(q.expansions[group.cluster], p)
				count++
			}
		}
	}
	return q
}

func contains(text, phrase string) bool {
	return occurrences(text, phrase, true) != 0
}

// Follow the same token boundaries in the linear fallback as in MATCH.
func occurrences(text, phrase string, firstOnly bool) int {
	if phrase == "" {
		return 0
	}
	n := 0
	for {
		i := strings.Index(text, phrase)
		if i < 0 {
			return n
		}
		end := i + len(phrase)
		if (i == 0 || text[i-1] == ' ') && (end == len(text) || text[end] == ' ') {
			n++
			if firstOnly {
				return n
			}
		}
		// Advance to the next word, including overlapping phrases.
		_, text, _ = strings.Cut(text[i:], " ")
	}
}

// Only normalized literal phrases can reach MATCH. SQL and FTS syntax supplied
// in the user's query has no special meaning.
func (idx *Index) scores(terms []string) (map[int]float64, error) {
	expr := `"` + strings.Join(terms, `" OR "`) + `"`
	rows, err := idx.db.Query(`SELECT rowid, bm25(skills,12,9,6,3,1) FROM skills WHERE skills MATCH ?`, expr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	scores := make(map[int]float64)
	for rows.Next() {
		var id int
		var score float64
		if err := rows.Scan(&id, &score); err != nil {
			return nil, err
		}
		if id < 1 || id > len(idx.docs) {
			return nil, errors.New("invalid cache row")
		}
		scores[id-1] = score
	}
	return scores, rows.Err()
}

func (idx *Index) candidates(q query) (map[int]float64, error) {
	scores, err := idx.scores(q.terms)
	if err != nil {
		return nil, err
	}
	for cluster, extra := range q.expansions {
		more, err := idx.scores(slices.Concat(q.terms, extra))
		if err != nil {
			return nil, err
		}
		for i, score := range more {
			if idx.docs[i].record.Cluster == cluster {
				scores[i] = score
			}
		}
	}
	return scores, nil
}

type hit struct {
	result   Result
	priority int
	coverage int
	score    float64
}

func (idx *Index) Search(req Request) (Response, error) {
	if req.Limit < 1 || req.Limit > MaxLimit || strings.TrimSpace(req.Query) == "" || !utf8.ValidString(req.Query) {
		return Response{}, errors.New("a nonempty query and limit of 1–20 are required")
	}
	q := parseQuery(req.Query)
	out := Response{Schema: schema.Version, Revision: idx.revision, Engine: "linear", Results: []Result{}}
	var scores map[int]float64
	if idx.db != nil {
		var err error
		if len(q.terms) > 0 {
			scores, err = idx.candidates(q)
		}
		if err == nil {
			out.Engine = "fts5"
		}
	}
	var hits []hit
	for i, d := range idx.docs {
		if req.Cluster != "" && req.Cluster != d.record.Cluster {
			continue
		}
		exact := d.record.Exact(q.raw)
		if d.record.Discovery == "explicit" && exact == 0 {
			continue
		}
		score, found := scores[i]
		if scores != nil && !found && exact == 0 {
			continue
		}
		h := d.rank(q, exact, req.Host)
		if len(h.result.Matched) == 0 && exact == 0 {
			continue
		}
		if scores != nil {
			h.score = score
		}
		hits = append(hits, h)
	}
	slices.SortFunc(hits, func(a, b hit) int {
		return cmp.Or(cmp.Compare(b.priority, a.priority), cmp.Compare(b.coverage, a.coverage),
			cmp.Compare(a.score, b.score), strings.Compare(a.result.ID, b.result.ID), strings.Compare(a.result.Entry, b.result.Entry))
	})
	for _, h := range hits[:min(len(hits), req.Limit)] {
		out.Results = append(out.Results, h.result)
	}
	return out, nil
}

func (d document) rank(q query, exact int, host string) hit {
	r := d.record
	h := hit{result: Result{ID: r.ID, Cluster: r.Cluster, Summary: r.Summary, Entry: r.Path, Readiness: r.Readiness(host)}}
	if exact > 0 {
		h.priority = exact + 1
	}
	terms := slices.Concat(q.terms, q.expansions[r.Cluster])
	covered := make(map[string]bool)
	source := r.Summary
	for i, field := range d.fields {
		if i < 4 && contains(field, q.normalized) {
			h.priority = max(h.priority, 1)
		}
		hitField := false
		for j, term := range terms {
			count := occurrences(field, term, false)
			if count == 0 {
				continue
			}
			if j < len(q.terms) {
				covered[term] = true
			}
			hitField = true
			h.score -= float64(weights[i] * count)
		}
		if hitField {
			h.result.Matched = append(h.result.Matched, fieldNames[i])
			if i == 4 && (path.Ext(r.Path) == ".md" || path.Ext(r.Path) == ".txt") {
				source = r.Body
			}
		}
	}
	if exact == 3 {
		h.result.Matched = append(h.result.Matched, "entry")
	}
	h.coverage = len(covered)
	h.result.Snippet = snippet(source, terms)
	return h
}

func snippet(text string, terms []string) string {
	// A single line avoids leaking adjacent sections into a compact result.
	for line := range strings.SplitSeq(text, "\n") {
		normalized := schema.Normalize(line)
		if slices.ContainsFunc(terms, func(term string) bool { return contains(normalized, term) }) {
			text = line
			break
		}
	}
	text = strings.Join(strings.FieldsFunc(text, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }), " ")
	runes := []rune(text)
	return string(runes[:min(len(runes), 160)])
}
