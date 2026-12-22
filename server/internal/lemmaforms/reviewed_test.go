package lemmaforms

import (
	"strings"
	"testing"
)

// The teachers' verdicts on blocking pairs (#812) parse into answer, typed form and lemma: block or slip, the answer
// and the form compared by Key.
func TestParseReviewed(t *testing.T) {
	got, err := ParseReviewed("pt", strings.NewReader("# a comment\nanswer\ttyped\tlemma\tverdict\tnote\n"+
		"Cópia\tcopia\tcopiar\tblock\tcopia, he copies, is a word a learner knows\n"+
		"aliás\talias\taliar\tslip\taliar is rare\n"))
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := got[ReviewedPair{Answer: "cópia", Form: "copia", Lemma: "copiar"}]; !ok || !v {
		t.Errorf("cópia/copia = %v, %v; want block", v, ok)
	}
	if v, ok := got[ReviewedPair{Answer: "aliás", Form: "alias", Lemma: "aliar"}]; !ok || v {
		t.Errorf("aliás/alias = %v, %v; want slip", v, ok)
	}
	for _, bad := range []string{
		"answer\ttyped\tlemma\tverdict\tnote\ncópia\tcopia\tcopiar\tmaybe\tx\n",
		"answer\ttyped\tlemma\tverdict\tnote\ncópia\tcopia\tcopiar\tblock\n",
		"answer\ttyped\tlemma\tverdict\tnote\ncópia\tcopia\tcopiar\tblock\tx\ncópia\tcopia\tcopiar\tslip\ty\n",
		"answer\ttyped\tlemma\tverdict\tnote\ncópia\tcópia\tcopiar\tblock\tx\n",
		"cópia\tcopia\tcopiar\tblock\tx\n",
	} {
		if _, err := ParseReviewed("pt", strings.NewReader(bad)); err == nil {
			t.Errorf("ParseReviewed(%q) = nil error", bad)
		}
	}
}

// The committed list parses (#812).
func TestReviewedFilesParse(t *testing.T) {
	r, err := Reviewed()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r["pt"]; !ok {
		t.Error("no Portuguese list")
	}
}
