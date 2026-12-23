# russianpacks test data

`openrussian/` is a small excerpt of OpenRussian's published export
(https://github.com/Badestrand/russian-dictionary at commit 50e210c, CC BY-SA 4.0, its LICENSE copied beside the
files): about forty lines picked to cover every table shape and every rule of the build. Noun declensions with
suppletive plurals (человек, ребёнок), a shifting stress (рука), the homographs за́мок and замо́к, the noun and the
verb стать, an indeclinable noun (кофе), plural-only and singular-only nouns (ножницы, молоко), a gender partner
(учитель, учительница), ё words whose columns disagree (падёж, маркёр, each listed twice), rare forms marked with `*`
(свет), a compound with two stress marks (конференц-зал, давным-давно), a Latin look-alike letter (Kалькутта), verbs
with aspect partners (сказать, говорить, брать, взять), suppletive verbs (идти, пойти, быть), a verb whose stress is a
combining grave accent (поднакопить), notes in a cell (застонать), adjectives with suppletive comparison (хороший,
большой) and an analytic superlative (главный), optional forms in brackets (должный), and a line with a tab inside a
meaning (переборот). For the Wiktionary fill-ins (#717) it also has export words without stress (феномен, варшава,
заведующая, прощанье, кишинев, теплопрозрачность, планироваться, сыскной, безнадежно, дабы) and words without an English
meaning (табличка, ах, вмешаться, ловко). `nouns.csv` keeps the export's CRLF line ends; the other files have LF.

`kaikki/` holds hand-made lines in the formats of kaikki.org's extracts (wiktextract JSONL): `enwiktionary-Russian.jsonl`
as English Wiktionary's Russian entries (canonical forms with the stress, tags, table forms with `source`), and
`dewiktionary-Russisch.jsonl` as German Wiktionary's (hyphenation with the stress, `sense_index`). They were written for
the tests, not copied from Wiktionary, and cover a variant stress, names, ё and a capital the export lacks, an
alternative-form page, an inflected-form page, a homograph pair, a removed word, a Latin letter, another language, a
line that is not JSON, and the two editions disagreeing (German Wiktionary's сыскной is wrong on purpose). For #783
they also have vulgar, obscene and slur entries (жопа, хуй, москаль), a word whose vulgar sense comes first and has no
label (кончать) and one whose senses are obsolete and offensive (басурман).

`golden/` is what `build` writes for it, and `golden-wiktionary/` what it writes with both extracts
(`go test ./tools/russianpacks -run Golden -update` rewrites them after a deliberate change; read the diff).

`opencorpora/` is hand-made test data for `forms` (#716), written for these tests and not taken from OpenCorpora:
`dict.opcorpora.xml` is thirteen lemmas in OpenCorpora's XML format (a noun with ё, an infinitive with its finite
forms and a participle linked to it, an adjective with its comparative and short forms, a pronoun-adjective, a proper
name, a finite verb without its infinitive, an abbreviation with dots, a link type that files nothing),
`statement.html` and `statement-other.html` stand in for the downloads page (a CC BY-SA 3.0 statement and one that is
not), and `by-sa-3.0.txt` for the legal code. `golden-forms/` is what `forms` writes for the sample (with the Wiktionary extracts' `ru-words-wiktionary`) and that file
(`forms.tsv` uncompressed; `go test ./tools/russianpacks -run FormsGolden -update` rewrites it).

`pymorphy/` is the same thirteen-lemma dictionary (`sample.tar.gz`, and `other.tar.gz` with a README that states no
CC BY-SA) and `joined.opcorpora.xml` (hand-made: surnames, aspect partners, a participle and its short form, a
superlative and a substantive's genders, linked by the types pymorphy joins) as `joined.tar.gz`, each compiled by
pymorphy3 2.0.6's own compiler (`pymorphy3.opencorpora_dict.compile.convert_to_pymorphy2`, compile options as in the
real package's meta.json) and packed in `pymorphy3-dicts-ru`'s archive layout with only the files `forms` reads and a
hand-written stand-in README (`readme-by-sa.rst`, `readme-other.rst`). To rebuild one after changing its XML: compile
it into a folder, copy `meta.json`, `words.dawg`, `paradigms.array`, `suffixes.json` and
`gramtab-opencorpora-int.json` into `pymorphy3-dicts-ru-test/pymorphy3_dicts_ru/data/`, the README to
`pymorphy3-dicts-ru-test/README.rst`, and tar and gzip that folder.

`frequency/` is the frequency command's fixture: `ru_list.txt`, a hand-made twenty-line list in FrequencyWords' format
(lower-case form, a space, a count; no upstream text) whose forms are the sample's words and table forms (люди for
человек, лет for год, еще and идет written with е for ё, a homograph form замок, a name, junk and two malformed
lines), `pin.json` (its size and SHA-256) and `stoplist.tsv`. `golden-frequency/` is what `frequency` writes for it
from the sample's `ru-words` (rewritten by `-run FrequencyGolden -update`).

`levels/` is the levels command's fixture (#718): `openrussian-levels/words-levels.csv`, a hand-made twenty-row file in
the format of OpenRussian's levels and rank export (`id,bare,accented,rank,level`; no upstream rows) whose words are
the sample's (a stress that differs from `ru-words`' (ма́ркер), the homographs за́мок and замо́к at different levels,
the noun and the verb стать, a word `ru-words` lacks (мем), rows without a level), a stand-in `LICENSE`, `levels-pin.json`
(their sizes and SHA-256) and `levels-overrides.tsv`. `golden-levels/` is what `levels` writes for it from the sample's
`ru-words` (rewritten by `-run LevelsGolden -update`).
