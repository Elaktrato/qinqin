# plugins/data/ko-travel/course.json second review
Reviewer: native Korean teacher from Seoul who teaches travel Korean to tourists (T-money, KTX, K-ETA, tax refund, Naver Map/Kakao T, convenience stores, 찜질방)
Items read: 12 units (12 dialogue texts with en/de translations), 24 notes (48 pages, 180 examples, 62 checks), 75 build sentences, 240 listed words

## Fixed (applied)
- tr-hotel, text body (호텔 프런트에서), breakfast line: `아침 일곱 시부터 열 시까지 이 층 식당에서 드실 수 있습니다.` → `아침 일곱 시부터 열 시까지 2층 식당에서 드실 수 있습니다.` In Hangul, 이 층 reads first as "this floor", not "the second floor". The translations say "second floor" / "im ersten Stock", and Koreans write floors with digits (2층). No new vocabulary: the text already uses digits (805호, 5호차, 4번).

## Suggestions (not applied)
- tr-airport text: `일 층 편의점` would more often be written `1층 편의점`. It is not ambiguous, so it was left as it is.
- tr-smalltalk text: the auntie mixes honorific and plain forms (`오셨어요`, `입에 맞으세요` but `한국은 처음이에요?`, `한국 음식은 어때요?`, `부산에는 왜 가요?`). Mixing like this is natural in speech. `부산에는 왜 가세요?` (or `무슨 일로 가세요?`) would fit the REVIEW's "consistent honorifics" aim better.
- tr-health, doctor note example: `보험 서류로 영수증하고 진료비 세부 내역서 주세요.` is understandable. `보험 청구용으로 …` is the more usual wording.
- tr-tickets, train-taxi check: the wrong answer `서울역부터 가 주세요` can mean "go to Seoul station first" when there are several stops. In the single-stop prompt it is still wrong, but a cleaner distractor would be `서울역에서 가 주세요`.
- Facts to re-date regularly (all correct today, but they change): the 15,000-won tax-refund minimum, the Gyeongbokgung fee (3,000 won) and its Tuesday closing day, the Seoul late-night taxi surcharge, Google Maps' limited directions in Korea, and Naver Map vs KakaoMap English support. Entry formalities (K-ETA exemption, the e-Arrival card) are still missing, as the REVIEW's owner list already notes.

## Needs the same fix elsewhere
- None found. The hotel breakfast line is only in this file.
