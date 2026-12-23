# Malay glossary (qinqin, ms)

Standard Malay of Malaysia (`ms`, Bahasa Melayu), as Malaysian software uses it (Google, Microsoft and Apple in
Bahasa Melayu, Malaysian government sites). The typical reader is a Malaysian who learns Japanese, Chinese, Korean or
German, or a learner of Malay who wants the interface in Malay, on a phone.

- **Malaysian, not Indonesian.** Use the Malaysian word every time: kerana (not karena), boleh (not bisa), sila
  (not silakan), maklumat (not informasi), kata laluan (not kata sandi), e-mel (not surel/email), fail (not berkas),
  muat turun / muat naik (not unduh / unggah), pelayar (not peramban), pelayan (server; not server), tetapan (not
  pengaturan), padam (delete; not hapus), batal (cancel), cari (search), akaun (not akun), pengguna, kumpulan (not
  grup), rakan (friend; not teman), telefon (not telepon), kereta, wang, masa (time; waktu is fine for a clock time),
  minggu, bulan, tahun, betul (correct; not benar for "correct answer"), salah, faham (not paham), fikir (not pikir),
  percuma (free of charge; not gratis), mula/mulakan (not mulai), cuba (not coba), sahaja/saja, sudah, belum,
  tidak (never "nggak", "gak", "enggak").
- **Spelling:** Malaysian spelling (Pedoman Umum Ejaan Bahasa Melayu): kualiti, aktiviti, universiti, statistik,
  kategori, sistem, versi, sesi, organisasi, notifikasi is acceptable but pemberitahuan is preferred, profil,
  aplikasi, teknologi. Doubled words with a hyphen (kad-kad, perkataan-perkataan), but prefer a plain noun with a count
  or a quantifier (beberapa kad, semua kad) over doubling.
- **Address:** the learner is **anda**, written lowercase in running text (as Google ms does), capital only at the start
  of a sentence. Never "kamu", "awak", "engkau". Mails use anda too.
- **Buttons and menu items** use the plain verb (the imperative): Simpan, Batal, Padam, Tambah kad, Mula belajar,
  Teruskan, Tutup. Instructions in prose use the imperative too, often with "Sila" for a polite request in a
  message (Sila cuba lagi.), but not on buttons.
- **Sentence case** in titles and buttons (Tetapan akaun, not Tetapan Akaun).
- **No plural forms.** Malay has one plural category, `other`. Every ICU plural becomes
  `{count, plural, other {...}}` with only the `other` branch: `{count, plural, other {# kad}}`. Never double the noun
  after a number (`# kad`, not `# kad-kad`). Where English drops the number in `one` ("a card") and that matters, write
  the `other` branch with `#` anyway: `{count, plural, other {# kad dipadam.}}`.
- **Arguments** (`{name}`, `{deck}`, `{language}`, `{count}` …) keep their exact spelling and braces. Malay has no case
  or gender, so most sentences take the argument as it is. Keep word order natural: Malay puts the modifier after the
  noun (dek {name}, bahasa {language}, kad baharu). `{language}` arrives as an English or interface-language name; write
  "bahasa {language}" only where the name alone would read oddly.
- **Personal pronouns for other people:** dia (he/she) or the name; there is no gender in Malay, which suits `{name}`.
- **Passive voice** (di- + verb) is natural for things: Kad dipadam. Disimpan. Kata laluan ditukar.
- FSRS, Anki, PWA, qinqin, XP, HSK, JLPT, TOCFL, TOPIK, OCR, CSV, URL, API, SMTP, OIDC, S3, WebAuthn, AI and every
  dictionary, pack, font and licence name stay as they are. Language names in Malay as Malaysians write them: Inggeris,
  Jepun, Cina (bahasa Cina; Mandarin where the English says Mandarin), Korea, Jerman, Perancis, Sepanyol, Portugis,
  Rusia, Croatia, Lithuania, Melayu, Indonesia, Itali, Arab.
- **Keep ICU syntax and markup exactly:** `{count, plural, ...}`, `{x, select, ...}`, `#`, `<b>…</b>`, `<a>…</a>`,
  `\n`, Markdown links, placeholders such as `{n}` inside branches. Never translate a placeholder name or a
  `select` key.

## Typography

- Quotes: straight double quotes "…" for a button, screen or setting named in running text (tekan "Simpan"); Malaysian
  software uses "…".
- Settings paths: "Tetapan → Akaun".
- Ellipsis: one `…` as in the English (Memuatkan…, Menyimpan…).
- Dash: keep the English dash and spacing.
- Numbers and dates arrive already formatted; never add separators to an argument. `{percent}%` keeps the English
  spacing.
