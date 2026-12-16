// Package schema defines the portable, non-executable catalog format.
package schema

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

const Version = 2

// Map order is part of the public startup contract.
var Clusters = []string{"writing", "design", "research", "academic", "ops", "media", "inbox"}

type Manifest struct {
	Schema    int      `json:"schema"`
	ID        string   `json:"id"`
	Tier      string   `json:"tier"`
	Cluster   string   `json:"cluster"`
	Discovery string   `json:"discovery"`
	Version   string   `json:"version"`
	Entry     string   `json:"entry"`
	Summary   string   `json:"summary"`
	Aliases   []string `json:"aliases"`
	Tags      Tags     `json:"tags"`
	Source    Source   `json:"source"`
	Runtime   Runtime  `json:"runtime"`
	Network   string   `json:"network"`
	Effects   string   `json:"effects"`
}

type Tags struct {
	EN []string `json:"en"`
	RU []string `json:"ru"`
}

type Source struct {
	Mode    string   `json:"mode"`
	License string   `json:"license"`
	Notices []string `json:"notices"`
	Repo    string   `json:"repo,omitempty"`
	Commit  string   `json:"commit,omitempty"`
	Tree    string   `json:"tree,omitempty"`
	Entry   string   `json:"entry,omitempty"`
	Include []string `json:"include,omitzero"`
	SHA256  string   `json:"sha256,omitempty"`
}

type Runtime struct {
	Kind     string              `json:"kind"`
	Requires []string            `json:"requires"`
	Lock     string              `json:"lock,omitempty"`
	SHA256   string              `json:"sha256,omitempty"`
	Commands map[string][]string `json:"commands"`
	Hosts    []string            `json:"hosts"`
}

var (
	idPattern         = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	semver            = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-([0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*))?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)
	gitID             = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
	hash              = regexp.MustCompile(`^[0-9a-f]{64}$`)
	pythonInterpreter = regexp.MustCompile(`(?i)^python([23](\.[0-9]+)*)?(\s*[<>=!~].+)?$`)
)

func ValidID(s string) bool { return len(s) <= 64 && idPattern.MatchString(s) }

func ValidPath(s string) bool {
	return fs.ValidPath(s) && s != "." && !strings.ContainsAny(s, "\\:") &&
		strings.IndexFunc(s, unicode.IsControl) < 0
}

func OneLine(s string) bool {
	return utf8.ValidString(s) && strings.TrimSpace(s) != "" &&
		strings.IndexFunc(s, unicode.IsControl) < 0 && !strings.ContainsAny(s, "\u2028\u2029")
}

func validVersion(s string) bool {
	if _, err := time.Parse(time.DateOnly, s); err == nil {
		return true
	}
	parts := semver.FindStringSubmatch(s)
	if parts == nil {
		return false
	}
	for _, v := range strings.Split(parts[5], ".") {
		if len(v) > 1 && v[0] == '0' && strings.Trim(v, "0123456789") == "" {
			return false
		}
	}
	return true
}

func Fold(s string) string {
	return cases.Fold().String(norm.NFKC.String(s))
}

// Normalize is shared by uniqueness checks, exact lookup and full text search.
func Normalize(s string) string {
	s = strings.ReplaceAll(Fold(s), "ё", "е")
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	}), " ")
}

// Decode also rejects null, which would otherwise silently become a Go zero
// value. JSON v2 rejects duplicate names, invalid UTF-8 and case variants.
func Decode(data []byte, dst any) error {
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	for {
		t, err := dec.ReadToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if t.Kind() == 'n' {
			return errors.New("null is not a catalog value")
		}
	}
	return json.Unmarshal(data, dst, json.RejectUnknownMembers(true))
}

func Parse(data []byte) (Manifest, error) {
	var m Manifest
	if err := Decode(data, &m); err != nil {
		return Manifest{}, err
	}
	return m, m.validate()
}

