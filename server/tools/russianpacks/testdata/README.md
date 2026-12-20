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
meaning (переборот). `nouns.csv` keeps the export's CRLF line ends; the other files have LF.

`golden/` is what `build` writes for it (`go test ./tools/russianpacks -run Golden -update` rewrites it after a
deliberate change; read the diff).

`opencorpora/` is hand-made test data for `forms` (#716), written for these tests and not taken from OpenCorpora:
`dict.opcorpora.xml` is thirteen lemmas in OpenCorpora's XML format (a noun with ё, an infinitive with its finite
forms and a participle linked to it, an adjective with its comparative and short forms, a pronoun-adjective, a proper
name, a finite verb without its infinitive, an abbreviation with dots, a link type that files nothing),
`statement.html` and `statement-other.html` stand in for the downloads page (a CC BY-SA 3.0 statement and one that is
not), and `by-sa-3.0.txt` for the legal code. `golden-forms/` is what `forms` writes for the sample and that file
(`forms.tsv` uncompressed; `go test ./tools/russianpacks -run FormsGolden -update` rewrites it).
