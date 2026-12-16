package index

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/MyDum-bsu/agent-catalog/internal/lint"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

func fixture(t *testing.T) []schema.Record {
	t.Helper()
	dir, err := schema.OpenDir("../../testdata/schema2-valid")
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	tree, err := schema.Snapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	records, err := lint.Read(tree)
	if err != nil {
		t.Fatal(err)
	}
	return records
}

func openTest(t *testing.T, records []schema.Record) *Index {
	t.Helper()
	idx, err := Open(t.TempDir(), records)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := idx.Close(); err != nil {
			t.Error(err)
		}
	})
	return idx
}

func result(t *testing.T, idx *Index, q, cluster, engine string) Response {
	t.Helper()
	r, err := idx.Search(Request{Query: q, Cluster: cluster, Limit: DefaultLimit})
	if err != nil || r.Engine != engine || r.Schema != 2 || r.Revision == "" {
		t.Fatalf("query %q: engine=%q, schema=%d, err=%v", q, r.Engine, r.Schema, err)
	}
	return r
}

func TestRouting(t *testing.T) {
	for _, engine := range []string{"fts5", "linear"} {
		t.Run(engine, func(t *testing.T) {
			cache := t.TempDir()
			if engine == "linear" {
				cache = filepath.Join(cache, "unavailable")
				if err := os.WriteFile(cache, nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("XDG_CACHE_HOME", cache)
			idx := openTest(t, fixture(t))
			want := "avoid-ai-writing-russian"
			for _, q := range []string{"очеловечить", "humanizer RU", "aiw_ru", "avoid-ai-writing-russian", "убрать ИИ-стиль", "remove AI style", "канцелярит", "нейросетевые штампы", "humanize Russian", "ＡＩＷ＿ＲＵ", "bureaucratic prose"} {
				r := result(t, idx, q, "", engine)
				if len(r.Results) == 0 || r.Results[0].ID != want || len(r.Results[0].Matched) == 0 {
					t.Errorf("query %q: %+v", q, r.Results)
				}
			}
			for _, q := range []string{"contractions", "tone", "restrained diction", "zzzzzznomatch", "omissions", "2 + 2"} {
				if r := result(t, idx, q, "", engine); len(r.Results) != 0 || r.Results == nil {
					t.Errorf("unexpected %q: %+v", q, r.Results)
				}
			}
			for q, want := range map[string]string{"apply a formal voice": "sdlc-router", `" OR (NEAR * ^)`: "catalog-router"} {
				// "a" and "or" are literal words in the routers. Neither
				// syntax nor an embedded alias may reveal the explicit skill.
				if r := result(t, idx, q, "", engine); len(r.Results) != 1 || r.Results[0].ID != want {
					t.Errorf("unexpected literal matches for %q: %+v", q, r.Results)
				}
			}
			for q, want := range map[string]string{"formal voice": "tone-mode", "tone-mode": "tone-mode", "edit English prose": "english-editor", "inbox/service-guide.md": "service-guide", "standard stack": "service-guide"} {
				if r := result(t, idx, q, "", engine); len(r.Results) == 0 || r.Results[0].ID != want {
					t.Errorf("expected %s for %q: %+v", want, q, r.Results)
				}
			}
			if r := result(t, idx, "humanizer ru", "design", engine); len(r.Results) != 0 {
				t.Error("cluster filter ignored")
			}
			if idx.db != nil {
				var count int
				if err := idx.db.QueryRow("SELECT count(*) FROM skills WHERE skills MATCH 'contractions OR omissions'").Scan(&count); err != nil || count != 0 {
					t.Fatalf("private body or resource in FTS: %v, %d", err, count)
				}
			}
		})
	}
}

func TestLiteralTokenCounts(t *testing.T) {
	for _, tc := range []struct {
		text, phrase string
		count        int
	}{
		{"edit editor editing edited edit", "edit", 2},
		{"text text text", "text text", 2},
		{"word  boundary", "word boundary", 0},
		{"нужен текст", "тек", 0},
		{"word", "", 0},
	} {
		if got := occurrences(tc.text, tc.phrase, false); got != tc.count {
			t.Errorf("occurrences(%q,%q) = %d, want %d", tc.text, tc.phrase, got, tc.count)
		}
	}
}

func TestRanking(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	makeDoc := func(id, summary, body string) schema.Record {
		return schema.Record{Manifest: schema.Manifest{ID: id, Summary: summary, Cluster: "ops"}, Path: "library/ops/" + id + ".md", Body: body}
	}
	records := []schema.Record{
		makeDoc("c", "one two", ""),
		makeDoc("b", "", "two one"),
		makeDoc("a", "", "two one"),
		makeDoc("d", "", "one"),
		makeDoc("one-two", "", ""),
		makeDoc("e", "", strings.Repeat("Проверка ёлки ", 100)),
	}
	records[3].Aliases = []string{"after alias"}
	idx := openTest(t, records)
	r := result(t, idx, "one two", "", "fts5")
	var ids []string
	for _, item := range r.Results {
		ids = append(ids, item.ID)
	}
	if !slices.Equal(ids, []string{"one-two", "c", "a", "b", "d"}) {
		t.Fatalf("ranked %v", ids)
	}
	if a := result(t, idx, "ЕЛКИ", "", "fts5"); len(a.Results) != 1 || utf8.RuneCountInString(a.Results[0].Snippet) > 160 || !utf8.ValidString(a.Results[0].Snippet) {
		t.Error(a)
	}
	for _, q := range []Request{{Query: "", Limit: 1}, {Query: "one", Limit: 0}, {Query: "x", Limit: 21}} {
		if _, err := idx.Search(q); err == nil {
			t.Error("invalid request accepted")
		}
	}
	if n := len(parseQuery("0 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16").terms); n != 16 {
		t.Errorf("term limit = %d", n)
	}
}

func TestCacheIntegrityAndRevision(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	docs := fixture(t)
	idx := openTest(t, docs)
	rev := result(t, idx, "editor", "", "fts5").Revision
	if err := idx.Close(); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(cache, "agent-catalog", rev, "fts.db")
	if err := os.WriteFile(file, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	result(t, openTest(t, docs), "editor", "", "fts5")
	docs[0].Body += " newword"
	changed := openTest(t, docs)
	if r := result(t, changed, "newword", "", "fts5"); len(r.Results) != 1 || r.Revision == rev {
		t.Fatalf("stale cache: %+v", r)
	}
	if err := changed.db.Close(); err != nil {
		t.Fatal(err)
	}
	if r := result(t, changed, "newword", "", "linear"); len(r.Results) != 1 {
		t.Error("lost fallback")
	}
}

func TestConcurrentPublish(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	records := fixture(t)
	root := t.TempDir()
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			idx, err := Open(root, records)
			if err != nil {
				t.Error(err)
				return
			}
			defer idx.Close()
			r, err := idx.Search(Request{Query: "aiw_ru", Limit: 1})
			if err != nil || r.Engine != "fts5" || len(r.Results) != 1 {
				t.Errorf("concurrent search: %+v, %v", r, err)
			}
		})
	}
	wg.Wait()
}

