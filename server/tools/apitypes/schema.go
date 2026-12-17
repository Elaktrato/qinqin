package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

// From the rendered TypeScript to JSON Schema: the OpenAPI document's
// schemas are read back from the types the emitter wrote, so both outputs
// follow the one set of encoding rules (ts.go), overrides included.
//
// The grammar is the emitter's own: string, number, boolean, null, unknown,
// never, void; Record<string, T>; T[]; tuples [A, B]; object literals with
// optional (?) members ending in ";" (the last one may end with the "}"); unions joined by " | "; parentheses;
// and interface names.

type tsParser struct {
	src string
	pos int
}

// tsSchema parses one rendered type into a JSON Schema; ref turns an
// interface name into its schema reference.
func tsSchema(src string, ref func(name string) map[string]any) (map[string]any, error) {
	p := &tsParser{src: src}
	s, err := p.union(ref)
	if err != nil {
		return nil, err
	}
	p.space()
	if p.pos != len(p.src) {
		return nil, fmt.Errorf("unexpected %q at %d in %q", p.src[p.pos:], p.pos, src)
	}
	return s, nil
}

func (p *tsParser) space() {
	for p.pos < len(p.src) && unicode.IsSpace(rune(p.src[p.pos])) {
		p.pos++
	}
}

// eat consumes tok when it comes next.
func (p *tsParser) eat(tok string) bool {
	p.space()
	if strings.HasPrefix(p.src[p.pos:], tok) {
		p.pos += len(tok)
		return true
	}
	return false
}

func (p *tsParser) expect(tok string) error {
	if !p.eat(tok) {
		return fmt.Errorf("want %q at %d in %q", tok, p.pos, p.src)
	}
	return nil
}

// word reads an identifier.
func (p *tsParser) word() string {
	p.space()
	start := p.pos
	for p.pos < len(p.src) {
		r := rune(p.src[p.pos])
		if r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			p.pos++
			continue
		}
		break
	}
	return p.src[start:p.pos]
}

// quoted reads a '...' member name (propName's quoting).
func (p *tsParser) quoted() (string, error) {
	var b strings.Builder
	for p.pos++; p.pos < len(p.src); p.pos++ {
		c := p.src[p.pos]
		switch {
		case c == '\\' && p.pos+1 < len(p.src):
			p.pos++
			b.WriteByte(p.src[p.pos])
		case c == '\'':
			p.pos++
			return b.String(), nil
		default:
			b.WriteByte(c)
		}
	}
	return "", fmt.Errorf("unterminated name in %q", p.src)
}

func (p *tsParser) union(ref func(string) map[string]any) (map[string]any, error) {
	var alts []map[string]any
	for {
		s, err := p.postfix(ref)
		if err != nil {
			return nil, err
		}
		alts = append(alts, s)
		if !p.eat("|") {
			break
		}
	}
	return anyOf(alts), nil
}

func (p *tsParser) postfix(ref func(string) map[string]any) (map[string]any, error) {
	s, err := p.primary(ref)
	if err != nil {
		return nil, err
	}
	for {
		save := p.pos
		if p.eat("[") && p.eat("]") {
			s = map[string]any{"type": "array", "items": s}
			continue
		}
		p.pos = save
		return s, nil
	}
}

func (p *tsParser) primary(ref func(string) map[string]any) (map[string]any, error) {
	p.space()
	switch {
	case p.eat("("):
		s, err := p.union(ref)
		if err != nil {
			return nil, err
		}
		return s, p.expect(")")
	case p.eat("{"):
		return p.object(ref)
	case p.eat("["):
		var items []any
		for !p.eat("]") {
			s, err := p.union(ref)
			if err != nil {
				return nil, err
			}
			items = append(items, s)
			p.eat(",")
		}
		return map[string]any{"type": "array", "prefixItems": items, "minItems": len(items), "maxItems": len(items)}, nil
	}
	w := p.word()
	switch w {
	case "":
		return nil, fmt.Errorf("want a type at %d in %q", p.pos, p.src)
	case "string", "number", "boolean", "null":
		return map[string]any{"type": w}, nil
	case "unknown":
		return map[string]any{}, nil
	case "never", "void":
		return map[string]any{"not": map[string]any{}}, nil
	case "Record":
		if err := p.expect("<"); err != nil {
			return nil, err
		}
		if k := p.word(); k != "string" {
			return nil, fmt.Errorf("a Record key %q in %q", k, p.src)
		}
		if err := p.expect(","); err != nil {
			return nil, err
		}
		v, err := p.union(ref)
		if err != nil {
			return nil, err
		}
		if err := p.expect(">"); err != nil {
			return nil, err
		}
		if _, never := v["not"]; never {
			return map[string]any{"type": "object", "additionalProperties": false}, nil
		}
		return map[string]any{"type": "object", "additionalProperties": v}, nil
	}
	return ref(w), nil
}

// object reads the members of an object literal, after its "{".
func (p *tsParser) object(ref func(string) map[string]any) (map[string]any, error) {
	props := &orderedProps{vals: map[string]any{}}
	var required []string
	for !p.eat("}") {
		p.space()
		var name string
		if p.pos < len(p.src) && p.src[p.pos] == '\'' {
			n, err := p.quoted()
			if err != nil {
				return nil, err
			}
			name = n
		} else if name = p.word(); name == "" {
			return nil, fmt.Errorf("want a member at %d in %q", p.pos, p.src)
		}
		optional := p.eat("?")
		if err := p.expect(":"); err != nil {
			return nil, err
		}
		s, err := p.union(ref)
		if err != nil {
			return nil, err
		}
		if !p.eat(";") && !strings.HasPrefix(p.src[p.pos:], "}") {
			return nil, fmt.Errorf("want \";\" or \"}\" at %d in %q", p.pos, p.src)
		}
		props.set(name, s)
		if !optional {
			required = append(required, name)
		}
	}
	out := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		out["required"] = required
	}
	return out, nil
}

// anyOf joins alternatives: one stays itself; scalar types and null merge
// into one type list (string | null is {"type": ["string", "null"]}).
func anyOf(alts []map[string]any) map[string]any {
	if len(alts) == 1 {
		return alts[0]
	}
	var typesList []any
	var rest []any
	for _, a := range alts {
		if t, ok := a["type"].(string); ok && len(a) == 1 && t != "object" && t != "array" {
			typesList = append(typesList, t)
			continue
		}
		rest = append(rest, a)
	}
	if len(rest) == 0 {
		return map[string]any{"type": typesList}
	}
	if len(typesList) == 1 {
		rest = append(rest, map[string]any{"type": typesList[0]})
	} else if len(typesList) > 1 {
		rest = append(rest, map[string]any{"type": typesList})
	}
	if len(rest) == 1 {
		return rest[0].(map[string]any)
	}
	return map[string]any{"anyOf": rest}
}

// orderedProps is an object's members in the order the type declares them
// (encoding/json would sort a map's keys).
type orderedProps struct {
	keys []string
	vals map[string]any
}

func (o *orderedProps) set(k string, v any) {
	if _, ok := o.vals[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.vals[k] = v
}

func (o *orderedProps) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, err := json.Marshal(k)
		if err != nil {
			return nil, err
		}
		vb, err := json.Marshal(o.vals[k])
		if err != nil {
			return nil, err
		}
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}
