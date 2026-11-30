package deckexport

import (
	"context"
	"encoding/csv"
	"io"
	"time"

	"qinqin/internal/study/rows"
)

// ChunkSize is how many cards an export loads and writes at a time.
const ChunkSize = 500

// Export is one export: the cards in order, the settings, the reviews per
// card (with scheduling) and the loader of a chunk's entries and sentences.
type Export struct {
	Cards []rows.Card
	Options
	// Reviews are each card's counted reviews in replay order (scheduling
	// only): replaced reviews, reviews before a reset and practice answers
	// are already left out.
	Reviews map[string][]Review
	Now     time.Time
	Load    func(ctx context.Context, cards []rows.Card) (Book, error)
}

// WriteCSV streams the export as CSV (UTF-8 with a byte order mark, CRLF,
// the Columns header), a chunk of cards at a time.
func WriteCSV(ctx context.Context, w io.Writer, x *Export) error {
	if _, err := io.WriteString(w, "\xef\xbb\xbf"); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	cw.UseCRLF = true
	if err := cw.Write(Columns); err != nil {
		return err
	}
	for start := 0; start < len(x.Cards); start += ChunkSize {
		if err := ctx.Err(); err != nil {
			return err
		}
		part := x.Cards[start:min(start+ChunkSize, len(x.Cards))]
		book, err := x.Load(ctx, part)
		if err != nil {
			return err
		}
		for _, c := range part {
			if err := cw.Write(Row(c, book, x.Options)); err != nil {
				return err
			}
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// CSVOnly counts the cards an Anki package leaves out.
func CSVOnly(cards []rows.Card) int {
	n := 0
	for _, c := range cards {
		if !inAPKG(c.Kind) {
			n++
		}
	}
	return n
}
