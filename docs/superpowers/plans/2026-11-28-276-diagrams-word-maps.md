# #276 — visual aids: grammar diagrams and word maps (2026-11-28)

Milestone v0.9.0, phase 5 (plan §5 "Practice and reading"). Branch `feature/v090-276-diagrams` from `feature/v0.9.0`
(cc5fcf11, ContractVersion 44; this branch takes **46**, the orchestrator renumbers). Follow-up to #212 (v0.8.0:
pictures, tone colours, character anatomy; `docs/contracts/aids/`, spec
`docs/superpowers/specs/2026-11-26-visual-aids-design.md`, "Follow-ups" rows 6 and 7). The issue has no owner-decision
comment; the plan's §2 (content review by teacher agents) and §3 (phone first, hidden romanisation) apply.

## What

- **Grammar diagrams:** an example sentence of a grammar lesson drawn as a row of blocks (subject, verb, object,
  particles, ...), each block coloured by its role **and** labelled with the role's name, with a line pattern per role
  group, so colour is never the only cue. On the lesson page and on a course's grammar step.
- **Word maps:** on the entry page, the words around the word as a small graph: compounds that share a character,
  dictionary cross-references (related), opposites, look-alike characters (#228).
- **Each aid its own switch** in the `visualAids` workspace setting (`grammarDiagrams`, `wordMaps`), Settings > Study >
  Visual aids, with a preview.
- **Accessibility:** a label on every block and every branch, both themes (colours derived from the painted theme with a
  contrast check), no motion (and `prefers-reduced-motion` turns off the one focus transition), a "Show as text"
  alternative on both aids.
- **Phone first:** 360 px with no sideways scroll (paths in `phone-width.spec.ts`), readings through `useRomanisation()`,
  the Android WebView shell (plain links and buttons, no hover-only affordance, no pointer gestures).

## Rulings

- Ruling: **the role annotations are hand-written per example, not derived** from the segmenter (#348/#349) and parts
  of speech — the segmenters give word boundaries and mark function words, but CC-CEDICT has no parts of speech at all
  and JMdict's are per headword, not per use; subject, topic, object and complement are a judgement about the sentence
  (他是学生 vs 学生是他; は-topic vs が-subject), and a derived diagram would be wrong exactly on the sentences that teach
  the point — cost if wrong: only annotated examples get a diagram (a content job per level), where a derivation would
  have covered every example with errors.
- Ruling: **first batch = one example per lesson of the first level of each pack: HSK 1 (49 lessons) and N5 (41)**,
  90 sentences, the example that shows the lesson's structure best (usually the first) — beginners gain most from seeing
  the parts, and 90 sentences can be reviewed in full by the teacher agents (the issue asks for a sample; they review all
  of them) — cost if wrong: lessons above the first level show no diagram until a later batch; the format allows any
  number per lesson.
- Ruling: **the annotations live in the grammar pack**, as an optional `diagram` on an example (`[{text, role}]`), kept
  in `authored/diagrams.json` and merged into `lessons.json` by `scripts/build-grammar-pack.mjs`; the server validates
  them on import and serves them unchanged in `GET /api/grammar/{pack}/{lesson}` — they are part of the lesson content,
  licensed with it (CC BY 4.0), and every client gets them with the lesson — cost if wrong: a third-party pack without
  diagrams simply shows none.
- Ruling: **the role set** (contract `aids/diagrams.json`): `topic`, `subject`, `predicate` (the predicate's head: a verb, a
  predicate adjective, a copula, a noun as predicate), `auxiliary` (modal verbs 会/能/想, Japanese auxiliaries and helping verbs after a
  verb: たい, ください, いる), `object`, `complement` (Chinese 补语; in Japanese the noun or adjective before a copula),
  `adverbial` (time, place, manner, degree, a prepositional phrase; a particle-marked phrase of place or time in
  Japanese), `modifier` (a noun's modifier, drawn as its own block before the head), `particle` (a function word that
  marks grammar: は が を に で の か; 的 了 吗 呢 吧 过 着), `connector` (a conjunction or clause link: 和 但是 から けど),
  `other` (an interjection, a vocative, a set phrase) — 11 roles cover both languages' first levels and keep a learner's
  four from the issue (subject, verb, object, particles; the issue's "verb" is `predicate`, because a Chinese adjective
  or noun predicate (很忙, 三岁) and a Japanese copula (です) are not verbs, and the HSK 1 lessons teach "the predicate") — cost if wrong: a role added later is a contract change; an
  unknown role makes the server reject the pack (and the web shows no diagram).
- Ruling: **blocks are flat and cover the sentence exactly**: the parts' texts, joined, equal the example's text with
  punctuation and white space removed; a function word is always its own block — a nested tree would not fit 360 px,
  and the exact cover is checkable by a machine (server and web) — cost if wrong: phrase structure inside a block is
  not drawn.
- Ruling: **no reading per block**; the example's reading line (already through `useRomanisation()`) stays under the
  sentence — per-block readings would be more content to write and review — cost if wrong: a learner matches readings
  to blocks by eye.
- Ruling: **script conversion** (a traditional-script workspace reading a simplified pack): the web converts the joined
  parts in one go and cuts the result at the same code-point offsets; when the converted length differs, there is no
  diagram — converting each block alone could differ from converting the sentence (phrase-level OpenCC rules) — cost if
  wrong: a rare sentence loses its diagram in traditional script.
- Ruling: **both new switches default on** (`grammarDiagrams`, `wordMaps`), as all of v0.8.0's aids — a diagram shows only
  where an example is annotated, a map only where related words exist; #212 suggested "the rest off", v0.8.0 ruled all
  on — cost if wrong: one switch per learner.
- Ruling: **role colours come from the painted theme**: each role group has an Okabe-Ito hue; the block's background is
  the hue mixed into the theme's `panel` (18 %), reduced in 2 % steps until the theme's `text` reaches 4.5:1 on it; the
  block's edge is the hue moved toward `text` until 3:1 on `panel` (the tones' rule, `aids/tones.json`) — every theme
  and both slots get readable blocks with no new theme token — cost if wrong: a pale tint in a low-contrast theme.
- Ruling: **the word map is built on the client** from four sources (contract `aids/word-map.json`): **compounds** from
  a new route `GET /api/entries/{id}/compounds` (words of the entry's language containing a Han character of its
  written form), **related** from the dictionaries' cross-references (JMdict `<xref>`, CC-CEDICT "see also X[...]"),
  **opposites** from JMdict `<ant>` (imported as `ant:` sense tags) and CC-CEDICT "opposite: X[...]", **look-alikes**
  from the bundled #228 sets — the client already has three of the four (the entry answer, the sets), so only compounds
  need a query — cost if wrong: four sources to keep in step (one fixture covers the build).
- Ruling: **no synonyms**: there is no clearly licensed synonym source in the repository (JMdict's `<xref>` is "see
  also" and is shown as *related*, not as a synonym; HIT 同义词词林 has no clear licence and is never bundled; Japanese
  WordNet would need a new download and a licence check, a local step) — cost if wrong: the map has no "synonym"
  branch until a source is checked.
- Ruling: **compounds**: for each distinct Han character of the written form (at most 4), words of the same language
  (not the entry, not the character alone) whose form contains it, ranked: in an installed level list first (by the
  lowest level's order), then the dictionary's priority (`pri`), then shorter, then by text; at most 8 for a character
  entry, 4 per character for a word, 12 in all; kana-only words have none — compounds are a learner's best link
  between words, the levels put known words first — cost if wrong: a rarer compound before a common one in a
  language without level lists.
- Ruling: **the compounds route** is `accUser`, `noTok` (like `GET /api/images/entries/{id}`: the map is a signed-in
  aid; no token rule needed), no service-worker caching (the entry page works offline without its map) — cost if wrong:
  a token client asks for it later (a one-line route change).
- Ruling: **JMdict `<ant>` as `ant:<xref>` sense tags**, the pattern of the `reading:` tags (#346): no schema change;
  a client shows them nowhere as chips; a database imported before this has none until JMdict is imported again (the
  release notes say so) — cost if wrong: opposites missing on an old database.
- Ruling: **the map's shape**: the word in the middle and one branch per kind (compounds, related, opposites, look-alikes)
  drawn as a tree of links with a line pattern per kind (solid, dashed, dotted, double) and the kind's name on the
  branch, in HTML, not a force-directed SVG — a radial graph of 12 words does not fit 360 px with readable labels; links
  stay real links (keyboard, screen readers, the Android back button) — cost if wrong: less "graph-like" than a picture.
- Ruling: **the Related and Easily-confused sections stay** below the map — they work with the aid off and on a signed-out
  page — cost if wrong: two words appear twice on a page with the map on.
- Ruling: **the text alternative** is a "Show as text" toggle on both aids that prints the diagram as `他 — subject, 是 —
  verb, ...` and the map as one sentence per branch; the blocks and branches are text themselves (each with its label)
  — cost if wrong: none known.
- Ruling: **the word map's readings** (a compound's pinyin or kana) go through `useRomanisation()`; a hidden type is not
  printed, kana always is.

## Tasks

1. This plan.
2. Settings: the two switches in `visualAids` (contract `aids/visual-aids.json`, web `visualAids.ts`, Settings with
   previews), contract 46, CHANGELOG.
3. Diagram format: `aids/diagrams.json` (roles, validation, colours), Go `grammar.Example.Diagram` with validation,
   `build-grammar-pack.mjs` merging `authored/diagrams.json`, web `lib/aids/diagrams.ts` (test first).
4. Diagram view: `GrammarDiagram.svelte` on the lesson page and the course grammar step, role colours, text alternative.
5. Content: 90 annotated sentences, two teacher agents per language, notes in `plugins/data/*-grammar/DIAGRAMS-REVIEW.md`.
6. Opposites: JMdict `<ant>` → `ant:` tags, the senses contract, the web's chips skip them.
7. Compounds: `lexicon.Store.Compounds`, `GET /api/entries/{id}/compounds`, route row, 401/isolation tests, fixtures,
   API docs.
8. Word map: `aids/word-map.json`, web `lib/aids/wordMap.ts` (test first), `WordMap.svelte` on the entry page.
9. Phone width e2e, wiki, `docs/releases/NEXT.md`, sources.

## Execution record

(filled in as the work goes)
