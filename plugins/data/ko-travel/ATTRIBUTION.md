# Travel Korean

A specialised course beside the Korean course (`ko-course`): the Korean a traveller in Korea needs, about TOPIK I
level 2, with explanations in English and German. Three sections: getting there (airport, tickets and transport,
asking the way, the hotel or guesthouse), out and about (restaurant and café, shopping, sightseeing, small talk) and
when things go wrong (pharmacy and doctor, lost things and emergencies, phone and internet, complaints and changes),
with local tips for Korea (transport cards such as T-money and tapping off the bus, KTX without ticket gates, Naver
Map and KakaoMap, Kakao T taxis, no tipping, paying at the counter, free side dishes, hanbok and the palaces,
pharmacies and clinics, convenience stores, 112, 119 and the 1330 tourist line, plugs and SIM cards). Format:
`docs/contracts/courses/README.md` (`kind: "special"`).

## Authorship and licence

- Author: written for qinqin by the project. The units and their order, the explanation notes, the quick checks, the
  choice of words for each unit, the sentences to build, the dialogues and their English and German translations are
  original; nothing was copied or paraphrased from a textbook, a travel guide, a website or a published word list.
  The set phrases taught (저기요, 계산해 주세요, 여보세요 …) are common Korean usage.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers, not yet by a person.

## What the pack holds

`course.json` only. The words each unit lists are written forms (dictionary headwords such as `갈아타다`,
`교통카드`); each server looks them up in its installed Korean dictionary, so a word's meanings follow that
dictionary's licence. The grammar lessons it names (`l1-itda`, `l2-buteo-kkaji`, `l2-euro`, `l3-ado`, `l1-juseyo`,
`l2-a-boda`, `l2-l-su-itda`, `l3-neyo-gunyo`, `l2-aseo`, `l1-past`, `l2-myeon`, `l3-a-juda`) are those of the bundled
`ko-grammar` pack, shown in German from `ko-grammar-de`, in Croatian from `ko-grammar-hr`, in Japanese from `ko-grammar-ja`, in Chinese from `ko-grammar-zh`, in Spanish from `ko-grammar-es` and in Russian from `ko-grammar-ru`. The source the file is generated from lives outside the
repository (`gen.py` and its units); edit the generator, not the JSON, when it is at hand.
