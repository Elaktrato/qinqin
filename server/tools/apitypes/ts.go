package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// The emitter: a shape as a TypeScript type, by encoding/json's rules.

// shape is what an answer or a body encodes as.
type shape interface{ isShape() }

// typeShape is a Go type's JSON form.
type typeShape struct{ t types.Type }

// litShape is a map literal with constant keys: an object with those members.
type litShape struct {
	fields  []litField
	mapType types.Type
}

type litField struct {
	name     string
	optional bool       // set on the map after the literal, maybe not on every path
	val      shape      // the value's shape
	alts     []shape    // and its other settings' shapes
	expr     ast.Expr   // the value expression, before it is read
	spread   ast.Expr   // or a map whose members are all copied in
	typ      types.Type // or the value's type (one result of a call set on the map)
}

// unionShape is one of several shapes.
type unionShape struct{ alts []shape }

func (typeShape) isShape()   {}
func (*unionShape) isShape() {}
func (*litShape) isShape()   {}

// overrides is the JSON form of the types with their own MarshalJSON (or
// MarshalText): the emitter stops at a marshaller not listed here. {{fields}}
// means the marshaller writes the struct's own members (it only fills
// defaults); {{path.Name}} names a Go struct type, emitted as an interface.
// An entry is TypeScript written by hand from the marshaller: when one
// changes, change its entry (TestOverridesMatchMarshal checks the member
// names). An entry the walk no longer reaches fails the run.
var overrides = map[string]string{
	"github.com/go-webauthn/webauthn/protocol.AuthenticationExtensions": "Record<string, unknown>",
	"github.com/go-webauthn/webauthn/protocol.URLEncodedBase64":         "string",
	"time.Time":                          "string",
	"encoding/json/jsontext.Value":       "unknown",
	"qinqin/internal/profiles.Audience":  "string",
	"qinqin/internal/api.orderedAccents": "Record<string, string>",
	"qinqin/internal/search.Link":        "{{qinqin/internal/search.journalLink}} | {{qinqin/internal/search.entryLink}} | {{qinqin/internal/search.bookLink}}",
	"qinqin/internal/safety.Report": "{ id: number; target: {{qinqin/internal/safety.Target}}; subject: {{qinqin/internal/auth.NameRef}}; " +
		"group: {{qinqin/internal/auth.NameRef}} | null; reason: string; note: string; status: string; resolution: string | null; " +
		"hidden: boolean; hiddenHere: boolean; createdAt: string; resolvedAt: string | null; reporter?: {{qinqin/internal/auth.NameRef}} | null }",
}

var overrideRef = regexp.MustCompile(`\{\{([^}]+)\}\}`)

// tsGen collects the named struct types a rendering reaches; they become
// interfaces, named once all of them are known (see names).
type tsGen struct {
	lookup  func(path, name string) *types.Named // a Go type by package path and name
	funcAt  func(token.Pos) string               // the function declared around a position
	used    map[string]bool                      // the overrides used
	missing map[string]bool                      // marshallers with no override
	named   map[string]*types.Named              // by placeholder key
	queue   []string
	body    map[string]string // the interface body of each named type, rendered
}

func newTSGen(lookup func(path, name string) *types.Named) *tsGen {
	return &tsGen{lookup: lookup, used: map[string]bool{}, missing: map[string]bool{}, named: map[string]*types.Named{}, body: map[string]string{}}
}

