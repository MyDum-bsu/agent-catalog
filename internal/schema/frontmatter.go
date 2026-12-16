package schema

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

type Header struct {
	Name        string
	Description string
	Body        string
}

func Frontmatter(data []byte) (Header, error) {
	if !utf8.Valid(data) {
		return Header{}, errors.New("invalid UTF-8 in SKILL.md")
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return Header{}, errors.New("missing frontmatter")
	}
	raw, body, ok := strings.Cut(text[4:]+"\n", "\n---\n")
	if !ok {
		return Header{}, errors.New("unterminated frontmatter")
	}
	var doc yaml.Node
	dec := yaml.NewDecoder(strings.NewReader(raw))
	if err := dec.Decode(&doc); err != nil || len(doc.Content) != 1 || dec.Decode(new(yaml.Node)) != io.EOF {
		return Header{}, errors.New("invalid YAML frontmatter")
	}
	fields, err := mapping(doc.Content[0], true)
	if err != nil {
		return Header{}, err
	}
	h := Header{fields["name"], fields["description"], strings.TrimSuffix(body, "\n")}
	if !ValidID(h.Name) {
		return Header{}, errors.New("invalid frontmatter name")
	}
	if strings.TrimSpace(h.Description) == "" || utf8.RuneCountInString(h.Description) > 1024 {
		return Header{}, errors.New("description must be 1–1024 characters")
	}
	return h, nil
}

// Inspect YAML nodes before coercion. Tags, aliases and merge keys must not
// introduce hidden grants or turn numeric metadata into strings.
func mapping(n *yaml.Node, top bool) (map[string]string, error) {
	if n.Kind != yaml.MappingNode || n.Tag != "!!map" || n.Anchor != "" {
		return nil, errors.New("expected plain YAML mapping")
	}
	fields := make(map[string]string)
	for i := 0; i < len(n.Content); i += 2 {
		key, val := n.Content[i], n.Content[i+1]
		k := key.Value
		if key.Kind != yaml.ScalarNode || key.Tag != "!!str" || key.Anchor != "" || !OneLine(k) {
			return nil, errors.New("invalid frontmatter key")
		}
		if _, found := fields[k]; found {
			return nil, fmt.Errorf("duplicate frontmatter field %q", k)
		}
		if strings.EqualFold(k, "allowed-tools") {
			return nil, errors.New("allowed-tools is forbidden")
		}
		if top {
			switch k {
			case "metadata":
				if _, err := mapping(val, false); err != nil {
					return nil, fmt.Errorf("metadata: %w", err)
				}
				fields[k] = ""
				continue
			case "name", "description", "license", "compatibility":
			default:
				return nil, fmt.Errorf("unknown frontmatter field %q", k)
			}
		}
		if val.Kind != yaml.ScalarNode || val.Tag != "!!str" || val.Anchor != "" {
			return nil, fmt.Errorf("frontmatter field %q must be a string", k)
		}
		// Quoted YAML can decode to non-text controls, even when the
		// original bytes are printable. Preserve normal multiline headers.
		for _, r := range val.Value {
			if unicode.IsControl(r) && !strings.ContainsRune("\t\r\n", r) {
				return nil, fmt.Errorf("control character in frontmatter field %q", k)
			}
		}
		fields[k] = val.Value
	}
	return fields, nil
}
