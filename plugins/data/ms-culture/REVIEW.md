# Malaysian culture: review notes

`course.json` (a specialised course of 12 units in 3 sections: people, everyday life, the country) was written for
qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the manifest's attribution
and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (the builder, 2026-12-24).** Sections, units, two notes per unit, build items, checks and one reading text
   per unit (a letter, a blog post, an interview, a dialogue, an e-mail, a quiz...), in Malaysian Malay for learners at
   about A2–B1, with explanations in English. Each unit lists its own words (`words`), looked up in the Malay dictionary
   on the server; twelve `ms-grammar` lessons are reused, one per unit. Every listed word was checked against a real
   fill (`TestSpecialCoursesRealFill`).
2. **Two teachers, independently**, with the whole course:
   - `ms-teacher-1`: a native speaker who teaches Malay to foreigners in Kuala Lumpur.
   - `ms-teacher-2`: a native speaker from Kuching, Sarawak, who teaches Malay to expatriates, asked to look at how
     fairly the course shows Malaysia's peoples and faiths, and Sabah and Sarawak.
   They raised 96 items (53 and 43; 3 must-fix, the *malam Sabtu* error raised by both).
3. **Adjudicator** (`ms-adjudicator`: the head of a Malay-for-foreigners programme in Kota Kinabalu, Sabah), who
   decided every item: 88 applied (several in another form), 8 not applied (4 of them items where the teacher
   proposed no change), and the teachers' lists of missing topics left for the owner.

## What the review changed

- **Facts (checked on the web).** Primary school: traditionally the year a child turns seven; from 2027 parents may
  choose six, and at the time of writing the ministry will decide later whether six becomes the rule (The Star, Jan
  and Nov 2026); the check asks "traditionally" and accepts the new option; SPM "at about seventeen (sixteen for those
  who started at six)". Ramadan is "around February in these years" (19 February 2026, about 8 February 2027), Hari
  Raya Haji "around May", Awal Muharram and Maulidur Rasul around June and August, with processions placed at
  Maulidur Rasul. The MRT: two lines and a third *planned* (the Circle Line is still in land acquisition, building
  expected from 2027), not "being built". Sarawak Day (22 July, a state holiday since 2016), Niah as a World Heritage
  Site (2024) and Pandelela Rinong's 2012 bronze were checked before they were added.
- **Errors fixed.** *Malam Sabtu* is Friday night: the weekend dialogue now says *Malam Ahad*, and the weekend note
  teaches the trap (and *Sabtu malam* in speech). *Malam 31 Ogos* is translated "the eve of 31 August, at midnight".
  *Datin* is the title of a Datuk's wife; Datuk and Tan Sri come from the King, the rulers or the governors (so Sabah,
  Sarawak, Penang and Melaka are included). *Adik* is for someone younger. The akad nikah: the wali marries the bride
  to the groom, who accepts. The pantun is "most commonly" four lines; *katak di bawah tempurung* is a peribahasa, and
  the note now names short idioms (buah tangan, air tangan, kaki sukan) as simpulan bahasa. P. Ramlee's songs are
  *didengar*, his films *ditonton*. The year text counts its festivals right.
- **Tone: rules made habits.** "Many Malays" eat with their hands and point with the thumb; red is lucky "for many
  Chinese"; siblings "usually" use abang/kakak; parents seen "often", not every week; "more than three times a day";
  toy dogs avoided "by many"; "many Sabahans add bah" (the "speak slowly" line is gone); Insya-Allah explained as a
  sincere intention for many Muslims, in the note and in the agony-aunt text; *Jangan cakap begitu. Itu kurang ajar.*
  instead of calling the listener rude; Friday prayer for "the Muslim men".
