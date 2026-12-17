package problemreports

import (
	"fmt"
	"strings"
)

// Markdown writes reports as one Markdown document for an AI or a person to read: a heading per report with its id,
// kind and status, the person's words, the diagnostics as a list. The reports pass through Redact first; the reporter
// is never named. Everything a person or an administrator wrote is inert: the summary with every Markdown and HTML
// character backslash-escaped, the details and the note in fenced code blocks longer than any run of backticks in
// them, the error messages in code spans. So no text can start a heading, show an image or make a link where the
// export is rendered.
func Markdown(reports []Report, generatedAt string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Problem reports\n\n%d reports, exported %s. Reporters are not named; email addresses are replaced by <email>.\n", len(reports), generatedAt)
	for _, r := range reports {
		r = Redact(r)
		fmt.Fprintf(&b, "\n## #%d %s\n\n", r.ID, escapeInline(oneLine(r.Summary)))
		fmt.Fprintf(&b, "- Kind: %s\n- Status: %s\n- Sent: %s\n", r.Kind, r.Status, r.CreatedAt)
		if r.IssueURL != nil {
			fmt.Fprintf(&b, "- Issue: <%s>\n", *r.IssueURL)
		}
		if r.Details != "" {
			b.WriteString("\nWhat happened:\n\n")
			fenced(&b, r.Details)
		}
		if r.Note != "" {
			b.WriteString("\nAdministrator's note:\n\n")
			fenced(&b, r.Note)
		}
		if d := r.Diagnostics; d != nil {
			b.WriteString("\nDiagnostics:\n\n")
			fmt.Fprintf(&b, "- App: %s (%s)\n", escapeInline(d.Version), d.Client)
			if d.Platform != "" {
				fmt.Fprintf(&b, "- Platform: %s\n", escapeInline(d.Platform))
			}
			if d.Screen != "" {
				fmt.Fprintf(&b, "- Screen: %s\n", d.Screen)
			}
			fmt.Fprintf(&b, "- Interface language: %s\n", d.Language)
			if d.StudyLanguage != "" {
				fmt.Fprintf(&b, "- Study language: %s\n", d.StudyLanguage)
			}
			fmt.Fprintf(&b, "- Online: %t, installed: %t\n", d.Online, d.Installed)
			for _, e := range d.Errors {
				fmt.Fprintf(&b, "- Error at %s on %s: %s: %s\n", e.At, codeSpan(e.Route), e.Name, codeSpan(e.Message))
			}
		}
	}
	return b.String()
}

// oneLine is s with its line breaks and tabs as spaces.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// markdownSpecial are the characters escapeInline backslash-escapes: every one that can start Markdown or HTML.
const markdownSpecial = "\\`*_{}[]()<>#+-.!|~&"

// escapeInline is s with every Markdown and HTML character backslash-escaped, so it renders as itself.
func escapeInline(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(markdownSpecial, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// fenced writes s as a fenced code block whose fence is longer than any run of backticks in s.
func fenced(b *strings.Builder, s string) {
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", max(3, longest+1))
	b.WriteString(fence + "text\n" + s + "\n" + fence + "\n")
}

// codeSpan is s as a code span (a scrubbed message or a route id: printable ASCII; its backticks become ').
func codeSpan(s string) string {
	if s == "" {
		return "(no message)"
	}
	return "`" + strings.ReplaceAll(s, "`", "'") + "`"
}
