# Russian word frequency (subtitles)

How often Russian words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](https://github.com/hermitdave/FrequencyWords) list for Russian (OpenSubtitles 2018, [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)). qinqin added the counts of every form of a word to its dictionary form, using the words and inflection tables of [OpenRussian](https://en.openrussian.org) (CC BY-SA 4.0, the ru-words pack); a form that may belong to several words counts for those its other forms show to be in use, and a form written with е for ё counts for the ё word only when that is the one reading. A reviewed list of words (names, мат, and words whose count belongs to another word) takes no count. The words of the Top 2000 were reviewed by agents acting as native-speaker teachers of Russian, not yet by a person.

- Licence: CC BY-SA 4.0 (see LICENSE)
- Credit: FrequencyWords by Hermit Dave (https://github.com/hermitdave/FrequencyWords, commit 525f9b5), from the OpenSubtitles 2018 corpus (opus.nlpl.eu); word forms grouped by the words and tables of OpenRussian.org's export (https://github.com/Badestrand/russian-dictionary)
- Input: https://github.com/hermitdave/FrequencyWords at commit 525f9b560de45753a5ea01069454e72e9aa541c6, content/2018/ru/ru_full.txt (282 bytes, SHA-256 d5c04dc2e60ceabd8e0cbfa445868c4601fd1d1a47d59095fbd05fa2cadab48c; server/tools/russianpacks/frequency-pin.json), and ru-words
- 15 words ranked; words kept out by server/tools/russianpacks/frequency-stoplist.tsv: 2
- Built by server/tools/russianpacks (docs/wiki/Data-and-licences.md).
