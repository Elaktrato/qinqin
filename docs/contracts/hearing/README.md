# Was it understood? (#430)

Pronunciation feedback stages 3 and 4 (split from #213, whose stages 1 and 2 are the on-device comparison and pitch
feedback of `pitch/`): after a take on a speaking card or **Say it**, the learner may send it to a speech recogniser,
see what it heard, and where it heard something else, which sound differed. It tests **intelligibility**, not
native-likeness, and the page says that recognition can be wrong.

Server: `server/internal/hearing` (the WAV check, the cleaning of an answer, the comparison and its hints),
`server/internal/ai/hearing.go` (the providers), `server/internal/api/handlers_hearing.go` (the routes). Web:
`apps/web/src/lib/speaking/` (`hearing.ts` the client, `wav.ts` the encoder, `HearingCheck.svelte` the panel).

Fixture: `hearing.json`. Go: `server/internal/hearing/contract_test.go` (limits, comparison, cleaning) and
`server/internal/api/handlers_hearing_test.go` (the routes); web: `apps/web/src/lib/speaking/hearing.contract.test.ts`
(limits, the names of the statuses, the form) and `HearingCheck.dom.test.ts`; automatic subtitles:
`apps/web/src/lib/features/reader/video/autoPieces.contract.test.ts` (the piece limits and the form) and
`server/internal/api/handlers_hearing_subtitles_test.go`.

## Routes

A signed-in user (never an access token); another user's or an unknown workspace is 404 `workspace_not_found`.