- Keyboard keys stay as printed: Shift, Enter, Backspace, Esc, Tab; Space = Space (or kekunci ruang in prose).

## General phrases

- Loading… → Memuatkan… · Saving… → Menyimpan… · Saved. → Disimpan. · Sending… → Menghantar… · Checking… → Menyemak…
  · Deleting… → Memadam…
- "Could not save." → Tidak dapat menyimpan. · "That did not work." → Tidak berjaya. · Try again / Retry → Cuba lagi ·
  "Something went wrong." → Ada yang tidak kena.
- Cancel → Batal · Close → Tutup · Back → Kembali · Next → Seterusnya · Previous → Sebelumnya · Done → Selesai ·
  OK → OK · Continue → Teruskan · Skip → Langkau · Start → Mula · Finish → Tamat · Confirm → Sahkan · Apply → Guna.
- Delete → Padam · Remove (from a list) → Alih keluar · Clear → Kosongkan · Edit → Edit · Rename → Namakan semula ·
  Copy → Salin · Copied → Disalin · Paste → Tampal · Search → Cari · Filter → Tapis · Sort → Isih · Show more → Tunjukkan
  lagi · Show / Hide → Tunjukkan / Sembunyikan · Add → Tambah · Create → Cipta · Upload → Muat naik · Download → Muat
  turun · Import / Export → Import / Eksport · Share → Kongsi · Send → Hantar · Reply → Balas · Report → Laporkan ·
  Undo → Buat asal · Reset → Tetapkan semula · Refresh → Muat semula · Open → Buka · View → Lihat · Select → Pilih ·
  Change → Tukar · Update → Kemas kini · Install → Pasang · Uninstall → Nyahpasang · Settings → Tetapan.
- Turn on / off → Hidupkan / Matikan · On / Off (state) → Hidup / Mati · Enable / disable (a feature) → dayakan /
  nyahdayakan.
- Tap/click in prose → ketik (works for touch and mouse); type → taip; choose → pilih.
- Yes / No → Ya / Tidak. Optional → (pilihan). Required → wajib.
- Today / yesterday / tomorrow → hari ini / semalam / esok. "{n} days ago" → {n} hari lalu.

## Terms

