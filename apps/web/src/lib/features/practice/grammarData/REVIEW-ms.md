# Malay grammar drills: review notes

`ms.json` holds the data of the two Malay drills of Practice: per verb root the sentences of **Verb prefixes** (one gap
`___`, the form that fills it, three forms that do not, an English translation) and, for **Counting words**, the
counting words (penjodoh bilangan) with what each counts and everyday nouns with every counting word accepted for them,
the usual one first. Licence: CC BY-SA 4.0 (`NOTICE`).

**Status: reviewed by agents, 3 rounds, the last clean.** Written for qinqin, not yet reviewed by a person
(`humanReviewed: false`).

## How the file was made (2026-12-23)

- **Words**: chosen from the verbs and nouns placed A1 to B1 in `ms-levels`
  (`server/tools/malaypacks/levels-placements.tsv`); the dictionary only helped choose them. The short English
  meanings, sentences and translations were written by the project.
- **Writing**: one agent acting as a teacher of Malaysian Malay (DBP standard, not Indonesian) wrote 100 roots with
  their sentences: two for a meN- verb (active, then passive with di- and a third-person agent or oleh, never a frame
  where a bare-root passive with saya, kami or awak would also be right), one for a ber- verb. Wrong choices are other
  prefixed forms of the root that do not fit the sentence, at most one wrong sound change of meN- (menbaca, mentulis)
  or a common misspelling (merubah, menganggu, berkerja), never the bare root. Another wrote 18 counting words and 158
  nouns.
- **Round 1** (two fresh teacher agents): 6 sentence fixes (berangkat of a plane is Indonesian: dropped; diberi with
  the recipient as subject; membahagikan and dibahagikan for sharing out; tukang kebun; Tanah Tinggi Cameron) and 7
  noun fixes (helai also for resit and poster, biji for biskut, keping for tembikai and kain, kayu "piece of wood" with
  keping and ketul; sampul dropped: an envelope is sampul surat).
- **Round 2**: memberi with the person as object (Cikgu memberi kami …), penyabar and dihentikan replaced as wrong
  choices (a teacher might accept them), papan also takes bilah.
- **Round 3**: no findings.

Result: 100 roots, 183 sentences; 18 counting words, 157 nouns. The app never offers as wrong a counting word the
noun's list names, and never buah for a noun counted with neither orang nor ekor (buah counts things in general).

Review inputs and answers are kept outside the repository (the project's working files).
