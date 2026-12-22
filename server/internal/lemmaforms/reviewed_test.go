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
	pt, ok := r["pt"]
	if !ok {
		t.Fatal("no Portuguese list")
	}
	// Round 6 (server/tools/ptfrequency/REVIEW.md): the 128 pairs ranked 2,000 to 8,000, 53 of them blocking.
	blocks := 0
	for _, v := range pt {
		if v {
			blocks++
		}
	}
	if len(pt) != 128 || blocks != 53 {
		t.Errorf("Portuguese list: %d pairs, %d blocking; want 128, 53", len(pt), blocks)
	}
	for p, want := range map[ReviewedPair]bool{
		{Answer: "até", Form: "ate", Lemma: "atar"}:         false,
		{Answer: "troca", Form: "troça", Lemma: "troçar"}:   true,
		{Answer: "câmpus", Form: "campus", Lemma: "campus"}: false,
	} {
		if v, ok := pt[p]; !ok || v != want {
			t.Errorf("%v = %v, %v; want %v", p, v, ok, want)
		}
	}
}
