# Korean word frequency (subtitles)

How often Korean words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](https://github.com/hermitdave/FrequencyWords) list for Korean (OpenSubtitles 2018, [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)). The list counts words as written between spaces (내가, 갔어요, 학교에서는); qinqin added each one's count to the dictionary words its particles and endings lead back to (나, 가다, 학교) and to the particles themselves, using its own word-form rules (the ko-lemma pack) and the headwords of the Basic Korean Dictionary (ko-words). A form that can be read several ways counts for the most basic word by the dictionary's learner level. The ranks are not yet reviewed by a person.

- Licence: CC BY-SA 4.0 (see LICENSE)
- Credit: FrequencyWords by Hermit Dave (https://github.com/hermitdave/FrequencyWords, commit 525f9b5), from the OpenSubtitles 2018 corpus (opus.nlpl.eu); word forms led to their dictionary words by qinqin's ko-lemma rules and the Basic Korean Dictionary's headwords
- Input: https://github.com/hermitdave/FrequencyWords at commit 525f9b560de45753a5ea01069454e72e9aa541c6, content/2018/ko/ko_full.txt (204 bytes, SHA-256 09d22b982e67e90c4bfc02b1767b36c44c248aaf444c4ae1f8fe6c3ec8cdc305; server/tools/koreanpacks/frequency-pin.json), ko-words and ko-lemma
- 11 words ranked; words kept out by server/tools/koreanpacks/frequency-stoplist.tsv: 0
- Built by server/tools/koreanpacks (docs/wiki/Data-and-licences.md).