- **Sabah, Sarawak and the faiths (teacher 2's balance items, small lines inside units).** *Aku/kau* is everyday in
  Sabah; a Kadazandusun name; Christian weddings and Iban or Kadazandusun celebrations; halal and non-halal stalls in
  Borneo; a longhouse visit (tuai rumah, ruai, tuak); sape, ngajat and sumazau; Kaamatan and Gawai told apart, with
  their greetings; Sarawak Day; Malaysia Day as Malaya, Sabah, Sarawak and Singapore together forming Malaysia (a
  holiday everywhere since 2010); immigration control and Labuan; Borneo food and peoples (Melanau, Malay and Chinese
  communities); Hakka and Foochow, and the indigenous mother tongues, with *Bahasa ibunda saya bahasa Iban*; a Kadazan
  friend and the tamu in the Sabah e-mail; Gawai in Kuching in the year text (its narrator now lives in KL, where Batu
  Caves is); the Borneo World Heritage Sites and Pandelela Rinong; a church beside the mosque and temples; young people
  from Borneo in the peninsula.
- **Natural Malay and English.** *Saya patut panggil encik apa?*, *rakan sekerja baharu*, *buat silap*, *Jom ... !*,
  *dibuat*, *Jangan letak kaki...*, *Kalau lalu di depan orang tua...*, *sayang keluarga saya*, *Tol dibayar dengan
  kad*, *Waktu kerja saya...* (jam kerja explained as the legal term); "mixed rice", "the country's diversity",
  "Mid-Autumn (Lantern) Festival", "kor kor / ah hia"; uniforms by level; matriculation; festival greetings for every
  community in cu-year (Gong Xi Fa Cai, Selamat berpuasa, Selamat Hari Gawai, Merdeka, Deepavali, Krismas).
- **Word cards.** Added *memalukan, niat, kecewa, gotong-royong, gereja, bunga raya*; moved *hidangan* to cu-home (where
  it is used); dropped *malu, tak payah, keris, sediakan payung sebelum hujan, anak muda* and the unused *pulau*;
  *barat*, *lantai*, *biskut* and *tong sampah* are now used in their units. 230 words, all in the dictionary.
- **Word cards show the meant meaning (step 4b).** The fill was run with `QINQIN_COURSE_GLOSSES=1` and every listed
  word's first gloss was read, before and after the changes. Malay readings cannot pin an entry, so mismatches were
  dropped or swapped (below). Accepted as close enough: *tuan rumah* ("house owner"; the note says "literally the house
  owner; here, the host"), *hormat* ("respectful"), *sewa* (a noun), *desa* ("town, village"; the note says
  "the countryside, villages"), *nasi campur* ("economy rice", which the note now names as the Singapore English term).

## Word cards after contract 295

A listed word can now carry the meaning its card shows (`W(word, meaning=...)` in the source), so the words kept off
the lists for their first gloss came back: *malu* "embarrassed; ashamed" and *tak payah* "no need; don't bother"
(cu-polite), *belanja* "to treat (pay for)" (cu-table), *anak muda* "young people" (cu-today). *Sediakan payung
sebelum hujan* stays taught in cu-icons' note and example only: the unit is at 20 words, none of them a filler. The
words accepted as close enough, and others whose first gloss was loose, now show the unit's meaning: *tuan rumah*
"host", *hormat* "respect", *sewa* "to rent" (cu-today), *desa* "countryside; village", *nasi campur* "mixed rice",
*jemput* "to invite; please (do)", *maaf* "sorry; excuse me", *minta maaf* "to apologise", *hari raya* "Hari Raya
(Eid)", *kaum* "ethnic group", *orang asli* "indigenous peoples (peninsula)", *lepak* "to hang out". New example
lines give *hormat*, *tuan rumah* and *desa* a Malay line of their own. No entry keys were needed (one entry per
spelling). 234 words, 0 unplaced; every `[course]` gloss line was read.

## Not applied, and why

- *teh tarik* and *mamak* instead of *sudu* and *garpu* (teacher 1): both are already cards in `ms-travel`, while
  *sudu* and *garpu* are used in cu-table's note and text.
- *hormat* and *sewa* (teacher 1): the cards are close enough; *buah* and *mohon* are used in cu-home and stay.
- *darjah* stays (teacher 1 came to the same view), and three items only confirmed facts or a word with nothing to
  change.
- Partly: the longhouse tip does not teach touching the glass to decline tuak (not something I could confirm as the
  general custom); "pork is common in non-Muslim homes" and "the bigger of the two national days" were left out as
  unverified; *laksa*, *tuak* and *tapai* are not cards (the units are at 20 words, and *tuak*'s card says palm wine).

## Left for the owner

Topics from both teachers that need a new page or note (recommendation in each):

- **Islam in daily life for non-Muslims** (both): the azan, the surau in malls and offices, Ramadan courtesy (not
  eating in front of fasting colleagues, invitations to buka puasa). *Recommended*: one page in cu-polite or cu-year.
- **Visiting a mosque or temple** (teacher 1): dress, shoes, prayer times, not walking in front of people praying.
  *Recommended*: one page in cu-icons.
- **Funerals and condolences across faiths** (both): *takziah* (a dictionary entry with a good gloss), Al-Fatihah, a
  Malay house of mourning, a Chinese wake and the white envelope. *Recommended*: one page in cu-family.
- **Particles and code-mixing** (both): lah, kan, meh, kot, je; Manglish and bahasa rojak; Malay as the shared language
  between communities. *Recommended*: one page in cu-regions' speech note.
- **More festivals and communities** (both): Chap Goh Mei, Qingming, the Hungry Ghost month, Ponggal, Vaisakhi and the
  Sikhs, the Peranakan, Kristang and Chitty, the rulers' birthdays. *Recommended*: one line each in cu-year and
  cu-regions, dates checked when written.
- **Sabah and Sarawak as places to live** (teacher 2): Kuching and Kota Kinabalu, the longhouse *bilik*, English in
  Sarawak, mixed-faith families, Christian life beyond Christmas. *Recommended*: the planned graded story set in Sabah,
  plus one page in cu-regions.
- **Orang Asli today** (teacher 2). *Recommended*: one careful line in cu-regions.
- **Time and punctuality** (teacher 1). *Recommended*: a line in cu-work only if it can be written without the
  stereotype; otherwise leave it.
