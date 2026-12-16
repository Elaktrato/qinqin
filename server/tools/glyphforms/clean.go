package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"qinqin/internal/images"
)

const (
	svgNS   = "http://www.w3.org/2000/svg"
	xlinkNS = "http://www.w3.org/1999/xlink"
)

// node is one kept element.
type node struct {
	name  string
	attrs [][2]string
	kids  []*node
}

// clean turns a Commons drawing into what the pack stores: editor
// metadata (Inkscape, Sodipodi, RDF), comments, text and anything the
// picture gate does not allow are dropped, the drawing is recoloured to
// currentColor when it is drawn in black alone (recoloured reports it), the
// fixed width and height give way to the viewBox, and the result must pass
// the gate (images.CanonicalSVG), whose canonical form is returned.
//
// prefix is put before every id the drawing keeps (and its references), so
// the ids of drawings inlined into one page never clash; an id nothing
// refers to is dropped.
func clean(raw []byte, prefix string) (svg []byte, recoloured bool, err error) {
	d := xml.NewDecoder(bytes.NewReader(raw))
	d.Strict = true
	d.Entity = nil
	var root *node
	var stack []*node
	skip := 0        // depth inside a dropped element
	inStyle := false // inside a dropped <style>
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, false, fmt.Errorf("not well-formed: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if skip > 0 {
				skip++
				continue
			}
			keep := t.Name.Space == svgNS && images.AllowedElement(t.Name.Local) && t.Name.Local != "title" && t.Name.Local != "desc"
			if root == nil && !(t.Name.Space == svgNS && t.Name.Local == "svg") {
				return nil, false, errNoSVG
			}
			if !keep {
				skip = 1
				inStyle = t.Name.Local == "style"
				continue
			}
			n := &node{name: t.Name.Local, attrs: keepAttrs(t.Attr)}
			if root == nil {
				root = n
			} else if len(stack) > 0 {
				stack[len(stack)-1].kids = append(stack[len(stack)-1].kids, n)
			} else {
				return nil, false, errors.New("content after the root element")
			}
			stack = append(stack, n)
		case xml.CharData:
			// A stylesheet would be lost with its element, and the drawing would look different
			// (outlines filled black): such a file is refused, not cleaned.
			if inStyle && len(bytes.TrimSpace(t)) > 0 {
				return nil, false, errors.New("styled by a <style> sheet")
			}
		case xml.EndElement:
			if skip > 0 {
				skip--
				if skip == 0 {
					inStyle = false
				}
				continue
			}
			stack = stack[:len(stack)-1]
		}
	}
	if root == nil {
		return nil, false, errNoSVG
	}
	if !drawsSomething(root) {
		return nil, false, errors.New("nothing is drawn once the disallowed parts are removed")
	}
	fitViewBox(root)
	scopeIDs(root, prefix)
	recoloured = recolour(root)
	var out bytes.Buffer
	write(&out, root, true)
	canon, err := images.CanonicalSVG(out.Bytes())
	return canon, recoloured, err
}

// keepAttrs keeps the attributes the gate allows: plain ones, a style's
// allowed declarations (as attributes) and a same-document href.
func keepAttrs(in []xml.Attr) [][2]string {
	var out [][2]string
	set := func(k, v string) {
		for i := range out {
			if out[i][0] == k {
				out[i][1] = v
				return
			}
		}
		out = append(out, [2]string{k, v})
	}
	for _, a := range in {
		switch {
		case a.Name.Local == "href" && (a.Name.Space == "" || a.Name.Space == xlinkNS):
			if strings.HasPrefix(a.Value, "#") {
				set("href", a.Value)
			}
		case a.Name.Space == "" && a.Name.Local == "style":
			for _, decl := range strings.Split(a.Value, ";") {
				k, v, ok := strings.Cut(decl, ":")
				k, v = strings.TrimSpace(k), strings.TrimSpace(v)
				if ok && images.StyleProp(k) && v != "" && !strings.Contains(v, "!") {
					set(k, v)
				}
			}
		case a.Name.Space == "" && images.AllowedAttr(a.Name.Local):
			set(a.Name.Local, a.Value)
		}
	}
	return out
}

func attr(n *node, k string) (string, int) {
	for i, a := range n.attrs {
		if a[0] == k {
			return a[1], i
		}
	}
	return "", -1
}

func dropAttr(n *node, k string) {
	if _, i := attr(n, k); i >= 0 {
		n.attrs = append(n.attrs[:i], n.attrs[i+1:]...)
	}
}

