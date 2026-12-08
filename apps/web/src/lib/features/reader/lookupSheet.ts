// The reader's word popup on the phone (#282, #362; design §5 and §12: "the reader's word popup stays at 50–60 %"):
// always this share of the screen's height, so the text being read stays in view above it and the popup's actions
// sit at the same place for every word; a long entry scrolls inside.
export const LOOKUP_SHEET_HEIGHT_PCT = 55;

/** The sheet's height as a CSS length (dynamic viewport units: the phone's toolbars come and go). */
export const LOOKUP_SHEET_HEIGHT = `${LOOKUP_SHEET_HEIGHT_PCT}dvh`;
