# #70 — search: handwriting lookup (draw a character to find it) (2026-12-01)

Issue #70 (milestone v0.10.0). Branch `feature/v0100-70-handwriting` from `feature/v0.10.0` at `a7b9527f`. **Contract
69** (#308 search runs in parallel and takes 68; the orchestrator reconciles). No migration: nothing is stored.

The owner decisions comment (2026-11-27) overrides the body: **stroke order doesn't matter**; results are **ranked
partly by stroke count**; **candidates are the characters with stroke data in the workspace's study language**.

## Inputs read

- The issue body and its one comment; `2026-11-27-v0.10.0-plan.md` §3 row #70, §4 (phase 3), §5;
  `handoffs/2026-11-30-v0100-progress.md` (Lessons; the follow-up "Dictation: writing on the pad (needs #70)");
  `handoffs/2026-11-29-v090.md` §8.
- Stroke data: `docs/contracts/strokes/README.md` (`GET /hanzi/U<HEX>.json[?lang=]`, which pack answers for a
  language: listed language first, fewest languages, then registration order), `server/internal/strokes`
  (`stroke_packs`, `strokes`, `LookupFor`), the two packs (`hanzi-writer-strokes`, Arphic Public License, `zh`+`ja`;
  `kanjivg-strokes`, CC BY-SA 3.0, `ja`).
- The writing engine: `lib/writing/` (`strokes.ts` unit box, `geometry.ts` `resample`, `ink.ts` palm gate,
  `toPadUnit`, `appendInk`, `padSize.ts` `fitPad` from #285, `matcher.ts` the per-stroke quiz matcher),
  `WritingPad.svelte` (#285 larger pad, #287 next-stroke hint and trace), `scripts/writing-ink-model.mjs` (the hand
  model the writing matcher is tuned with).
- Search: `routes/search/+page.svelte`, `routes/search/parts/` (#71 radical lookup: `/api/characters` for the entry
  ids, `/api/components` with the shared `payloadCache`, gzip, weak ETag), `api/handlers_characters.go`.
- Dictation: `DictationCard.svelte` (#229, the typed answer field).
- `lib/pwa/sw/classify.ts` and `pwa/README.md` (what the worker caches; new routes are `bypass` by default).

## Design

### The matcher (`docs/contracts/handwriting/`, web `lib/handwriting/recognise.ts`)

The writing card's matcher judges one stroke against the one expected stroke of a known character; a lookup has to
rank thousands of characters from a whole drawing in any order. So lookup gets its own, order-free matcher:

1. **Shapes.** Every stroke (a candidate's median or the learner's ink) is resampled by arc length to **6 points**.
   The whole character is then normalised: its bounding box is centred on the origin and scaled so the longer side is
   1 (at least 0.1, so a lone dot is not blown up). Aspect ratio and the relative place and size of strokes survive.
2. **Stroke cost** = mean distance of the 6 point pairs; a stroke may be drawn backwards (the reversed comparison plus
   `reversePenalty`).
3. **Character cost** = the minimum-cost assignment (Hungarian) of drawn strokes to candidate strokes, every stroke
   without a partner costing `unmatched`, divided by the larger stroke count, **plus `countWeight` × |drawn −
   candidate strokes|** (the owner's stroke-count ranking). Stroke order never enters it.
4. **Candidates** with between `drawn − 2` and `drawn + 3` strokes only; a cheap bound (each drawn stroke's nearest
   candidate stroke, on 3 of the 6 points) picks the best `shortlist` (100), which get the exact assignment. The
   result is the best `results` (20), cost ascending, ties by code point.

The constants are tuned against the hand model (below) and stated in the contract with their values.

### Where the shapes come from (`GET /api/stroke-shapes?language=`)

The server builds, per language, **the compact shapes of every character a strokes pack listing that language
carries**, the shape chosen as `GET /hanzi/` would (the pack made for the language first): each median resampled to 6
points in the unit box (x/1024, (900−y)/1024, clamped to 0..1), each coordinate quantised to 64 steps and written as
one base64url character, so a stroke is 12 characters and a character's strokes are one string. About 9,600
characters (Chinese) are 1.5 MB of JSON, **0.9 MB gzipped**; built once per pack state (`payloadCache` under a digest
of the live packs), weak ETag, `private, max-age=0, must-revalidate` as `/api/characters`. The web keeps one decoded
copy per language for the session.

### Where it is offered

- **Search**: a new page `/search/draw` (an icon button "Draw a character" beside "Search by parts" when the study
  language has stroke data in its profile); results update after every stroke; a result opens the character's entry
  (`/entry/{id}` from `/api/characters`), or a search for it when the dictionary has no entry.
- **Dictation**: a "Write" button under the answer field opens the same pad; tapping a candidate types it into the
  field and clears the pad (the progress handoff's follow-up). Not offered for languages without stroke data.

### Measured (filled in by the execution record)

Accuracy: N characters drawn from the Chinese stroke data with the project's hand model (per-stroke wobble,
over/undershoot, rotation), per-stroke displacement and scaling, a random affine distortion of the whole character,
**shuffled stroke order** and 10 % reversed strokes; also with two strokes joined and with one stroke missing. Speed:
the lookup in headless Chromium with a **4× CPU throttle** (DevTools `Emulation.setCPUThrottlingRate`).

## Rulings

- Ruling: **the matcher runs in the browser on a shape index the server builds from the installed packs** — results
  must follow every stroke without a round trip, a phone-class CPU ranks 9,600 characters in well under a frame budget
  of a stroke lift (measured below), the data is public pack data, and one implementation (TypeScript) of the matcher
  is enough; Go only builds and encodes the index (tested against the same fixture) — cost if wrong: a server-side
  ranker later reuses the contract's rules; the index route stays.
- Ruling: **a new compact route instead of thousands of `/hanzi/` fetches** — one 0.9 MB gzipped answer instead of
  ~40 MB of outlines in 9,600 requests; the shapes are a lossy derivative (6 points, 64 steps) of data the server
  already serves — cost if wrong: a finer index (more points or 4096 steps) is a format bump in the contract.
- Ruling: **the index route is public (`accPublic`), `noTok`, and not cached by the service worker** — the data is the
  same public pack data `/hanzi/` serves, so no session is needed (like `/api/characters` and `/api/components`);
  access tokens have no use for it; the worker's allowlist only holds what offline study needs, and the radical lookup
  is not offline either — cost if wrong: handwriting lookup offline needs a `hanzi`-like cache rule and a cache key
  with the pack digest.
- Ruling: **order-free assignment with a stroke-count term**, not the writing card's order-bound stroke judge — the
  owner said order doesn't matter; an assignment also makes a reversed or misplaced stroke a cost instead of a miss —
  cost if wrong: cursive joins (two strokes in one motion) rank lower (measured: top-5 still 95 %+).
- Ruling: **candidates are the characters of the packs that list the study language**, each in the shape `/hanzi/`
  would serve for that language — the owner's rule, read as the pack manifests' `languages`; so a Japanese workspace
  also finds kana (KanjiVG), a Chinese one the Hanzi Writer set; a language no pack lists gets an empty index and the
  page says so — cost if wrong: a shared pack listing a language by mistake adds its characters to that language.
- Ruling: **offered in search (`/search/draw`) and in dictation** — dictation's "Write" reuses the same component and
  index, one button and a callback, so it is cheap; the progress handoff names it as wanted. The writing card is not
  touched (its pad is a quiz, not an input) — cost if wrong: the dictation button is removed, nothing else depends on
  it.
- Ruling: **a separate page, not a panel on `/search`** — `/search` is being reworked by #308 in parallel; the radical
  lookup already lives at `/search/parts` with an icon button in the search field, and the pad needs the room on a
  phone — cost if wrong: the page's component moves into a panel later.
- Ruling: **a result opens the entry**: the character's entry id from `/api/characters` (already cached for the
  radical lookup), else `/search?q=<char>` — a character with stroke data need not be in the dictionary universe —
  cost if wrong: a dead-end search for a character no dictionary has.
- Ruling: **no new licence question** — the index is computed at run time from packs the administrator installed (the
  same terms as `/hanzi/`), the fixtures are short excerpts of Hanzi Writer data (Arphic Public License, as the
  writing fixtures) with the licence named in the contract README, and no recogniser model is bundled — cost if wrong:
  none known.
- Ruling: contract **69**, no migration.

## Tasks

1. Plan (this file).
2. Contract 69 `docs/contracts/handwriting/`: README (shape encoding, the route, candidates, the matcher and its
   constants), `shapes.json` (stroke JSON → shape string; Go and web encode and compare), `match.json` (candidate
   shapes from real data and drawn cases with shuffled, reversed, noisy strokes; Go checks the shapes decode, web
   ranks), made by `apps/web/scripts/make-handwriting-fixtures.mjs`; CHANGELOG; ContractVersion 69; README/overview.
3. Web, test first: `lib/handwriting/shapes.ts` (encode, decode) and `recognise.ts` against the fixtures; an accuracy
   test over the whole Hanzi Writer set (a floor, so a regression fails).
4. Go, test first: `strokes.Shapes` (choice of pack per language, encoding, version digest) and the route (public,
   400 on a bad language, gzip, ETag/304, same body for anyone, empty for an unlisted language), route table, routes
   fixture, API docs.
5. Web UI: `HandwritingPad.svelte` (free ink, undo, clear; the palm gate and pad units of `lib/writing/ink.ts`),
   `HandwritingLookup.svelte`, `/search/draw`, the search button, the dictation "Write" button; strings en/de/ja with
   notes; teacher reviews.
6. e2e: `handwriting.spec.ts` (draw strokes of a real character, the result opens its entry; dictation writes into
   the field); `phone-width.spec.ts` step; the 4× throttle speed measurement.
7. Wiki, `NEXT.md`, gates.

## Local follow-up

- Draw on a real phone (finger) and with a pen on a tablet: is the result list useful as you draw, is the pad big
  enough at 360 px, and the speed on a real mid-range phone (the 4× throttle is an approximation).
- Japanese with the KanjiVG pack installed (the container has no KanjiVG data; measured on Hanzi Writer data only).
- The Android WebView shell: drawing on the pad (touch-action) and the dictation Write button with the keyboard closed.

## Execution record

(filled in as the tasks land)
