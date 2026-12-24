# Malay for travellers: review notes

`course.json` (a specialised course of 12 units in 3 sections: getting there, out and about, when things go wrong) was
written for qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the manifest's
attribution and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (the builder, 2026-12-24).** Sections, units, notes, build items, checks and one short dialogue per unit,
   in Malaysian Malay (not Indonesian) for learners at about A1–A2, with explanations in English. Each unit lists its
   own words (`words`), looked up in the Malay dictionary on the server; twelve `ms-grammar` lessons are reused, one
   per unit. Every listed word was checked against a real fill (`TestSpecialCoursesRealFill`).
2. **Two teachers, independently**, with the whole course:
   - `ms-teacher-1`: a native speaker from Penang who teaches Bahasa Melayu to expatriates and has worked in tourism.
   - `ms-teacher-2`: a native speaker from Johor Bahru who writes A1–A2 textbooks, strict about DBP standard spelling.
   They raised 77 items (8 must-fix, 4 each; two of them the same).
3. **Adjudicator** (`ms-adjudicator`: the head of a Malay-for-foreigners programme in Kuala Lumpur), who decided every
   item: 76 applied (some in another form), 1 rejected, and the teachers' lists of missing topics left for the owner.

## What the review changed

- **Facts.** Johor went back to a Saturday–Sunday weekend on 1 January 2025: only Kelantan, Terengganu and Kedah keep
  Friday–Saturday (checked on the web). The autogate tip says many nationalities can use it and to check yours (the
  list grew in 2024). Tax-free shopping: no general tourist refund since the GST refund ended in 2018, Langkawi and
  Labuan are duty-free, "rules change, so ask in the shop". Malays are Muslim (not "most"); a "No pork" sign is not
  halal certification. In a Chinese temple shoes come off only where a sign or a row of shoes says so. Dengue: only
  paracetamol, not ibuprofen or aspirin. ETS trains sell out at weekends and on holidays.
- **Things that would mislead a traveller.** Teh O and kopi O come *with sugar*; kosong is without (new example
  "Satu kopi O kosong."). *Daging* alone is heard as beef: the vegetarian line is now "Saya vegetarian. Saya tak makan
  daging, ayam atau ikan." Peanuts are *kacang tanah*. A delayed flight is *lewat*, postponed is *ditangguhkan*;
  *ditunda* (which Malaysians hear as "towed") is gone. The socket in the SIM shop is *soket*; *palam* is the plug.
  "Makan dua biji setiap kali" replaces the ambiguous *sekali*.
- **Natural Malaysian Malay.** City trains are *tren* (LRT, MRT), *kereta api* is the KTM and intercity train.
  *Ada lawatan berpemandu?* instead of the doubled *adakah ada*; *Kami pinjamkan jubah dan tudung* (lend, not give);
  *buat mengantuk tak?*; *Boleh minta bil / resit / salinan?* instead of the calque *Boleh saya dapat ...?*;
  *tunjukkan di peta*; *yang terdekat*; *Saya kehilangan pasport* (no second *saya*); *Tak ada air panas*;
  *Saya boleh cakap Melayu sikit saja*; *Ada tempat menarik tak kat sini?*; *seorang diri*; *Bang, berhenti depan tu,
  ya* (and no *-lah* on an order); the refund request softened to *Boleh pulangkan wang saya?*; *Boleh tukar?* for an
  exchange. Two-speaker example lines split.
- **Spoken and standard forms.** Spoken *nak, tak, dah, kat* are now explained in Unit 1, and *nak* is the spoken form
  of *hendak* everywhere. The notes give what people actually say beside the formal word: *aircond*, *line*,
  *password*, *handphone*, *check-in*, *buka kasut*, S/M/L sizes, "dua belas lima puluh", *anne* and *air suam* at a
  mamak, *peragut* beside the slang *mat ragut*, *jejantas*, *kolam renang*. DBP spelling: *mak cik*, *pak cik*,
  *bos*, *dal*, *baharu*. Family words are kept in translations ("Kak (sister)", "dear").
