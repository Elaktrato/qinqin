package epub

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
)

// Japanese vertical text (#150, docs/contracts/reader/vertical.json). Besides
// the spine's page-progression-direction="rtl", a book declares vertical when
// a spine document sets writing-mode: vertical-rl on its root: a style
// attribute of <html> or <body>, or a rule whose selector list holds html,
// body or :root, in a <style> element or a stylesheet the document links. A
// class rule does not count: converters ship one stylesheet with both a
// vertical and a horizontal class.

// declaresVertical reports whether the spine document `name` (its content
// already read) sets vertical-rl on its root. Stylesheets are read once per
// book (seen caches their answer) and count towards the archive's limits.
func (a *archive) declaresVertical(name string, content []byte, seen map[string]bool) (bool, error) {
	z := html.NewTokenizer(bytes.NewReader(content))
	inStyle := false
	for {
		switch z.Next() {
		case html.ErrorToken:
			return false, nil
		case html.TextToken:
			if inStyle && cssDeclaresRoot(string(z.Text())) {
				return true, nil
			}
		case html.EndTagToken:
			tag, _ := z.TagName()
			if string(tag) == "style" {
				inStyle = false
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			tag, hasAttr := z.TagName()
			attrs := map[string]string{}
			for hasAttr {
				var k, v []byte
				k, v, hasAttr = z.TagAttr()
				attrs[strings.ToLower(string(k))] = string(v)
			}
			switch string(tag) {
			case "html", "body":
				if declsVertical(attrs["style"]) {
					return true, nil
				}
				if string(tag) == "body" {
					// Only the head declares the root's styles.
					return false, nil
				}
			case "style":
				inStyle = true
			case "link":
				if !hasToken(attrs["rel"], "stylesheet") || attrs["href"] == "" {
					continue
				}
				css := resolve(name, attrs["href"])
				v, ok := seen[css]
				if !ok {
					data, found, err := a.read(css, lim.OPF)
					if err != nil {
						return false, err
					}
					v = found && cssDeclaresRoot(string(data))
					seen[css] = v
				}
				if v {
					return true, nil
				}
			}
		}
	}
}

func hasToken(list, token string) bool {
	for _, f := range strings.Fields(list) {
		if strings.EqualFold(f, token) {
			return true
		}
	}
	return false
}

// declsVertical reports whether a declaration block sets a writing mode
// (plain or -epub-/-webkit- prefixed) to vertical-rl.
func declsVertical(decls string) bool {
	for _, d := range strings.Split(decls, ";") {
		prop, value, ok := strings.Cut(d, ":")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(prop)) {
		case "writing-mode", "-epub-writing-mode", "-webkit-writing-mode":
		default:
			continue
		}
		value = strings.ToLower(strings.TrimSpace(value))
		value = strings.TrimSpace(strings.TrimSuffix(value, "!important"))
		if value == "vertical-rl" {
			return true
		}
	}
	return false
}

// cssDeclaresRoot reports whether a stylesheet has a rule on html, body or
// :root (alone in its selector or one of a selector list, also inside
// @media or @supports) that sets vertical-rl.
func cssDeclaresRoot(css string) bool {
	return rulesDeclareRoot(stripComments(css), 0)
}

func stripComments(css string) string {
	var b strings.Builder
	for {
		i := strings.Index(css, "/*")
		if i < 0 {
			b.WriteString(css)
			return b.String()
		}
		b.WriteString(css[:i])
		j := strings.Index(css[i+2:], "*/")
		if j < 0 {
			return b.String()
		}
		css = css[i+2+j+2:]
	}
}

func rulesDeclareRoot(css string, depth int) bool {
	for {
		open := strings.IndexByte(css, '{')
		if open < 0 {
			return false
		}
		// At-statements (@charset "…"; @import …;) end at a semicolon.
		selector := css[:open]
		if i := strings.LastIndexByte(selector, ';'); i >= 0 {
			selector = selector[i+1:]
		}
		selector = strings.TrimSpace(selector)
		end := matchingBrace(css, open)
		block := css[open+1 : end]
		if strings.HasPrefix(selector, "@") {
			at := strings.ToLower(selector)
			if depth < 4 && (strings.HasPrefix(at, "@media") || strings.HasPrefix(at, "@supports")) && rulesDeclareRoot(block, depth+1) {
				return true
			}
		} else if selectsRoot(selector) && declsVertical(block) {
			return true
		}
		if end >= len(css) {
			return false
		}
		css = css[end+1:]
	}
}

// matchingBrace is the index of the brace closing the one at open, or
// len(css) when it is never closed.
func matchingBrace(css string, open int) int {
	depth := 0
	for i := open; i < len(css); i++ {
		switch css[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(css)
}

func selectsRoot(selectors string) bool {
	for _, s := range strings.Split(selectors, ",") {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "html", "body", ":root":
			return true
		}
	}
	return false
}
