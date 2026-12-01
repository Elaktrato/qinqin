# Handwriting lookup

Find a character by drawing it (#70): the compact stroke shapes the server builds from the installed strokes packs,
and the order-free matcher that ranks them against a drawing. Contract 69. Fixtures (made by
`apps/web/scripts/make-handwriting-fixtures.mjs`, deterministic):

| Fixture | Rule | Go | Web |
|---|---|---|---|
| [`shapes.json`](shapes.json) | `handwriting/shapes`: medians → shape string | `strokes/shapes_test.go` | `lib/handwriting/shapes.test.ts` |
| [`route.json`](route.json) | `handwriting/route`: which characters and shapes a language gets | `api/handlers_stroke_shapes_test.go` | `lib/api/strokeShapes.test.ts` |
| [`match.json`](match.json) | `handwriting/match`: the matcher's constants and drawn cases | `strokes/shapes_test.go` (decodes) | `lib/handwriting/recognise.test.ts` |

The fixtures hold short excerpts of the Hanzi Writer stroke data (hanzi-writer-data, derived from Make Me a Hanzi,
[Arphic Public License](../../../apps/web/static/ARPHICPL.TXT)), as the writing matcher's fixtures do; `route.json`'s
medians are made up.

## The shape of a character

A **shape string** is a character's strokes in stroke order, each stroke **12 characters**:

1. the stroke's median (the stroke data's `medians[i]`, 1024 box, y up, baseline 900) in the unit box: `x / 1024`,
   `(900 − y) / 1024` (0..1 across, y down — the writing pad's coordinates);
2. resampled by arc length to **6 points** (`points`): the first and the last point kept, the others evenly spaced
   along the polyline; a stroke of one point or of length 0 is six copies of its first point; distances are
   `sqrt(dx² + dy²)`;
3. each coordinate clamped to 0..1 and quantised to `q = floor(v × 63 + 0.5)`;
4. written as `alphabet[q]` with the base64url alphabet `A–Z a–z 0–9 - _`, x then y, point by point.

A client decodes `q / 63`. A string whose length is not a positive multiple of 12, or with a character outside the
alphabet, is skipped (the character is not a candidate), never an error.

## `GET /api/stroke-shapes?language=<code>`

Public (no session needed), not for access tokens. `language` is required and well formed as for
`/api/characters` (else `400 bad_request`); a regional code asks for its primary language (the web sends `zh` for
`zh-TW`).

```json
{ "language": "ja", "format": 1, "points": 6, "count": 4, "chars": { "あ": "SMXMcMhMmMrM", "一": "FeQeaflfvg6g" } }
```

- **Candidates** are the characters of every installed strokes pack whose manifest `languages` lists the language
  (the owner's rule: the characters with stroke data in the study language). A language no pack lists answers
  `count: 0` (the page says there is no stroke data for it).
- A character several such packs carry takes the shape of the pack with the **fewest languages**, then the one
  **registered first** — the shape `GET /hanzi/U<HEX>.json?lang=<code>` serves (`../strokes/`).
- A pack line whose `medians` are missing, empty or not arrays of `[x, y]` number pairs is left out.
- `chars` is in code point order; `format` is 1 (a change of the encoding bumps it and the contract).
- The body is built once per state of the installed packs and kept; gzip when accepted, a weak `ETag` naming the
  format, the language, the count and a digest of the packs (id, content hash, order, languages),
  `Cache-Control: private, max-age=0, must-revalidate` and a bodyless 304 on a matching `If-None-Match` — as
  `/api/characters`. The service worker does not cache it (`bypass`); the web keeps one decoded copy per language for
  the session.

Size: the Hanzi Writer pack's 9,574 characters (11.8 strokes on average) are about 1.5 MB of JSON, 0.9 MB gzipped.

## The matcher

Input: the drawing as strokes of pad-unit points (in the order drawn; a stroke of one point is a tap, a dot) and the
candidates. Output: at most `results` characters, cost ascending, ties in code point order. Constants (`match.json`
`params`):

| Name | Value | |
|---|---|---|
| `points` | 6 | points per stroke after resampling (both sides) |
| `minScale` | 0.1 | the smallest normalising size |
| `reversePenalty` | 0.06 | added when a stroke matches backwards |
| `unmatched` | 0.15 | cost of a stroke without a partner |
| `countWeight` | 0.015 | per stroke of difference in count |
| `below`, `above` | 2, 3 | candidates have between `drawn − below` and `drawn + above` strokes |
| `coarsePoints` | 0, 3, 5 | the points the cheap bound compares |
| `shortlist` | 100 | candidates that get the exact assignment |
| `results` | 20 | results returned |

1. **Normalise.** Every stroke of the drawing is resampled to `points` points (as in the shape encoding, without
   quantising). For the drawing and for each candidate, all points together give a bounding box; every point becomes
   `(p − centre of the box) / max(width, height, minScale)`. Stroke order and the place and size of the drawing on the
   pad do not matter; the aspect ratio and the strokes' places within the character do.
2. **Stroke cost** of a drawn stroke `a` and a candidate stroke `b`: `min(mean_k |a_k − b_k|, mean_k |a_k −
   b_(points−1−k)| + reversePenalty)` — a stroke may be drawn backwards, at a small cost.
3. **Character cost** with `n` drawn and `m` candidate strokes: the minimum total of a one-to-one assignment of drawn
   to candidate strokes (Hungarian method on the square matrix of size `max(n, m)`, every missing partner costing
   `unmatched`), divided by `max(n, m)`, plus `countWeight × |n − m|` (the owner's ranking by stroke count). Stroke
   order never enters.
4. **Search.** Only candidates with `n − below ≤ m ≤ n + above` strokes are scored. A cheap bound first: the stroke cost
   over `coarsePoints` only; for each drawn stroke its cheapest candidate stroke and for each candidate stroke its
   cheapest drawn stroke, the larger of the two sums plus `unmatched × |n − m|`, divided by `max(n, m)`, plus
   `countWeight × |n − m|`. The `shortlist` best by that bound (ties: code point order) get the exact character cost.
   An implementation may drop a candidate as soon as its partial bound is above the worst of the best `shortlist`
   bounds so far: the shortlist does not change. No ink, no results.

The constants were tuned against the hand model (`apps/web/scripts/handwriting-ink-model.mjs`); the measured accuracy
and speed are in `docs/superpowers/plans/2026-12-01-70-handwriting.md`.

## Where the web offers it

`/search/draw` (an icon button in the search field beside the parts search, for a Han-script study language: `script: han` in `languages/`, Chinese and Japanese) and the
dictation card's **Write by hand** button (Han-script languages) (a chosen candidate is typed into the answer field). A result opens the character's
entry (its id from `GET /api/characters`), else a search for the character.