| Route | |
| --- | --- |
| `GET /api/hearing?workspace=` | whether a take can be checked: `{available, reason, provider, providerName, model, source}` (`capabilities` in the fixture); `reason` is the error code `POST` would answer (`no_hearing`, `permission_denied`, `ai_disabled`, ...), `""` when available |
| `POST /api/hearing/subtitles` | multipart: `file` (one piece of an audio or video file, below), `workspace`; answers `{text, provider, providerName, model, source}` |
| `POST /api/hearing` | multipart: `file` (the take), `workspace`, `text` (what the learner meant to say, 1 to 100 code points with at least one unit), `reading` (optional: its pinyin or kana, at most 800; used only when it fits the text, one pinyin syllable a Han character or kana, else the server's dictionaries give the reading) |

The answer (`answer` in the fixture; every key always present; `Cache-Control: no-store`):
`{heard, understood, byReading, units, provider, providerName, model, source}`. `heard` is the recogniser's text,
cleaned (below); `model` the model that answered; `source` `own` or `server` (whose key).

`POST /api/hearing/transcribe` (multipart: `file`, the spoken reply, and `workspace`) is a **plain transcription**
for talking with the AI partner (Journal › Talk): the learner speaks a reply, the server
writes it down and answers `{text, provider, providerName, model, source}` (`Cache-Control: no-store`); nothing is
compared. The web app puts `text` into the message field, where the learner reads and edits it before sending. Same
provider choice, rules of what is sent, lane and budget as a check; the recording may be 0.3 to 60 s
(`maxSpokenMillis`), at most 1,921,024 bytes (`maxSpokenBytes`, `uploads/intake.json` rule `transcribe`; 413 says
60 seconds), and `text` is cleaned like `heard` but kept to 1,000 code points (`maxSpokenRunes`, a conversation
message's length). The upload may take five minutes (`totalSeconds`, a minute's take on a slow phone link). The lane
counts calls, not seconds, so a transcription can carry four times the audio of a check; a Whisper-style endpoint's
usage still counts by its seconds.

## Rules

- **Who hears it.** With the person's own keys (their groups allow `aiOwnKey`): the active provider when it can
  transcribe speech, else the first of their other readable keys whose provider can. Otherwise the server's key
  (`aiServerKey`, `ai-server/`) when its provider can. Providers that can: OpenAI (`gpt-transcribe`,
  `POST /audio/transcriptions`), Google Gemini (its chat model with the audio inline) and a custom endpoint whose
  administrator named a **transcription model** (an OpenAI-compatible `POST /audio/transcriptions`, such as a Whisper
  server on the learner's own machine). None: 409 `no_hearing`. The provider and the model are named on the page
  before anything is sent.
- **What is sent.** The recording and the language only: never the text the learner meant (it would steer the
  transcription towards it) and never a prompt to OpenAI-compatible endpoints. Nothing is stored: the recording,
  the text and the answer live in the request; no log line carries them.
- **The recording** (`limits`): a WAV of 16-bit PCM, mono, 16 kHz (the web app resamples the take; every provider
  reads it), 0.3 to 15 s, at most 481,024 bytes (`uploads/intake.json` rule `hearing`). Not a WAV of that format:
  415 `unsupported_audio`; too short: 422 `recording_too_short`; too long or too large: 413 `recording_too_long`.
- **Limits.** A transcription is one AI call of kind `hear`, on its own lane: 120 an hour (`ai.HearingHourlyLimit`),
  one in flight, apart from the journal's 30 and the AI voices' 200. With the server's key it counts on the
  person's monthly budget. A Whisper-style endpoint that reports its usage as seconds of audio rather than tokens
  counts 32 input tokens a second (`ai.AudioTokensPerSecond`, Gemini's rate for audio).
- **Cleaning** (`clean`): the answer is untrusted text. Invalid UTF-8, control, format and private-use characters
  are dropped; NFC; white space collapsed to one space and trimmed; at most 200 code points.

## The comparison (`compare`)

Both texts are split into **units**: each Han character, kana or Hangul block is one, a run of other letters and
digits (a Latin word) one, case-folded; punctuation and spaces are dropped (NFKC first). A target with no unit at all
(only punctuation or emoji) is refused with 422 `invalid_request`. In Chinese and Japanese, when the target has no
digits, a run of one to four digits in what was heard is spelled as Han numerals first (`25` → 二十五, Japanese `110` →
百十; a leading 2 is 两 when the Chinese target has 两), since recognisers often write numbers as digits; the answer's `heard` stays as the recogniser wrote it.

- **Chinese**, when both sides have a reading of one pinyin syllable per Han character (the target's from the card,
  else the server's dictionaries; the answer's from the dictionaries: the longest form at each position): the units
  carry their syllables. Else they are compared as written.
- **Japanese**, when both are written the same, as written; else, when both sides have kana (the target's reading,
  or kana as written; the answer's kana, or the dictionaries' reading of a word written in kanji, but never a single
  kanji followed by kana, a conjugated word the dictionary cannot read safely), as **morae** (katakana as hiragana; a
  small kana joins the one before it; ー becomes the vowel of the mora before it). Else as written.
- **Other languages** compare words as written.

The target is lined up with the answer by the least total cost: a missed or an extra unit costs 1; a substitution
0 for the same unit; in Chinese 0.1 for the same syllable and tone (`same_sound`), 0.4 for the same syllable in
another tone (`tone`), 0.8 when the initial or the final is the same, else 1; in Japanese 0.6 for the same kana
but its (han)dakuten, 0.8 for the same vowel, else 1; as written, 1. On a tie a substitution wins, then a missed
unit. Each step is a unit, in spoken order: `{text, status, heard, hints}` with `status` `ok`, `same_sound`, `tone`,
`different`, `missed` (heard `""`) or `extra` (a unit of the answer). `understood` is `all` when every target unit is
`ok` or `same_sound` and nothing is extra, `none` when none is, `nothing_heard` when the answer has no unit, else
`partly`. `byReading` says whether readings were compared.

**Hints** (stage 4, `{kind, expected, heard, tip}`): in Chinese, for a substituted syllable, the `initial`, the
`final` and the `tone` that differ. y and w are not initials: they spell a final (yan is `ian`, wei `ui`, yu `ü`,
wu `u`, with no initial), finals are written as after an initial (iou as `iu`, uei as `ui`, uen as `un`) and ü as ü,
also after j, q and x; tips name known learner difficulties:
`retroflex` (zh/z, ch/c, sh/s), `palatal` (j/q/x against zh/ch/sh or z/c/s), `aspiration` (b/p, d/t, g/k, j/q, z/c,
zh/ch), `n_l`, `r_l`, `f_h`, `nasal` (-n against -ng, un and ong taken as uen and ueng), `umlaut` (ü against u), `tone`. In Japanese: a missed or extra
っ (`geminate`), ん (`moraic_n`) or vowel that lengthens the mora before it (`length`: the same vowel, う after an
o-row mora, い after an e-row one), with `expected` set when it was missed and `heard` when it was extra; a
substituted mora is `voicing` when it differs only in voicing (a dakuten more or less, が/か, or ぱ against ば), else
`sound` (ぱ against は is p against h, not voicing). The tips repeat the kind for the
Japanese hints.

These hints come from what a speech recogniser wrote down, so they are a first, cheap version of sound-level
scoring. A phoneme recogniser on the learner's own server would score sounds directly: the research spike is in
[Pronunciation scoring research](../../wiki/Pronunciation-scoring-research.md).

## Automatic subtitles

The video page (`/reader/video`, #470) plays an audio file (a podcast) as well as a video, and a file without a
subtitle file can have its subtitles **written automatically** by the same recogniser that checks a take. The page
names the provider and the model, and says what is sent, before anything is. Web:
`apps/web/src/lib/features/reader/video/` (`autoDecode.ts`, `autoPieces.ts`, `autoLines.ts`, `autoSubtitles.ts`,
`AutoSubtitles.svelte`); server: `handleSubtitlePiece` in `handlers_hearing.go`.

- **On the device.** The browser decodes the file's sound to 16 kHz mono (an MP3 a few MB at a time, cut between its
  frames, whose sample counts say where each part starts; any other file whole). The sound is cut into **pieces** at
  pauses: a frame of 20 ms is speech when it is 12 dB above the quiet floor (the 5th percentile of the levels; at most
  6 dB under the median; at least -55 dBFS), gaps under 250 ms are no pause, speech under 100 ms is dropped. A piece
  ends in the middle of the longest silence between 15 and 28 s (else at the quietest 200 ms there) and is trimmed to
  its speech with 200 ms around it; a piece without speech is not sent. Limits: an MP3 of up to 2 hours, another file
  of up to 30 minutes and 250 MB (decoded whole, at the file's own rate before resampling; so is a file named .mp3 whose first read holds no MP3 frames). Each cut
  looks at the next minute of sound only.
- **The route** (`subtitles` in the fixture): the piece is the same WAV as a take, 0.3 to 30 s, at most 961,024
  bytes (intake rule `subtitlePiece`); the same refusals (415 `unsupported_audio`, 422 `recording_too_short`, 413
  `recording_too_long`). The provider is the one `hearingChoice` picks; only the piece and the language are sent
  (Gemini is asked for the spoken words with their punctuation, no timestamps or notes; OpenAI-compatible endpoints
  get no prompt). The answer is cleaned as a take's, at most 1,000 code points. An AI call of kind `subtitles` on its
  own lane: 450 an hour (`ai.SubtitlesHourlyLimit`), one in flight, apart from the checks' 120; with the server's
  key it counts on the person's budget. Gated by `uploadTexts`. Nothing is stored.
- **The lines.** The web app splits a piece's text after each sentence end (`。！？!?…；;`, a full stop before a space,
  a line break) and splits a line with more than 28 letters (Chinese, Japanese, Korean, Thai, Lao, Khmer, Burmese) or
  80 (others) at the comma nearest its middle, else a space, else in half. Each line takes its letters' share of the
  piece's speech still left (pauses skipped); an edge between two lines within 1 s (or a quarter of the line) of a
  pause moves to it, when that leaves the lines after it at least half their share. Lines never overlap. The lines of
  all pieces become a WebVTT file that the page imports like a chosen one (`library/README.md` "Video texts"); a
  file whose name and length match a video text already in the library opens that text instead of writing again.
