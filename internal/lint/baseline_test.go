package lint

import (
	"os"
	"testing"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
)

func TestMain(m *testing.M) {
	// These tests only serialize HOME. Budget tests override this baseline
	// to exercise longer paths independently of the machine running Go.
	if err := os.Setenv("HOME", "/tmp"); err != nil {
		panic(err)
	}
	m.Run()
}

func snapshot(t *testing.T, dir string) schema.Tree {
	t.Helper()
	root, err := schema.OpenDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	tree, err := schema.Snapshot(root)
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestRepositoryCompatibility(t *testing.T) {
	r := Check(snapshot(t, "../.."), Options{AllowLegacyV1: true})
	t.Logf("%d active, %d tokens, %d records", r.Active, r.Tokens, len(r.Records))
	if err := r.Err(); err != nil {
		t.Fatal(err)
	}
}