// fitViewBox lets the drawing scale: a root without a viewBox gets one from
// its numeric width and height, and then the fixed size is dropped.
func fitViewBox(root *node) {
	if v, _ := attr(root, "viewBox"); v == "" {
		w, _ := attr(root, "width")
		h, _ := attr(root, "height")
		wf, err1 := strconv.ParseFloat(strings.TrimSuffix(w, "px"), 64)
		hf, err2 := strconv.ParseFloat(strings.TrimSuffix(h, "px"), 64)
		if err1 != nil || err2 != nil || wf <= 0 || hf <= 0 {
			return // keep the size: the drawing has nothing else to scale by
		}
		root.attrs = append(root.attrs, [2]string{"viewBox", "0 0 " + strconv.FormatFloat(wf, 'f', -1, 64) + " " + strconv.FormatFloat(hf, 'f', -1, 64)})
	}
	dropAttr(root, "width")
	dropAttr(root, "height")
}

var shapes = map[string]bool{"path": true, "circle": true, "ellipse": true, "rect": true, "line": true, "polyline": true, "polygon": true}

func drawsSomething(n *node) bool {
	if shapes[n.name] {
		return true
	}
	for _, k := range n.kids {
		if drawsSomething(k) {
			return true
		}
	}
	return false
}

var colourAttrs = []string{"fill", "stroke", "stop-color", "color"}

func isBlack(v string) bool {
	switch strings.ToLower(strings.ReplaceAll(v, " ", "")) {
	case "#000", "#000000", "black", "rgb(0,0,0)":
		return true
	}
	return false
}

func isNeutral(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "none", "currentcolor", "inherit", "transparent":
		return true
	}
	return false
}

// recolour draws a black-only drawing in currentColor, so it takes the
// theme's text colour; a drawing with any other colour (a white ground, a
// red mark, a gradient) is kept as it is. It reports whether it changed.
func recolour(root *node) bool {
	ok := true
	var walk func(n *node, f func(n *node))
	walk = func(n *node, f func(n *node)) {
		f(n)
		for _, k := range n.kids {
			walk(k, f)
		}
	}
	walk(root, func(n *node) {
		for _, k := range colourAttrs {
			if v, i := attr(n, k); i >= 0 && !isBlack(v) && !isNeutral(v) {
				ok = false
			}
		}
	})
	if !ok {
		return false
	}
	walk(root, func(n *node) {
		for _, k := range colourAttrs {
			if v, i := attr(n, k); i >= 0 && isBlack(v) {
				n.attrs[i][1] = "currentColor"
			}
		}
	})
	if _, i := attr(root, "fill"); i < 0 {
		root.attrs = append(root.attrs, [2]string{"fill", "currentColor"})
	}
	return true
}

func write(w *bytes.Buffer, n *node, root bool) {
	w.WriteString("<" + n.name)
	if root {
		w.WriteString(` xmlns="` + svgNS + `"`)
	}
	for _, a := range n.attrs {
		w.WriteString(" " + a[0] + `="`)
		_ = xml.EscapeText(w, []byte(a[1]))
		w.WriteString(`"`)
	}
	if len(n.kids) == 0 {
		w.WriteString("/>")
		return
	}
	w.WriteString(">")
	for _, k := range n.kids {
		write(w, k, false)
	}
	w.WriteString("</" + n.name + ">")
}

// idPrefix is the id prefix of the drawing of char in script: gf-<hex>-<script>-.
func idPrefix(char, script string) string {
	r, _ := utf8.DecodeRuneInString(char)
	return fmt.Sprintf("gf-%x-%s-", r, script)
}

// idRef finds same-document references in an attribute value: url(#id), in
// any case and with spaces inside the quotes, as the picture gate allows.
var idRef = regexp.MustCompile(`(?i:url)\(\s*['"]?\s*#([A-Za-z0-9_.:-]+)\s*['"]?\s*\)`)

// scopeIDs drops every id nothing refers to and prefixes the others and
// their references (href="#id", url(#id)).
func scopeIDs(root *node, prefix string) {
	used := map[string]bool{}
	var walk func(n *node, f func(n *node))
	walk = func(n *node, f func(n *node)) {
		f(n)
		for _, k := range n.kids {
			walk(k, f)
		}
	}
	walk(root, func(n *node) {
		for _, a := range n.attrs {
			if a[0] == "href" {
				used[strings.TrimPrefix(a[1], "#")] = true
			}
			for _, m := range idRef.FindAllStringSubmatch(a[1], -1) {
				used[m[1]] = true
			}
		}
	})
	walk(root, func(n *node) {
		kept := n.attrs[:0]
		for _, a := range n.attrs {
			switch {
			case a[0] == "id" && !used[a[1]]:
				continue
			case a[0] == "id":
				a[1] = prefix + a[1]
			case a[0] == "href":
				a[1] = "#" + prefix + strings.TrimPrefix(a[1], "#")
			default:
				a[1] = idRef.ReplaceAllString(a[1], "url(#"+prefix+"$1)")
			}
			kept = append(kept, a)
		}
		n.attrs = kept
	})
}
