package lint

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	"gopkg.in/yaml.v3"
)

// Report only a category and relative path, never a matching value.
var secrets = regexp.MustCompile(strings.Join([]string{
	`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`,
	`\b(gh[pousr]_|github_pat_)[A-Za-z0-9_]{20,}`,
	`\bsk-(proj-|ant-)?[A-Za-z0-9_-]{20,}`,
	`\bAIza[0-9A-Za-z_-]{35}`,
	`\b(AKIA|ASIA)[0-9A-Z]{16}`,
	`\bxox[baprs]-[0-9A-Za-z-]{15,}`,
	`\b[0-9]{8,11}:AA[0-9A-Za-z_-]{30,}`,
	`(?i)\b(bearer\s+|(?:[a-z0-9]+[_-])*(?:api[_-]?key|secret[_-]?key|(?:access)?token|passw(?:or)?d|secret)["']?\s*[:=]\s*["']?)[A-Za-z0-9._+/=-]{12,}`,
	`(?i)https?://[^/\s:@]+:[^/\s@]+@`,
}, "|"))

var personal = regexp.MustCompile(`(?i)(?:/(?:home|users|root)/[^/\s]+|[a-z]:[\\/]+users[\\/]+[^\\/\s]+|\b[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}\b)`)

func forbidden(name string) bool {
	b := strings.ToLower(path.Base(name))
	return strings.HasPrefix(b, ".env.") || slices.Contains([]string{
		".env", ".netrc", ".npmrc", "id_rsa", "id_ed25519", "id_ecdsa", "credentials.json", "cookies.json",
	}, b) || slices.Contains([]string{".pem", ".key", ".p12", ".pfx"}, path.Ext(b))
}

func privateValue(value string) error {
	if secrets.MatchString(value) {
		return errors.New("possible secret")
	}
	if personal.MatchString(value) {
		return errors.New("personal path or email")
	}
	return nil
}

// CheckFile checks both the bytes on disk and values as a client would
// see them after decoding. Never echo a value in a hygiene diagnostic.
func CheckFile(name string, f schema.File) error {
	if forbidden(name) {
		return errors.New("forbidden credential filename")
	}
	if err := privateValue(name); err != nil {
		return err
	}
	if f.Mode.IsDir() {
		return nil
	}
	ext := strings.ToLower(path.Ext(name))
	if bytes.IndexByte(f.Data, 0) >= 0 || !utf8.Valid(f.Data) {
		if slices.Contains([]string{".md", ".json", ".yaml", ".yml", ".txt", ".toml", ".sh", ".py"}, ext) {
			return errors.New("invalid UTF-8 text")
		}
		return nil
	}
	if err := privateValue(string(f.Data)); err != nil {
		return err
	}
	if ext == ".json" && bytes.Contains(f.Data, []byte{'\\'}) {
		dec := jsontext.NewDecoder(bytes.NewReader(f.Data))
		for {
			tok, err := dec.ReadToken()
			if err != nil {
				break // Structural errors are reported by the schema parser.
			}
			if tok.Kind() == '"' {
				if err := privateValue(tok.String()); err != nil {
					return err
				}
			}
		}
	}
	// Fixture headers become catalog input only when lint is pointed at
	// that fixture. The file and secret checks above cover every tree.
	if ext == ".md" && !strings.HasPrefix(name, "testdata/") && bytes.HasPrefix(f.Data, []byte("---")) {
		var doc yaml.Node
		if yaml.NewDecoder(bytes.NewReader(f.Data)).Decode(&doc) == nil {
			return checkYAML(&doc)
		}
	}
	return nil
}

func checkYAML(n *yaml.Node) error {
	for i, child := range n.Content {
		if n.Kind == yaml.MappingNode && i%2 == 0 && strings.EqualFold(child.Value, "allowed-tools") {
			return errors.New("allowed-tools is forbidden")
		}
		if err := checkYAML(child); err != nil {
			return err
		}
	}
	return privateValue(n.Value)
}