func (m Manifest) validate() error {
	switch {
	case m.Schema != Version:
		return errors.New("schema must be the integer 2")
	case !ValidID(m.ID):
		return errors.New("invalid id")
	case m.Tier != "library" && m.Tier != "active":
		return errors.New("invalid tier")
	case !slices.Contains(Clusters, m.Cluster):
		return errors.New("unknown cluster")
	case m.Discovery != "search" && (m.Discovery != "explicit" || m.Tier != "library"):
		return errors.New("invalid discovery policy")
	case !validVersion(m.Version):
		return errors.New("version must be SemVer or YYYY-MM-DD")
	case m.Entry != "SKILL.md":
		return errors.New("entry must be SKILL.md")
	case !OneLine(m.Summary):
		return errors.New("summary must be a nonempty line")
	case m.Network != "deny" && m.Network != "explicit":
		return errors.New("invalid network policy")
	case m.Effects != "read" && m.Effects != "workspace" && m.Effects != "confirm":
		return errors.New("invalid effects policy")
	case m.Aliases == nil || !unique(append([]string{m.ID}, m.Aliases...), Normalize):
		return errors.New("missing, empty or conflicting aliases")
	case len(m.Tags.EN) == 0 || len(m.Tags.RU) == 0 || !unique(m.Tags.EN, Normalize) || !unique(m.Tags.RU, Normalize):
		return errors.New("tags.en and tags.ru must each contain unique nonempty terms")
	}
	return errors.Join(m.Source.validate(), m.Runtime.validate())
}

func unique(values []string, key func(string) string) bool {
	seen := make(map[string]bool)
	for _, s := range values {
		k := key(s)
		if !OneLine(s) || k == "" || seen[k] {
			return false
		}
		seen[k] = true
	}
	return values != nil
}

func validPaths(paths []string) bool {
	return unique(paths, Fold) && !slices.ContainsFunc(paths, func(s string) bool { return !ValidPath(s) })
}

func (s Source) validate() error {
	if !OneLine(s.License) || !validPaths(s.Notices) {
		return errors.New("source requires a license and a notices array of relative paths")
	}
	if s.Mode != "vendor" && (s.Include != nil || s.SHA256 != "") {
		return errors.New("include and sha256 require vendor mode")
	}
	switch s.Mode {
	case "local":
		if s.Repo != "" || s.Commit != "" || s.Tree != "" || s.Entry != "" {
			return errors.New("local sources are pinned by the release")
		}
		return nil
	case "external", "vendor":
		if s.Mode == "vendor" && (len(s.Include) == 0 || !validPaths(s.Include) || !hash.MatchString(s.SHA256)) {
			return errors.New("vendor requires exact include paths and sha256")
		}
	default:
		return errors.New("invalid source.mode")
	}
	u, err := url.Parse(s.Repo)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.Trim(u.Path, "/") == "" {
		return errors.New("source.repo must be an HTTPS repository URL")
	}
	if !gitID.MatchString(s.Commit) || !gitID.MatchString(s.Tree) || len(s.Commit) != len(s.Tree) {
		return errors.New("source requires full commit and tree object IDs")
	}
	if !ValidPath(s.Entry) || len(s.Notices) == 0 {
		return errors.New("foreign sources require a relative entry and license files")
	}
	return nil
}

func (r Runtime) validate() error {
	if !unique(r.Requires, Fold) || r.Commands == nil || !unique(r.Hosts, Fold) {
		return errors.New("runtime requires requires, commands and hosts collections")
	}
	switch r.Kind {
	case "none":
		if len(r.Requires)+len(r.Commands)+len(r.Hosts) != 0 || r.Lock != "" || r.SHA256 != "" {
			return errors.New("runtime none requires empty collections and no lock")
		}
		return nil
	case "uv", "node", "go", "python", "tool":
	default:
		return errors.New("invalid runtime.kind")
	}
	needsLock := r.Kind == "uv" || r.Kind == "node" || r.Kind == "go"
	if r.Kind == "python" {
		needsLock = slices.ContainsFunc(r.Requires, func(s string) bool { return !pythonInterpreter.MatchString(s) })
	}
	if (needsLock || r.Lock != "" || r.SHA256 != "") && (!ValidPath(r.Lock) || !hash.MatchString(r.SHA256)) {
		return errors.New("runtime requires a relative lock and sha256")
	}
	for _, host := range r.Hosts {
		if host != "worker" && host != "hub" && host != "laptop" {
			return errors.New("unknown runtime host")
		}
	}
	for op, argv := range r.Commands {
		if !ValidID(op) || len(argv) == 0 || strings.ContainsAny(argv[0], " \t") {
			return errors.New("runtime commands require operation IDs and nonempty argv arrays")
		}
		for i, arg := range argv {
			if !OneLine(arg) {
				return fmt.Errorf("invalid command argument %d", i)
			}
		}
	}
	return nil
}
