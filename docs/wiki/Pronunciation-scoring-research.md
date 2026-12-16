# Pronunciation scoring research

Stage 4 of the pronunciation feedback (#430): scoring single sounds (zh against z, ü, -n against -ng, Japanese long
vowels and っ, Korean tense consonants, Russian ы). This page is the research spike the issue asks for. It records
what qinqin does today, what a real sound-level scorer would take, and what must be measured before one ships.

## What qinqin does today

The check **Was it understood?** ([Flashcards and study sessions](Flashcards-study-sessions)) sends a take to a
speech recogniser and compares what it wrote with the word (`docs/contracts/hearing/`). Where both sides have
readings, the differences are named per sound: the pinyin initial, final and tone of a Chinese syllable; a missed or
extra っ, ん or long vowel and a voicing slip in Japanese. That is sound-level feedback **derived from words**: the
recogniser chooses the most likely word, so a learner's half-right sh is written as 是 or as 四, never as "sh at 60
per cent". It catches clear substitutions and says nothing about sounds the recogniser forgave. It is cheap (one
transcription), works with any provider that transcribes speech, and the page says it can be wrong.

## What a sound-level scorer would take

The usual way is a **phoneme recogniser** (a wav2vec2 or XLS-R model fine-tuned with CTC to output phones instead of
words) or **forced alignment** of the expected phones followed by a goodness-of-pronunciation score per phone:

- **A multilingual phoneme model** (wav2vec2 XLSR-53 fine-tuned on Common Voice with eSpeak phones) outputs IPA for
  any language. It needs no word-level language model, so it does not "correct" the learner, which is what stage 4
  wants. It needs about 1.2 GB of weights and is slow on a CPU without batching; it would run as a sidecar like the
  natural voice's engine (`server/internal/speech/engine`), loaded on demand and unloaded when idle.
- **Phonological attributes for Mandarin.** Recent work predicts phonological attributes (place, manner,
  aspiration, tone) instead of whole phonemes, which maps directly onto qinqin's tips (retroflex, aspiration,
  nasal, tone). On the LATIC learner corpus (4 speakers, 4 hours) the best system still had a diagnostic error rate
  of about 26 per cent ([arXiv 2606.22022](https://arxiv.org/abs/2606.22022)): one hint in four would be wrong.
- **Goodness of pronunciation from the logits** of such a model is the simplest score per phone, and its reliability
  depends on the model and the language ([arXiv 2506.12067](https://arxiv.org/abs/2506.12067)).

## The open question: accuracy on learner speech

Published numbers come from small learner corpora, mostly English (L2-ARCTIC, speechocean762) and a few hours of
Mandarin. None measures Japanese mora timing, and none measures the voices qinqin's learners have. Before a
phoneme model ships, the spike needs a measurement:

1. Collect 200 takes per language from volunteers, each labelled by a teacher per sound (right, wrong, which sound
   it was instead), with consent and outside the repository (recordings are personal data).
2. Run the candidate model and the current recogniser-derived hints over them; count, per hint kind, how often a
   hint is right (precision) and how many teacher-marked errors get one (recall).
3. Ship a hint kind only where its precision is at least 80 per cent: a wrong hint teaches the wrong thing, a
   missing one only teaches nothing. Kinds below that stay unshown.

## Constraints that do not change

- **On the learner's own server or device.** The model runs in qinqin's server (a sidecar) or in the browser
  (WebAssembly); a take never goes to a third party for scoring unless the learner chose their own AI provider.
- **Licences.** Weights and training data need a clear licence ([Data and licences](Data-and-licences)); model
  weights are a remote pack, never a git file.
- **The UX rules of #213.** Specific and kind feedback, never a bare score; show what was compared and how sure the
  system is; say that the result can be wrong.

## Not done yet

- **Whisper in the browser** (transformers.js or whisper.cpp in WebAssembly, the issue's second stage 3 option) is
  not built: it needs a model download of 75 MB or more per learner and a way to ship the weights as a remote pack.
  A self-hosted Whisper server registered as a custom endpoint with a transcription model ([AI and
  OCR](Admin-AI-and-OCR#custom-endpoints-server-admin--ai)) covers "Whisper on the learner's own server" today.
- **The measurement above** has not been run: it needs labelled learner recordings, which this repository does not
  hold.