| English | Malay | Note |
|---|---|---|
| deck | dek | |
| card / flashcard | kad / kad imbas | "kad" alone in the app |
| note (Anki note) | nota | |
| review (flashcards, noun / verb) | ulang kaji / mengulang kaji | "reviews" = ulang kaji; Review (button) = Ulang kaji |
| review (journal: the AI's feedback) | ulasan / beri ulasan | keeps it apart from flashcard ulang kaji |
| due / overdue | perlu diulang kaji / tertunggak | Due tab = Perlu diulang; "3 due" = 3 perlu diulang |
| new / learning / young / mature / mastered | baharu / sedang dipelajari / muda / matang / dikuasai | |
| lapse | terlupa | "terlupa 3 kali" |
| Again / Hard / Good / Easy | Lagi / Sukar / Baik / Mudah | grade buttons |
| suspend / unsuspend | gantung / nyahgantung | |
| bury / buried | tangguh / ditangguhkan (hingga esok) | |
| leech | kad bermasalah | |
| review ahead / cram | Ulang kaji awal / Ulang kaji intensif | |
| interval / stability / difficulty | selang / kestabilan / kesukaran | FSRS |
| streak / day streak | rentetan / hari berturut-turut | "rentetan 5 hari" |
| goal / daily goal | sasaran / sasaran harian | |
| level (XP, HSK, course) | tahap | "tahap N5", "HSK 3" |
| placement test | ujian penempatan | |
| workspace | ruang kerja | |
| study language / interface language | bahasa pembelajaran / bahasa antara muka | |
| explanation language / meaning language | bahasa penerangan / bahasa makna | |
| reader (feature) | Pembaca | |
| lookup / look up | carian / cari | lookup history = sejarah carian |
| popup | tetingkap timbul | |
| entry / headword | entri / kata masukan | |
| reading (of a word) | bacaan | on/kun reading = bacaan on / bacaan kun; Chinese: sebutan where clearer |
| meaning / sense / gloss | makna / makna / terjemahan | |
| example sentence | ayat contoh | |
| cloze | isi tempat kosong | card type label: Tempat kosong |
| reverse card | kad songsang | |
| Listening / Dictation / Speaking | Mendengar / Imlak / Bertutur | |
| Word Salad | Salad Perkataan | |
| Build the sentence | Bina ayat | |
| drill | latih tubi | |
| practice (area / verb) | Latihan / berlatih | |
| course / unit / lesson / section exam | kursus / unit / pelajaran / peperiksaan bahagian | |
| graded reader | bacaan bergred | |
| mistake notebook | buku catatan kesilapan | |
| journal | jurnal | |
| conversation partner (AI) | rakan perbualan | |
| study buddy (mascot) | rakan belajar | |
| pack / data pack | pek / pek data | |
| dictionary / frequency list / sources | kamus / senarai kekerapan / sumber | Sources page = Sumber |
| fonts | fon | |
| backup / restore | sandaran / pulihkan, pemulihan | |
| account | akaun | |
| administrator / admin | pentadbir | "Admin" label → Pentadbir |
| server | pelayan | |
| sign in / sign out / sign up | log masuk / log keluar / daftar | |
| two-step sign-in | log masuk dua langkah | verification code = kod pengesahan; recovery code = kod pemulihan |
| passkey | kunci laluan | as Google ms |
| password | kata laluan | |
| access token | token akses | |
| disable / enable (an account) | sekat / nyahsekat | |
| session (study) / sign-in session | sesi belajar / sesi | |
| offline / sync | luar talian / segerak, penyegerakan | |
| settings / appearance / theme | Tetapan / Penampilan / tema | |
| notification | pemberitahuan | |
| privacy / terms | privasi / terma | |
| group / friend / challenge | kumpulan / rakan / cabaran | |
| achievement / badge / milestone | pencapaian / lencana / pencapaian penting | |
| stats / activity | statistik / aktiviti | |
| leaderboard | papan pendahulu | |
| feed (RSS) | suapan | |
| romanisation | perumian | |
| tone / pitch accent | nada / aksen nada | |
| stroke order / stroke / radical | susunan strok / strok / radikal | |
| measure word / counter | penjodoh bilangan | |
| conjugation / grammar | konjugasi / tatabahasa | |
| shortcut (keyboard) | pintasan papan kekunci | |
| browser add-on | tambahan pelayar | |
| home (screen) | Utama | |
| profile | profil | |
| report a problem | laporkan masalah | |
| budget (AI) | belanjawan | |
| limit | had | |

## Settled during drafting

| English | Malay |
|---|---|
| Dismiss (banner, notice) | Ketepikan |
| Revoke (token, invite, session) | Batalkan |
| Discard (draft) | Buang |
| Approve / Reject | Luluskan / Tolak |
| Deny (permission) / Allow | Tolak / Benarkan |
| dashboard | papan pemuka |
| Defaults / default | Lalai / lalai |
| Preview | Pratonton |
| passphrase | frasa laluan |
| off-site backup | sandaran luar tapak |
| credentials | bukti kelayakan |
| endpoint / issuer | titik akhir / pengeluar |
| link / unlink (accounts) | Pautkan / Nyahpaut |
| comment | komen |
| memory hook | penanda ingatan |
| ready-made decks / starter deck | dek sedia ada / dek permulaan |
| Starter mode | mod Permulaan |
| natural voice | suara semula jadi |
| web push | pemberitahuan tolak web |
| authenticator app | aplikasi pengesah |
| grammar point | poin tatabahasa |
| counters (Japanese) / measure words (Chinese) | penjodoh bilangan (Jepun) / penjodoh bilangan (Cina) where both appear side by side |
| due date of an assignment | tarikh akhir |
| journal Review button / Reviewing… | Ulas / Mengulas… |
| Quotes | always straight "…" in Malay text, also where the English has curly quotes |

## Settled during review round 1

| English | Malay |
|---|---|
| library (books) | pustaka |
| two-factor / two-step sign-in | log masuk dua langkah (never "dua faktor") |
| provider (AI, update) | penyedia (never "pembekal") |
| deploy / redeploy | atur gerak / atur gerak semula |
| apply (an update) | pasang |
| saved (filters, sets, as an adjective) | tersimpan ("Disimpan." stays for the confirmation) |
| Ask (friend request) | Ajak |
| comment on (verb) | memberi komen (never "mengulas", which belongs to the journal review) |
| Try again in a moment | Cuba lagi sebentar nanti |
| grammatical case | kes |
| claim (OIDC) | tuntutan |
| Moderation | Penyederhanaan |
| checksum | hasil tambah semak |
| fallback (model) | alternatif |
| grammar point | poin tatabahasa (never "perkara tatabahasa") |
| hear the pitch / hear the tones | Dengar aksen nada / Dengar nada |
| instead | sebagai ganti |
| sign out everywhere | log keluar daripada semua peranti |