// unusedOverrides lists the overrides no rendering reached.
func (g *tsGen) unusedOverrides() []string {
	var out []string
	for k := range overrides {
		if !g.used[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// override renders an override's references.
func (g *tsGen) override(key, ts string) (string, error) {
	g.used[key] = true
	var ferr error
	out := overrideRef.ReplaceAllStringFunc(ts, func(m string) string {
		ref := overrideRef.FindStringSubmatch(m)[1]
		i := strings.LastIndex(ref, ".")
		n := g.lookup(ref[:i], ref[i+1:])
		if n == nil {
			ferr = fmt.Errorf("override of %s: no Go type %s", key, ref)
			return m
		}
		if _, ok := n.Underlying().(*types.Struct); !ok {
			ferr = fmt.Errorf("override of %s: %s is not a struct", key, ref)
			return m
		}
		return g.ref(n)
	})
	return out, ferr
}

// placeholder marks a named type in rendered text until names are assigned.
func placeholder(key string) string { return "\x00" + key + "\x00" }

// typeKey names a named type in the maps: its qualified name, and for a type
// declared in a function (two functions may declare the same name) its
// position too.
func typeKey(n *types.Named) string {
	k := types.TypeString(n, nil)
	if isLocal(n) {
		k += "#" + strconv.Itoa(int(n.Obj().Pos()))
	}
	return k
}

func isLocal(n *types.Named) bool {
	o := n.Obj()
	return o.Pkg() != nil && o.Parent() != nil && o.Parent() != o.Pkg().Scope()
}

func (g *tsGen) ref(n *types.Named) string {
	k := typeKey(n)
	if _, ok := g.named[k]; !ok {
		g.named[k] = n
		g.queue = append(g.queue, k)
	}
	return placeholder(k)
}

// drain renders the body of every named type reached so far, and those
// they reach in turn.
func (g *tsGen) drain() error {
	for len(g.queue) > 0 {
		k := g.queue[0]
		g.queue = g.queue[1:]
		st := g.named[k].Underlying().(*types.Struct)
		b, err := g.fields(st, "\t")
		if err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
		g.body[k] = b
	}
	return nil
}

// loose reports whether rendered TS has an unknown part, following the named
// types it refers to.
func (g *tsGen) loose(ts string, seen map[string]bool) bool {
	if strings.Contains(ts, "unknown") {
		return true
	}
	for k, b := range g.body {
		if !seen[k] && strings.Contains(ts, placeholder(k)) {
			seen[k] = true
			if g.loose(b, seen) {
				return true
			}
		}
	}
	return false
}

// shape renders a shape.
func (g *tsGen) shape(s shape, indent string) (string, error) {
	switch v := s.(type) {
	case typeShape:
		return g.expr(v.t, indent)
	case *unionShape:
		var parts []string
		for _, a := range v.alts {
			p, err := g.shape(a, indent)
			if err != nil {
				return "", err
			}
			parts = append(parts, p)
		}
		return union(parts), nil
	case *litShape:
		if len(v.fields) == 0 {
			return "Record<string, never>", nil
		}
		var b strings.Builder
		b.WriteString("{\n")
		inner := indent + "\t"
		for _, f := range v.fields {
			alts := append([]shape{f.val}, f.alts...)
			var parts []string
			for _, a := range alts {
				e, err := g.shape(a, inner)
				if err != nil {
					return "", err
				}
				parts = append(parts, e)
			}
			opt := ""
			if f.optional {
				opt = "?"
			}
			fmt.Fprintf(&b, "%s%s%s: %s;\n", inner, propName(f.name), opt, union(parts))
		}
		b.WriteString(indent + "}")
		return b.String(), nil
	}
	return "", fmt.Errorf("unknown shape %T", s)
}

// union joins alternatives, dropping repeats; a lone alternative stays as it is.
func union(parts []string) string {
	var out []string
	seen := map[string]bool{}
	for _, p := range parts {
		for _, q := range splitUnion(p) {
			if !seen[q] {
				seen[q] = true
				out = append(out, q)
			}
		}
	}
	// null last, like the rest of the file.
	sort.SliceStable(out, func(i, j int) bool { return out[j] == "null" && out[i] != "null" })
	return strings.Join(out, " | ")
}

// splitUnion splits a top-level union (outside braces and parentheses).
func splitUnion(s string) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{', '(', '<', '[':
			depth++
		case '}', ')', '>', ']':
			depth--
		case '|':
			if depth == 0 && i > 0 && s[i-1] == ' ' && i+1 < len(s) && s[i+1] == ' ' {
				out = append(out, s[start:i-1])
				start = i + 2
			}
		}
	}
	return append(out, s[start:])
}

// expr is the TypeScript form of t's JSON encoding.
func (g *tsGen) expr(t types.Type, indent string) (string, error) {
	t = types.Unalias(t)
	if n, ok := t.(*types.Named); ok {
		_, isStruct := n.Underlying().(*types.Struct)
		if hasMarshaller(n) {
			k := typeKey(n)
			ts, ok := overrides[k]
			switch {
			case ok && ts == "{{fields}}" && isStruct:
				g.used[k] = true
				return g.ref(n), nil
			case ok:
				return g.override(k, ts)
			case hasMethod(n, "MarshalText") && !hasMethod(n, "MarshalJSON"):
				return "string", nil
			}
			g.missing[k] = true
			return "unknown", nil
		}
		if isStruct {
			return g.ref(n), nil
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Kind() == types.UntypedNil:
			return "null", nil
		case u.Info()&types.IsString != 0:
			return "string", nil
		case u.Info()&types.IsBoolean != 0:
			return "boolean", nil
		case u.Info()&types.IsNumeric != 0 && u.Info()&types.IsComplex == 0:
			return "number", nil
		}
	case *types.Pointer:
		e, err := g.expr(u.Elem(), indent)
		if err != nil {
			return "", err
		}
		return union([]string{e, "null"}), nil
	case *types.Slice:
		if b, ok := u.Elem().Underlying().(*types.Basic); ok && b.Kind() == types.Byte {
			if n, ok := types.Unalias(u.Elem()).(*types.Named); !ok || !hasMarshaller(n) {
				return "string", nil // base64
			}
		}
		return g.array(u.Elem(), indent)
	case *types.Array:
		// A Go array always has its length: a tuple, unless it is long.
		if u.Len() > 16 {
			return g.array(u.Elem(), indent)
		}
		e, err := g.expr(u.Elem(), indent)
		if err != nil {
			return "", err
		}
		parts := make([]string, u.Len())
		for i := range parts {
			parts[i] = e
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case *types.Map:
		e, err := g.expr(u.Elem(), indent)
		if err != nil {
			return "", err
		}
		return "Record<string, " + e + ">", nil
	case *types.Interface:
		return "unknown", nil
	case *types.Struct:
		b, err := g.fields(u, indent+"\t")
		if err != nil {
			return "", err
		}
		if b == "" {
			return "Record<string, never>", nil
		}
		return "{\n" + b + indent + "}", nil
	}
	return "", fmt.Errorf("no JSON form for %s", t)
}

func (g *tsGen) array(elem types.Type, indent string) (string, error) {
	e, err := g.expr(elem, indent)
	if err != nil {
		return "", err
	}
	if len(splitUnion(e)) > 1 {
		e = "(" + e + ")"
	}
	return e + "[]", nil
}

func hasMarshaller(n *types.Named) bool {
	return hasMethod(n, "MarshalJSON") || hasMethod(n, "MarshalText")
}

func hasMethod(t types.Type, name string) bool {
	for _, tt := range []types.Type{t, types.NewPointer(t)} {
		ms := types.NewMethodSet(tt)
		for i := range ms.Len() {
			if ms.At(i).Obj().Name() == name {
				return true
			}
		}
	}
	return false
}

// jsonField is one member of a struct's JSON object.
type jsonField struct {
	name     string
	optional bool
	typ      types.Type
	asString bool // the ",string" option
	omit     bool // omitempty or omitzero: a nil pointer is left out, not null
	depth    int
	tagged   bool
}

// collectFields lists st's JSON members, embedded structs flattened by
// encoding/json's rules: the shallowest member of a name wins, a tagged one
// over untagged ones at the same depth.
func collectFields(st *types.Struct, depth int, viaPointer bool, out *[]jsonField) {
	for i := range st.NumFields() {
		f := st.Field(i)
		tag := reflect.StructTag(st.Tag(i)).Get("json")
		if tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if f.Embedded() && name == "" {
			ft := types.Unalias(f.Type())
			ptr := false
			if p, ok := ft.(*types.Pointer); ok {
				ft, ptr = types.Unalias(p.Elem()), true
			}
			if est, ok := ft.Underlying().(*types.Struct); ok {
				if n, isNamed := ft.(*types.Named); !isNamed || !hasMarshaller(n) {
					collectFields(est, depth+1, viaPointer || ptr, out)
					continue
				}
			}
			if !f.Exported() {
				continue
			}
		}
		if !f.Exported() {
			continue
		}
		jf := jsonField{name: name, typ: f.Type(), depth: depth, tagged: name != "", optional: viaPointer}
		if name == "" {
			jf.name = f.Name()
		}
		for o := range strings.SplitSeq(opts, ",") {
			switch o {
			case "omitempty", "omitzero":
				jf.optional, jf.omit = true, true
			case "string":
				jf.asString = true
			}
		}
		*out = append(*out, jf)
	}
}

func (g *tsGen) fields(st *types.Struct, indent string) (string, error) {
	var all []jsonField
	collectFields(st, 0, false, &all)
	best := map[string]int{}
	dropped := map[string]bool{}
	for i, f := range all {
		j, ok := best[f.name]
		if !ok {
			best[f.name] = i
			continue
		}
		o := all[j]
		switch {
		case f.depth < o.depth || (f.depth == o.depth && f.tagged && !o.tagged):
			best[f.name] = i
			dropped[f.name] = false
		case f.depth == o.depth && f.tagged == o.tagged:
			dropped[f.name] = true // ambiguous: encoding/json leaves it out
		}
	}
	var b strings.Builder
	for i, f := range all {
		if best[f.name] != i || dropped[f.name] {
			continue
		}
		ft := types.Unalias(f.typ)
		if f.omit {
			if p, ok := ft.(*types.Pointer); ok {
				ft = p.Elem() // absent rather than null
			}
		}
		var e string
		if f.asString && isScalar(ft) {
			e = "string"
			if _, ptr := ft.(*types.Pointer); ptr {
				e = "string | null" // a nil pointer is null, ",string" or not
			}
		} else {
			var err error
			if e, err = g.expr(ft, indent); err != nil {
				return "", fmt.Errorf("%s: %w", f.name, err)
			}
		}
		opt := ""
		if f.optional {
			opt = "?"
		}
		fmt.Fprintf(&b, "%s%s%s: %s;\n", indent, propName(f.name), opt, e)
	}
	return b.String(), nil
}

func isScalar(t types.Type) bool {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&(types.IsNumeric|types.IsBoolean|types.IsString) != 0
}

// propName quotes a member name that is not an identifier.
func propName(n string) string {
	for i, r := range n {
		if !(r == '_' || r == '$' || unicode.IsLetter(r) || (i > 0 && unicode.IsDigit(r))) {
			return "'" + strings.ReplaceAll(n, "'", "\\'") + "'"
		}
	}
	if n == "" {
		return "''"
	}
	return n
}

// names gives every named struct type its interface name: the Go name with
// a capital; when two types share one, each gets its package's name in front.
func (g *tsGen) names() map[string]string {
	byName := map[string][]string{}
	for k, n := range g.named {
		byName[exportName(n)] = append(byName[exportName(n)], k)
	}
	out := map[string]string{}
	for name, keys := range byName {
		if len(keys) == 1 {
			out[keys[0]] = name
			continue
		}
		pkgs := map[string]int{}
		for _, k := range keys {
			pkgs[g.named[k].Obj().Pkg().Path()]++
		}
		for _, k := range keys {
			n := g.named[k]
			pkg := n.Obj().Pkg().Path()
			prefix := ""
			if len(pkgs) > 1 {
				prefix = capital(pkg[strings.LastIndex(pkg, "/")+1:])
			}
			if pkgs[pkg] > 1 && isLocal(n) && g.funcAt != nil {
				// Types of the same name declared in two functions: the
				// function's name in front ("handleListImagePacks" -> ListImagePacks).
				prefix += capital(strings.TrimPrefix(g.funcAt(n.Obj().Pos()), "handle"))
			}
			out[k] = prefix + name
		}
	}
	return out
}

// exportName is a named type's name with a capital, type arguments joined on.
func exportName(n *types.Named) string {
	s := capital(n.Obj().Name())
	if ta := n.TypeArgs(); ta != nil {
		for i := range ta.Len() {
			if an, ok := types.Unalias(ta.At(i)).(*types.Named); ok {
				s += capital(an.Obj().Name())
			} else {
				s += capital(ta.At(i).String())
			}
		}
	}
	return s
}

func capital(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
