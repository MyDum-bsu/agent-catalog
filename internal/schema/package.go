package schema

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Record includes the public text of one wrapper or one standalone note.
// A resource may be read but never becomes a second searchable document.
type Record struct {
	Manifest
	Path        string
	Body        string
	Description string
	Resources   []string
	Digest      string
}

func (r Record) Readiness(host string) string {
	if len(r.Runtime.Hosts) > 0 && host != "" && !slices.Contains(r.Runtime.Hosts, host) {
		return "wrong-host"
	}
	switch r.Runtime.Kind {
	case "none", "":
		return "instructions-only"
	case "tool":
		return "needs-binding"
	default:
		return "needs-prepare"
	}
}

// VerifyFiles never fetches a source. External files are verified by prepare,
// and cannot be satisfied by similarly named files in the wrapper.
func (m Manifest) VerifyFiles(files Tree) error {
	s := m.Source
	root := files
	if s.Mode == "vendor" {
		root = files.Sub("vendor")
		if err := s.verifyVendor(root); err != nil {
			return err
		}
	} else if _, ok := files["vendor"]; ok || len(files.Sub("vendor")) != 0 {
		return errors.New("vendor subtree without vendor source")
	}
	if s.Mode == "external" {
		return nil
	}
	for _, name := range s.Notices {
		if !root.Has(name) || len(root[name].Data) == 0 {
			return fmt.Errorf("missing or empty notice %q", name)
		}
	}
	if lock := m.Runtime.Lock; lock != "" {
		if !root.Has(lock) || fmt.Sprintf("%x", sha256.Sum256(root[lock].Data)) != m.Runtime.SHA256 {
			return errors.New("runtime lock missing or sha256 mismatch")
		}
	}
	return nil
}

func (s Source) verifyVendor(root Tree) error {
	if !root.Has(s.Entry) {
		return errors.New("missing vendor entry")
	}
	var names []string
	for _, name := range root.Names() {
		if root.Has(name) {
			names = append(names, name)
		}
	}
	expected := slices.Clone(s.Include)
	slices.Sort(expected)
	if !slices.Equal(expected, names) {
		return errors.New("vendor include must match every file exactly")
	}
	if root.Digest() != s.SHA256 {
		return errors.New("vendor sha256 mismatch")
	}
	return nil
}

// Exact returns the direct match priority. Standalone notes also have an
// unambiguous, canonical cluster-relative path.
func (r Record) Exact(query string) int {
	if r.Schema == 0 && (query == r.Path || query == strings.TrimPrefix(r.Path, "library/")) {
		return 3
	}
	n := Normalize(query)
	if n != "" && n == Normalize(r.ID) {
		return 2
	}
	for _, alias := range r.Aliases {
		if n != "" && n == Normalize(alias) {
			return 1
		}
	}
	return 0
}
