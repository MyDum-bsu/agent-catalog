package eval

import (
	"testing"

	"github.com/MyDum-bsu/agent-catalog/internal/index"
	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

func TestRejectInvalid(t *testing.T) {
	for _, bad := range []string{
		`{}`, `[]`, `[{"query":"one"}]`, `[{"expect":"one"}]`,
		`[{"query":"a","query":"b","expect":"a"}]`,
		`[{"query":"a","expect":"a","expect_empty":true}]`,
		`[{"query":"a","expect":"a","top_k":21}]`,
		`[{"query":"a","expect":"a","top_k":-1}]`,
		`[{"query":"a","expect":"a","top_k":0}]`,
		`[{"query":"a","exclude":["a"],"top_k":2}]`,
		`[{"query":"a","expect":"a","exclude":["a"]}]`,
		`[{"query":"a","expect":"a","extra":"ignored"}]`,
		`[{"query":"a","cluster":"no-such-cluster","expect_empty":true}]`,
	} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("accepted invalid suite %q", bad)
		}
	}
}

func TestCaseResults(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	records := []schema.Record{{Manifest: schema.Manifest{ID: "first", Schema: 2, Summary: "lookup"}}, {Manifest: schema.Manifest{ID: "second", Schema: 2, Summary: "lookup"}}}
	idx, err := index.Open(t.TempDir(), records)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	s, err := Parse([]byte(`{"required_ids":["first","missing"],"cases":[
		{"query":"lookup","expect":"second","top_k":2},
		{"query":"lookup","expect":"second"},
		{"query":"lookup","exclude":["second"]},
		{"query":"lookup","expect_empty":true},
		{"query":"nothing","expect_empty":true}
	]}`))
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Run(idx, records)
	if err != nil || r.Passed != 3 || r.Total != 7 || len(r.Failures) != 4 {
		t.Fatalf("%+v, %v", r, err)
	}
}
