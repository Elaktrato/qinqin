# #213 speaking: pronunciation feedback, stages 1 and 2 (pitch tracking on the device)

> **For agentic workers:** REQUIRED SUB-SKILL: use superpowers:executing-plans to work through this plan task by task.

**Goal:** a small, well-tested web module that judges a spoken recording by its pitch, on the device: microphone
capture, a pitch tracker, voicing, a normalised contour, time alignment against the model clip, and the two feedback
stages of #213 — (1) the learner's pitch line beside the model's, aligned in time; (2) Mandarin tones per syllable
against the expected (spoken) tones, and the Japanese downstep against a pitch-accent pattern.

**Binding (owner, issue comment 2026-11-30, design §11):** stages 1 and 2 only; everything runs on the device by pitch
tracking; no speech recognition; nothing is sent to the server; recordings stay on the device and are never stored
server-side.

**Out of scope:** the card screens (CardSpeaking, #359), the practice flows (#134, #136), the recorder's playback and
"keep my recordings" (#136), stages 3 and 4 (later), pitch-accent data (#182).

**Architecture:** `apps/web/src/lib/speaking/`, pure TypeScript, no UI state:

| File | What |
|---|---|
| `resample.ts` | mono mix-down and resampling to the analysis rate (16 kHz), with a low-pass so nothing folds |
| `yin.ts` | the YIN pitch tracker (de Cheveigné and Kawahara 2002), written here from the paper: difference function, cumulative mean normalised difference, absolute threshold, parabolic interpolation; per frame f0, aperiodicity, energy |
| `voicing.ts` | voicing from aperiodicity and an energy gate relative to the loudest frame; octave-jump repair; short islands and gaps removed |
| `contour.ts` | the contour: semitones relative to the speaker's median, a median filter, leading and trailing silence trimmed |
| `align.ts` | dynamic time warping in a band (bounded cost) on voicing, energy and pitch slope |
| `compare.ts` | stage 1: both contours on the model's time line, how far apart they are, and how much was comparable |
| `mandarin.ts` | stage 2: syllables found in the take, each classified against the four tone shapes (Chao letters), compared with the expected tones from pinyin after tone sandhi (`spokenTones`) |
| `japanese.ts` | stage 2: the pitch-accent pattern interface (#182's data does not exist yet), expected high and low per mora, and where the take's downstep falls |
| `analyse.ts` | one entry point: samples in, frames and contour out (what the worker runs) |
| `pitch.worker.ts`, `worker.ts` | the analysis off the main thread, with a direct fallback where workers are missing |
| `microphone.ts` | capture: `getUserMedia` + `MediaRecorder`, decoded to samples; the permission states as data; a test double |
| `PitchLines.svelte` | the two pitch lines, an SVG from tokens, named for screen readers, no animation |
| `lib/testing/speechSignals.ts` | synthetic signals for the tests: harmonic tones with a known contour, chirps, noise, silence |
| `lib/testing/fakeMicrophone.ts` | the microphone test double (a prepared take, or a problem) |
| `lib/testing/SpeakingLab.svelte` | the lab page's component (English only, never ships) |

**Tech:** TypeScript, Svelte 5, vitest (unit + gallery). The lab page for a real microphone is a separate Vite
config under `apps/web/speaking-lab/` (`npm run speaking-lab`) that never enters the app build.

## Rulings

- Ruling: YIN written here from the published algorithm, no library — the algorithm is ~80 lines, a library would add
  a licence and bundle weight for little — cost if wrong: slightly worse tracking than a tuned library; the interface
  (`trackPitch`) lets one replace it.
- Ruling: the analysis runs at 16 kHz with a 25 ms window, 10 ms hop, 60–500 Hz — covers low male voices (incl.
  a creaky 3rd tone) to children's voices; ~11 M multiply-adds per second of audio, so a 10 s take is well under a
  second on a phone in a worker — cost if wrong: very high voices above 500 Hz go untracked (the range is an option).
- Ruling: takes are capped at 20 s (`MAX_TAKE_SECONDS`) — bounded CPU and memory on phones; a card's word or sentence
  is far shorter — cost if wrong: a long sentence is cut (the cap is one constant).
- Ruling: a Web Worker, not an AudioWorklet — the analysis runs once after the take, not live; capture uses
  `MediaRecorder` (supported in the Android WebView) and `decodeAudioData`, which also gives #136 the blob to play
  back — cost if wrong: no live pitch line while speaking (a later AudioWorklet can feed the same `trackPitch`).
- Ruling: the reference is the existing audio clip or AI-voice clip (a Blob); the device voice (speechSynthesis)
  cannot be captured, so with only a device voice stage 1 shows the learner's line alone and stage 2 compares with the
  expected tone shapes only — cost if wrong: none, the screen says what was compared.
- Ruling: Mandarin syllables are found from voiced stretches and pitch/energy dips in the take, merged or split to
  the expected count; when the take cannot be cut into that many syllables, the result says "not sure" rather than
  guessing — cost if wrong: some feedback withheld.
- Ruling: tone templates are the Chao letters (55, 35, 214, 51; 21 for a half 3rd tone before another syllable),
  at 2 semitones per Chao step, compared by shape (mean removed) plus height when there are two or more syllables;
  the neutral tone is never marked wrong — feedback must be kind and only as sure as the signal; the neutral tone's
  pitch depends on the tone before it — cost if wrong: a borderline tone is reported unsure.
- Ruling: the expected tones are the spoken tones after sandhi (`spokenTones`, contract tones), not the citation
  tones — the learner is asked to say it as it is spoken — cost if wrong: none (the citation tone is kept beside it).
- Ruling: #182 has no data yet, so `japanese.ts` defines `PitchAccentPattern { morae, downstep }` (downstep 0 =
  heiban, n = after mora n, the usual dictionary number) and compares the take's largest fall with it; no data source
  is wired — when #182 lands it maps its records onto this shape — cost if wrong: one adapter.
- Ruling: `Permissions-Policy` changes from `microphone=()` to `microphone=(self)` (contract 130) — without it no page
  of the app can ask for the microphone at all; still only the app's own origin, and the browser still asks the person
  — cost if wrong: one header value.
- Ruling: no route; the live try-out is a lab page (`npm run speaking-lab`, own Vite config) and the gallery shows
  `PitchLines` with synthetic data in Day and Night — a dev route would ship in the SPA and fall under every route
  rule; the lab never ships — cost if wrong: the owner runs one command to try it.
- Ruling: `lib/speaking` is a feature folder (record 0004, `FEATURE_FOLDERS`) — it holds a component
  (`PitchLines`) beside its logic — cost if wrong: a reclassification.
- Ruling: a low level or low falling syllable counts as a (half) 3rd tone wherever it stands, when the take has two or
  more syllables and a range of at least 3 semitones; a single syllable has no known height, so a flat one is heard
  as a 1st tone ("your 3rd tone stayed flat") — kind to connected speech, strict where it can be — cost if wrong: a
  final 3rd tone that does not rise again is let through.
- Ruling: the worker reports error codes (`bad_sample_rate`, `analysis_failed`), never error text — the errmsg lint
  (#168); screens show their own words — cost if wrong: none.
- Ruling: no new interface strings — nothing user-facing ships in this PR; the feedback is data (`ToneVerdict`,
  `heard`, `confidence`) that #359/#136 turn into text with their strings — cost if wrong: none.

## Tasks

1. Plan (this file).
2. Synthetic signals (`testing/synth.ts`) and the resampler, test-first.
3. YIN tracker, test-first: sines and harmonic tones at known f0, chirps, noise and silence unvoiced.
4. Voicing and contour (semitones re median, smoothing, octave repair, trim), test-first.
5. Alignment (banded DTW) and stage 1 compare, test-first: a time-stretched copy aligns, distance near 0; a
   different shape gives a larger distance.
6. Mandarin tones, test-first: synthetic syllables with the four shapes are classified; a flat 3rd tone is reported
   as "level"; segmentation by gaps; sandhi expected tones.
7. Japanese pitch accent, test-first: expected H/L per mora; downstep found where the synthetic fall is; heiban.
8. Analysis entry point and worker client (fallback without Worker), test-first.
9. Microphone capture and permission states with a test double, test-first.
10. `PitchLines.svelte` (dom test: names, reduced motion), gallery entry, lab page.
11. `Permissions-Policy` microphone=(self), contract 130 (fixture, version, CHANGELOG), Go test.
12. Docs (wiki, NEXT.md), gates.

## Local follow-up

- A real microphone on a phone and in the Android WebView (the shell needs `RECORD_AUDIO` and a WebChromeClient
  `onPermissionRequest` grant; #136/#200): record a word, check the pitch line and the tone verdicts.
- Tune the tone thresholds on real learner and native recordings (the tests use synthetic signals only).
- CPU time of the worker on a low-end Android phone with a 20 s take.

## i18n: not reviewed

No new keys.

## Execution record

- Tasks 2–9 test-first (each test file written and seen failing on the missing module, then the module); task 10's
  `PitchLines` and its dom test were written together, and the lab's dom test after the lab; task 11 changed the Go
  constant and the fixture together (the existing fixture tests then passed; not seen failing first).
- The lab driven end to end in Playwright Chromium with a fake microphone fed a synthetic WAV (four syllables, mā má
  mǎ mà): getUserMedia → MediaRecorder → decodeAudioData → the worker → "1 2 3 4, all right", analysed in 85 ms;
  with the same WAV loaded as the model clip: distance 0.08 st, coverage 98 %, sure. Not a real voice or phone.
- Screenshots: `docs/superpowers/screenshots/v0.11.0/213/PitchLines.{day,night}.png` (the gallery's PitchLines
  section, catppuccin-latte and -mocha, 390 px, scale 1). No screen exists yet (#359), so no board to match.
- Gates (2b7e91d8): Go gofmt clean, vet ok, 100 packages ok, only the known `internal/ai`
  `TestHostnameResolvingToEmbeddedFormIsRefused`; scripts 410 pass / 0 fail; api docs ok; check-sources ok; no
  conflict markers; npm ci ok; check 0 errors 0 warnings (2922 files); build ok; vitest 1036 files, 19,796 passed,
  3 skipped; e2e 266 passed, 1 skipped.