func TestLogicalCacheDamage(t *testing.T) {
	for name, damage := range map[string]string{
		"stale rows": "UPDATE skills SET tags=''",
		// Keep the original tag column (c2), but lose its search postings.
		"missing postings": `CREATE TEMP TABLE original AS SELECT id,c2 FROM skills_content;
			UPDATE skills SET tags='';
			UPDATE skills_content SET c2=(SELECT c2 FROM original WHERE original.id=skills_content.id)`,
	} {
		t.Run(name, func(t *testing.T) {
			cache := t.TempDir()
			t.Setenv("XDG_CACHE_HOME", cache)
			records := fixture(t)
			idx := openTest(t, records)
			file := filepath.Join(cache, "agent-catalog", idx.revision, "fts.db")
			if err := idx.Close(); err != nil {
				t.Fatal(err)
			}
			db, err := sqlite(file, false)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err := db.Exec(damage); err != nil {
				t.Fatal(err)
			}
			var n int
			if err := db.QueryRow("SELECT count(*) FROM skills WHERE skills MATCH 'канцелярит'").Scan(&n); err != nil || n != 0 {
				t.Fatalf("failed to reproduce missing hit: %d, %v", n, err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			r := result(t, openTest(t, records), "канцелярит", "", "fts5")
			if len(r.Results) == 0 || r.Results[0].ID != "avoid-ai-writing-russian" {
				t.Fatalf("lost a result after cache repair: %+v", r)
			}
		})
	}
}
