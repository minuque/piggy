package contextview

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
)

type toolSchema struct {
	Type        json.RawMessage `json:"type"`
	Description string          `json:"description"`
	Enum        []any           `json:"enum"`
	Const       any             `json:"const"`
	Items       *toolSchema     `json:"items"`
	AnyOf       []*toolSchema   `json:"anyOf"`
	OneOf       []*toolSchema   `json:"oneOf"`
	Properties  json.RawMessage `json:"properties"`
	Required    []string        `json:"required"`
}

type toolDef struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  *toolSchema `json:"parameters"`
	InputSchema *toolSchema `json:"input_schema"`
}

type toolProp struct {
	name   string
	schema *toolSchema
}

func (sc *toolSchema) props() []toolProp {
	if sc == nil || len(sc.Properties) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(sc.Properties))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil
	}
	var out []toolProp
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return out
		}
		var child toolSchema
		if err := dec.Decode(&child); err != nil {
			return out
		}
		out = append(out, toolProp{t.(string), &child})
	}
	return out
}

func (sc *toolSchema) typeName() string {
	if sc == nil {
		return "any"
	}
	if len(sc.Enum) > 0 {
		vals := make([]string, len(sc.Enum))
		for i, v := range sc.Enum {
			b, _ := json.Marshal(v)
			vals[i] = string(b)
		}
		return strings.Join(vals, " | ")
	}
	if sc.Const != nil {
		b, _ := json.Marshal(sc.Const)
		return string(b)
	}
	if alts := append(sc.AnyOf, sc.OneOf...); len(alts) > 0 {
		names := make([]string, len(alts))
		for i, a := range alts {
			names[i] = a.typeName()
		}
		return strings.Join(names, " | ")
	}
	var types []string
	if json.Unmarshal(sc.Type, &types) != nil {
		var one string
		if json.Unmarshal(sc.Type, &one) == nil && one != "" {
			types = []string{one}
		}
	}
	if len(types) == 1 && types[0] == "array" && sc.Items != nil {
		return sc.Items.typeName() + "[]"
	}
	if len(types) == 0 {
		return "any"
	}
	return strings.Join(types, " | ")
}

func mdCell(v string) string {
	v = strings.Join(strings.Fields(v), " ")
	return strings.ReplaceAll(v, "|", `\|`)
}

func mdCode(v string) string {
	fence := "`"
	for strings.Contains(v, fence) {
		fence += "`"
	}
	if strings.HasPrefix(v, "`") || strings.HasSuffix(v, "`") {
		return fence + " " + v + " " + fence
	}
	return fence + v + fence
}

func appendToolRows(b *strings.Builder, sc *toolSchema, prefix string) {
	for sc != nil && sc.Items != nil && len(sc.Properties) == 0 {
		sc = sc.Items
		if prefix != "" {
			prefix += "[]"
		}
	}
	if sc == nil {
		return
	}
	for _, p := range sc.props() {
		name := p.name
		if prefix != "" {
			name = prefix + "." + p.name
		}
		cell := mdCell(mdCode(name))
		for _, r := range sc.Required {
			if r == p.name {
				cell += " *" + locales.ContextToolRequired() + "*"
				break
			}
		}
		b.WriteString("| " + cell + " | " + mdCell(mdCode(p.schema.typeName())) + " | " + mdCell(p.schema.Description) + " |\n")
		appendToolRows(b, p.schema, name)
	}
}

func toolDocMarkdown(content string) (string, bool) {
	var def toolDef
	if json.Unmarshal([]byte(content), &def) != nil || def.Name == "" {
		return "", false
	}
	params := def.Parameters
	if params == nil {
		params = def.InputSchema
	}
	var b strings.Builder
	b.WriteString(def.Description)
	var rows strings.Builder
	appendToolRows(&rows, params, "")
	if rows.Len() > 0 {
		b.WriteString("\n\n| " + locales.ContextToolParameter() + " | " + locales.ContextToolType() + " | " + locales.ContextToolDescription() + " |\n|---|---|---|\n")
		b.WriteString(rows.String())
	}
	return b.String(), true
}
