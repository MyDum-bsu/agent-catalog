package schema

import (
	"bytes"
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func sample(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/schema2-valid/library/writing/avoid-ai-writing-russian/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestRequiredAndExactFields(t *testing.T) {
	raw := sample(t)
	if _, err := Parse(raw); err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(raw, &object); err != nil {
		t.Fatal(err)
	}
	for k, val := range object {
		delete(object, k)
		b, err := json.Marshal(object)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Parse(b); err == nil {
			t.Errorf("accepted missing %s", k)
		}
		object[k] = val
	}
	for _, pair := range [][2]string{
		{`"schema": 2`, `"schema": 2, "schema": 2`},
		{`"schema": 2`, `"schema": 2.0`},
		{`"schema": 2`, `"Schema": 2`},
		{`"schema": 2`, `"schema": 2, "unknown": false`},
		{`"mode": "local"`, `"mode": "local", "mo\u0064e": "local"`},
		{`"mode": "local"`, `"mode": "local", "hidden": 42`},
		{`"notices": []`, `"notices": null`},
		{`"commands": {}`, `"commands": []`},
		{`"hosts": []`, `"hosts": null`},
		{`"requires": [],`, ""},
		{`"ru":`, `"fr":`},
		{`"aiw-ru"`, `"humanizer_ru"`},
		{`"aiw-ru"`, `"avoid_ai_writing_russian"`},
		{`"1.0.0"`, `"1.2.3-01"`},
		{`"1.0.0"`, `"2026-02-29"`},
		{`"search"`, `"implicit"`},
		{`"library"`, `"other"`},
		{`"writing"`, `"not-a-cluster"`},
		{`"SKILL.md"`, `"other.md"`},
		{`"read"`, `"admin"`},
		{`"deny"`, `"allow"`},
		{`"MIT"`, `""`},
		{`"MIT"`, "\"\xff\""},
		{`"MIT"`, `"unpaired \ud800"`},
		{`"Review and edit Russian prose."`, `"one\ntwo"`},
		{`"Review and edit Russian prose."`, `"   "`},
	} {
		mod := bytes.Replace(raw, []byte(pair[0]), []byte(pair[1]), 1)
		if bytes.Equal(raw, mod) {
			t.Fatalf("bad test input %s", pair[0])
		}
		if _, err := Parse(mod); err == nil {
			t.Errorf("accepted invalid replacement %q", pair)
		}
	}
	if _, err := Parse(append(raw, []byte("{}")...)); err == nil {
		t.Error("accepted two JSON documents")
	}
}

func TestSourceRuntimeAndReadiness(t *testing.T) {
	// Parse the pinned upstream example exactly as published in the proposal.
	doc, err := os.ReadFile("../../docs/SPEC_CATALOG_V2.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(doc), "```json\n")
	if !ok {
		t.Fatal("missing manifest example")
	}
	text, _, _ := strings.Cut(section, "\n```")
	m, err := Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	r := Record{Manifest: m}
	if r.Readiness("worker") != "needs-prepare" || r.Readiness("hub") != "wrong-host" {
		t.Error("bad host readiness")
	}
	if err := m.VerifyFiles(Tree{}); err != nil {
		t.Fatal(err)
	}
	r.Runtime.Kind = "tool"
	if r.Readiness("laptop") != "needs-binding" {
		t.Error("unverified tool reported ready")
	}
	for _, mutate := range []func(*Manifest){
		func(m *Manifest) { m.Source.Repo = "http://example.org/example" },
		func(m *Manifest) { m.Source.Commit = "abc123" },
		func(m *Manifest) { m.Source.Tree = "main" },
		func(m *Manifest) { m.Source.Notices = []string{} },
		func(m *Manifest) { m.Source.Entry = "../SKILL.md" },
		func(m *Manifest) { m.Source.Mode = "vendor" },
		func(m *Manifest) { m.Source.Mode = "remote" },
		func(m *Manifest) { m.Source.Include = []string{"other"} },
		func(m *Manifest) { m.Runtime.Kind = "none" },
		func(m *Manifest) { m.Runtime.Kind = "unknown" },
		func(m *Manifest) { m.Runtime.Hosts = []string{"desktop"} },
		func(m *Manifest) { m.Runtime.Lock = "/uv.lock" },
		func(m *Manifest) { m.Runtime.SHA256 = "bad" },
		func(m *Manifest) { m.Runtime.Commands = map[string][]string{"x": {}} },
		func(m *Manifest) { m.Runtime.Commands = map[string][]string{"x": {"call tool"}} },
		func(m *Manifest) { m.Runtime.Commands = map[string][]string{"x": {"cmd", "\n"}} },
		func(m *Manifest) { m.Discovery = "explicit"; m.Tier = "active" },
		func(m *Manifest) { m.ID = "Name" },
	} {
		copy := m
		mutate(&copy)
		if err := copy.validate(); err == nil {
			t.Errorf("accepted invalid manifest %+v", copy)
		}
	}
	m.Source = Source{Mode: "local", License: "MIT", Notices: []string{"LICENSE"}}
	m.Runtime.SHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("lock")))
	tree := Tree{"LICENSE": {Data: []byte("MIT")}}
	if err := m.VerifyFiles(tree); err == nil {
		t.Fatal("missing runtime lock accepted")
	}
	tree["uv.lock"] = File{Data: []byte("lock")}
	if err := m.VerifyFiles(tree); err != nil {
		t.Fatal(err)
	}
	tree["uv.lock"] = File{Data: []byte("changed")}
	if err := m.VerifyFiles(tree); err == nil {
		t.Error("changed lock accepted")
	}
	delete(tree, "LICENSE")
	if err := m.VerifyFiles(tree); err == nil || !strings.Contains(err.Error(), "notice") {
		t.Error("missing license accepted")
	}
}

func TestPortableHeader(t *testing.T) {
	raw := "---\r\nname: ru-editor\r\ndescription: >-\r\n  Review\r\n  prose.\r\nmetadata:\r\n  version: '1.0'\r\n---\r\nBody\n"
	h, err := Frontmatter([]byte(raw))
	if err != nil || h.Name != "ru-editor" || h.Description != "Review prose." || h.Body != "Body\n" {
		t.Fatalf("got %#v, %v", h, err)
	}
	for _, fields := range []string{
		"name: x\nname: y\ndescription: d",
		"name: x\ndescription: one\ndescription: two",
		"name: x\ndescription: 55",
		"name: x\ndescription: \"edit\\x01text\"",
		"name: x\ndescription: d\nmetadata: {label: \"\\e[31m\"}",
		"name: Bad_Name\ndescription: valid",
		"name: x\ndescription: d\nmetadata: {key: 12}",
		"name: x\ndescription: d\nmetadata: {allowed-tools: yes}",
		"name: x\ndescription: d\n'allowed-tools': user",
		"name: x\ndescription: d\nhooks: {}",
		"name: x\ndescription: d\n<<: {allowed-tools: yes}",
		"name: x\ndescription: &desc d\nlicense: *desc",
		"name: x\ndescription: " + strings.Repeat("я", 1025),
		"name: x\ndescription: d\n... \n--- \nallowed-tools: any",
	} {
		if _, err := Frontmatter([]byte("---\n" + fields + "\n---\ntext")); err == nil {
			t.Errorf("accepted invalid header %q", fields)
		}
	}
}

func TestNormalizationAndPaths(t *testing.T) {
	if got := Normalize("  ЁлКа..._Ｓtraße_cafe\u0301 - 東京！ "); got != "елка strasse café 東京" {
		t.Fatalf("normalized %q", got)
	}
	if !ValidID(strings.Repeat("a", 64)) || ValidID(strings.Repeat("a", 65)) {
		t.Error("incorrect ID length")
	}
	for _, s := range []string{"", ".", "..", "../test", "a//b", "a/./b", "C:\\test", "/absolute", "a\tb", "bad\npath", "nul\x00byte"} {
		if ValidPath(s) {
			t.Errorf("accepted path %q", s)
		}
	}
	for _, s := range []string{"1.2.3-rc.1+hash", "1.0.0", "2024-02-29"} {
		if !validVersion(s) {
			t.Errorf("rejected %s", s)
		}
	}
	r := Record{Manifest: Manifest{ID: "ru-editor", Aliases: []string{"ёлка"}, Schema: Version}, Path: "library/writing/ru-editor/SKILL.md"}
	if got := []int{r.Exact("ru_editor"), r.Exact("ЕЛКА"), r.Exact("editor"), r.Exact(r.Path)}; !slices.Equal(got, []int{2, 1, 0, 0}) {
		t.Errorf("priorities %v", got)
	}
}

func FuzzManifestRoundTrip(f *testing.F) {
	f.Add([]byte(`{"schema":2}`))
	f.Add([]byte{0xff})
	if data, err := os.ReadFile("../../testdata/schema2-valid/library/writing/english-editor/catalog.json"); err == nil {
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		m, err := Parse(raw)
		if err != nil {
			return
		}
		b, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Parse(b); err != nil {
			t.Errorf("cannot round trip: %v", err)
		}
	})
}

func TestPythonLocks(t *testing.T) {
	r := Runtime{Kind: "python", Hosts: []string{"worker"}, Commands: map[string][]string{"check": {"python", "check.py"}}}
	for _, v := range [][]string{{}, {"python>=3.12"}, {"python3"}} {
		r.Requires = v
		if err := r.validate(); err != nil {
			t.Fatalf("rejected stdlib-only Python %v: %v", v, err)
		}
	}
	for _, v := range [][]string{{"requests>=2"}, {"python-dateutil"}, {"python3", "numpy"}} {
		r.Requires = v
		if err := r.validate(); err == nil {
			t.Errorf("missing lock accepted for %v", v)
		}
	}
}
