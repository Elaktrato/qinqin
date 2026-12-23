# Inflection tables

A dictionary entry can carry its inflection tables as entry attrs (`attrs` of the entry base, `dictionary/`), each
attr a JSON object in a string. The German dictionary packs write them (`server/tools/germanpacks/tables.go`, from
German Wiktionary's inflection tables via kaikki.org), and so does `ru-words` for Russian
(`server/tools/russianpacks/tables.go`, from OpenRussian's export, #710), and `pt-words` for European Portuguese
(`server/tools/portuguesepacks/tables.go`, from English Wiktionary via kaikki.org, #736), and `es-words` for Spanish
(`server/tools/spanishpacks/tables.go`, from English Wiktionary via kaikki.org, #207); the importer keeps a `json` pack's `attrs` as they are
(`server/internal/dict/import.go`, at most 16 KiB a value; the first line of a word that has an attr gives it). A
pack owns the attr keys it writes anywhere: a refresh replaces them, and drops one a word no longer has.

| Attr | Shape | Example |
| --- | --- | --- |
| `declension` | `{"<column>": {"<case>": [cells]}}`: columns `singular`, `masculine`, `feminine`, `neuter`, `plural` (a noun has the numbers, a Russian adjective the three genders and the plural); cases `nominative`, `genitive`, `dative`, `accusative`, `instrumental`, `prepositional` (Russian), and the row `short` (a Russian adjective's short form); a cell is the article and the form (German) or the form (Russian) | `{"singular":{"nominative":["das Haus"],"dative":["dem Haus","dem Hause"],…},"plural":{…}}` |
| `conjugation` | tenses `present`, `preterite`, `imperfect`, `pluperfect` (Portuguese indicative), `future` (a Russian perfective verb's simple future; the Portuguese future), `conditional`, `past` (Präteritum; Russian past), `perfect`, `subjunctive-ii` (the simple Konjunktiv II), `present-subjunctive`, `imperfect-subjunctive`, `future-subjunctive`, `personal-infinitive` (Portuguese), each `{"<slot>": [forms]}` with the persons `1s` `2s` `3s` `1p` `2p` `3p`, or, for the Russian past, `masculine` `feminine` `neuter` `plural`; `imperative` and `negative-imperative` (`{"2s": […], "3s": […], "1p": […], "2p": […], "3p": […]}`; German has `2s` and `2p`), `gerund`, `participle` and `auxiliary` (lists) | `{"present":{"1s":["gehe"],…},"participle":["gegangen"],"auxiliary":["sein"]}` |
| `comparison` | `comparative`, `superlative` (lists) | `{"comparative":["besser"],"superlative":["am besten"]}` |
| `grammar` | Russian (`grammar.json`): `{"pos", "gender", "animate", "indeclinable", "number", "aspect", "aspectPartners", "genderPartners"}`: `pos` `noun` `verb` `adjective` `other`; `gender` `m` `f` `n` `common`; `animate` a boolean; `indeclinable` true or absent; `number` `singular-only` or `plural-only`; `aspect` `imperfective`, `perfective` or `biaspectual`; the partners lists of stressed forms (a verb's aspect partners, a noun's other-gender partner). Portuguese: `{"pos", "gender", "uniform", "number", "plural", "feminine", "femininePlural", "parts"}`: `gender` `m`, `f` or `common` (one form for both, o/a estudante; none when it changes with the meaning, o/a capital); `uniform` true for an adjective with one form for both genders (feliz); the lists of the plural, feminine and feminine plural forms; `parts` a contraction's (do: `["de","o"]`). Absent members are unknown | `{"pos":"verb","aspect":"perfective","aspectPartners":["говори́ть"]}` |
| `variety` | Portuguese (`pt-words`): `PT` (a word of Portugal only), `BR` (a word or spelling of Brazil only), `pre1990` (a spelling from before the 1990 agreement); absent: common to both. Spanish (`es-words`, #207): `ES` (a word of Spain only), `LatAm` (a word or spelling of Latin America only), `old` (a spelling the Real Academia no longer uses: *zebra* for *cebra*); absent: common to both. Typed answers never count an entry with `BR` or `pre1990` as another word (`cards/typed-answers.json`) | `PT` |
| `spelling` | Portuguese: the pt-PT headword of which this entry is another spelling (with `variety` `BR` or `pre1990`, or none for another alternative form); Spanish: the headword of which this entry is another spelling (with `variety` `old` or `LatAm`, or none) | `económico` |

The writer: a noun's number column only when all four cases have a form; a tense only with all six persons. When no
full present is read, the ich, du and er/sie/es cells of the present stand in when all three are there, else the present of an entry whose overview table gave exactly three person-less present forms
(ich, du, er/sie/es, in that order, a shared form kept twice: liest, liest) stands in. A tabled finite form carries
only person, number, tense, `active`, `indicative` or `subjunctive-ii` tags: passives, Konjunktiv I, the pluperfect,
the futures and any other row are not tabled; the imperative keeps only the du and ihr forms, and no passive form is
kept. Alternative spellings and an adjectival noun's strong, weak and mixed columns are left out. Each table comes from
the word's first extract entry (part of speech or paradigm) that gives it, so homographs (der and die Kiefer,
separable and inseparable umfahren) never mix. A finite form is written without the subject pronoun the source puts before it ("ich gehe" is `gehe`;
the app shows its own pronouns); the perfect imperative (sei gegangen!) and the predicative comparison rows (er ist
besser) are left out. Keys are sorted (Go's JSON), forms in the source's order.

The Russian writer (`ru-words`): every form carries its stress as U+0301 after the stressed vowel (never on ё, never
on a word of one vowel; a hyphenated compound keeps two marks), as the entry's `stress` reading does. A noun's column
only when all six cases have a form; an indeclinable noun has no declension. An adjective's gender column only when
all six cases have a form, its `short` row whenever the export gives a short form. The masculine and plural accusative
of an adjective, and some noun cells, hold two forms (the inanimate and the animate one, in the export's order). A
verb's present (imperfective or biaspectual) or future (perfective) only with all six persons, its past only with all
four columns. A cell lists the export's forms in its order, without the ones it marks rare (`*`) or that are not
Russian letters. OpenRussian's export has no participles, so no Russian `participle` is written.

The Portuguese writer (`pt-words`): a tense with the persons the source gives (an impersonal verb's chove, choveu: the
other cells stay empty and a reader shows no row for them); the imperatives with the persons the source gives (no `1s`); the negative imperative's forms as the source
writes them, with não; the gerund; the masculine singular past participle (both, in the source's order, for a verb
with two). Where the source gives a slot a form of Portugal and one of Brazil (falámos, falamos), only Portugal's is kept;
a Brazil-only form stays when it is the only one. Forms with a space (compound tenses) are not tabled. The grammar's
plural, feminine and feminine plural forms come from the word's own page, never from the Brazilian spelling's page.
Another spelling's entry (`spelling`) has no tables.

The Spanish writer (`es-words`, #207; the Spanish of Spain is taught): the tenses `present`, `preterite`,
`imperfect`, `future`, `conditional`, `present-subjunctive`, `imperfect-subjunctive` and `future-subjunctive` with the
persons the source gives (`2p` is vosotros, `3s`/`3p` also usted/ustedes); the imperfect subjunctive's cells hold the
-ra form, then the -se form (hablara, hablase); the imperatives with the persons the source gives (no `1s`), the
negative imperative's forms without no (hables); the gerund; the masculine singular past participle. Voseo's forms
(hablás, hablá) and forms with a space are not tabled (es-forms indexes voseo's), nor the forms with pronouns joined
and the pronominal table that English Wiktionary gives after the verb's own table. A noun's `gender` is `common` for
one form of both genders (el/la estudiante, el/la mar); a feminine noun's masculine counterpart (hija: hijo) is not
its plural. Another spelling's entry (`spelling`) has no tables.

The reader (`tables.json` `cases`, web `lib/entry/inflection.ts`): a value that is not a JSON object, or a member
that should be a list and is not, is no table (`null`); an unknown member, number, case, tense or person is skipped,
and so is a non-string form; an empty list is skipped. Rows, columns and slots come in the table order above,
whatever the key order. The `grammar` reader (`grammar.json`, web `lib/entry/wordGrammar.ts`): a value that is not a
JSON object is no grammar (`null`); a member with an unknown value reads `null` (`indeclinable` false, a partner list
`[]`); a partner that is not a non-blank string is skipped.