- **Gaps closed inside units.** A Grab and taxi call in tr-phone (the brief's "calling a hotel or a taxi"), eSIMs,
  diarrhoea and a cold in tr-health, *Assalamualaikum* / *Waalaikumussalam*, race and the royal families next to
  religion and politics, the *helai* classifier.
- **Word cards.** Every listed word is now used in its unit. Added *tren, bertolak, lintas, termasuk, deposit, cukai,
  kacang tanah, bil, helai, kasut, sewa, sejuk, denggi, tertinggal, cedera, batalkan*; dropped or swapped *laluan,
  selekoh, bersih, kolam, murah, taman, luka, curi, pesan, tunda, batal*.
- **Word cards show the meant meaning (step 4b).** The fill was run with `QINQIN_COURSE_GLOSSES=1` and every one of the
  listed words' first glosses was read. Malay has no separate readings to pin, so where the first gloss was not the
  unit's meaning the word was dropped or swapped: *sampai* ("until"), *tangguh* ("tough"), *pemandu* ("driver", where
  the unit means a guide), *panggil* ("to invite"), *pesan* ("message", not "to order"), *kipas* (a hand fan),
  *talian* ("wire, cable"), *batal* ("invalid", now *batalkan*, "to cancel"). Accepted as close enough: *naik*
  ("to go up", also "to get on"), *bungkus* ("wrap"), *tawar* ("to offer"), *daftar* ("register"). The course now has
  217 words, all found in the dictionary, 0 unplaced.

## Word cards after contract 295

A listed word can now carry the meaning its card shows (`W(word, meaning=...)` in the source), so the words dropped
in step 4b came back where the unit uses or teaches them: *sampai* "to arrive" (tr-airport), *pemandu* "guide"
(tr-sights), *kipas* "electric fan" (tr-hotel, with the new line "Kipas dalam bilik saya rosak."), *panggil* "to call"
and *talian* "phone line" (tr-phone, new line "Maaf, talian tak jelas."), *pesan* "to order (food)" and *tangguh*
"to postpone" (tr-problems, used as *ditangguhkan*). *Kolam* stays off: tr-hotel is at 20 words and *kolam renang*
is taught in the note. The words kept as close enough, and others whose first gloss was loose, now show the unit's
meaning: *naik* "to get on (a vehicle)", *turun* "to get off; to go down", *pelepasan* "departures", *sebelah*
"next to; side", *belakang* "behind; back", *lintas* "to cross", *daftar* "to register; check in/out", *bungkus* "to
take away", *tawar* "to bargain", *sewa* "to rent; hire", *kehilangan* "to lose (something)", *bateri* "battery",
*maaf* "sorry; excuse me", *minta maaf* "to apologise", *sudah* "already". New example lines give *pelepasan*, *naik*
and *tawar* a Malay line of their own. No entry keys were needed (one entry per spelling). 224 words, 0 unplaced;
every `[course]` gloss line was read.

## Not applied, and why

- Teacher 2's "Saya belajar melalui internet" (item 20): teacher 1's "Saya belajar guna aplikasi" is what a learner
  would really say and uses a word the course teaches.
- Partly: *babi* and *salinan* were not added as cards (their units are at the 20-word limit; both stay in the text),
  and *Kastam*, *soket*, *selesema*, *cirit-birit*, *aircond*, *peragut* are taught in the notes only, as they are not
  in the dictionary. *Yang paling dekat* stays in tr-lost: it is correct, and *terdekat* is taught in tr-health.

## Left for the owner

Topics from both teachers that need a new page or note, or a fact that should be checked when it is written:

- **Islands and boats, with the monsoon** (both): east-coast islands and many resorts close from about November to
  February or March, and ferries stop; the jetty (*jeti*), a boat ticket. *Recommended*: one page in tr-tickets.
- **Sabah and Sarawak immigration** (both): a passport check and a new stamp even from Peninsular Malaysia.
  *Recommended*: one line in tr-airport.
- **Money** (both): money changers (*pengurup wang*), ATMs, DuitNow QR and foreign e-wallets. *Recommended*: a page in
  tr-shopping.
- **Public toilets** (both): a fee of 20 sen to RM1 in some, often no paper. *Recommended*: one line in tr-airport.
- **Ramadan** (both): opening hours, not eating openly in front of people fasting, the *bazar Ramadan*.
  *Recommended*: a line in tr-cafe; the festival belongs to the culture course.
- **Water and heat** (both): bottled or filtered water (*air mineral*), sun, afternoon storms. *Recommended*: a line in
  tr-cafe or tr-health.
- **Hospitals** (teacher 1): higher rates for foreigners at government hospitals, a deposit or insurance guarantee at
  private ones. *Recommended*: one line in tr-health, checked first.
- **Tourist Police** and the police counters at KLIA (teacher 1). *Recommended*: one line in tr-lost, checked first.
- **Numbers and addresses** (teacher 2): phone numbers digit by digit, *Jalan / Lorong / No.* *Recommended*: a page in
  tr-directions.
- **Greetings by time of day** (teacher 1): *Selamat tengah hari* vs *Selamat petang*. *Recommended*: a line in
  tr-smalltalk.
- **Other cities** (teacher 1: Penang transport, the free CAT bus) and **Johor–Singapore crossings** (teacher 2: the
  Causeway, the RTS Link). *Recommended*: later, or in a graded story; the RTS Link's status must be checked then.
- **Alcohol** (teacher 2). *Recommended*: leave to the culture course.
