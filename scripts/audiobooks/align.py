#!/usr/bin/env python3
"""Times every word of a LibriVox section's text on its recording (docs/contracts/audiobooks/README.md).

Usage: align.py --lang de --audio section.mp3 --text section.txt --out section.timing.json

The text is the section's paragraphs, one per block (blocks are split by a blank line). A speech model with a CTC
head (MODELS, Apache-2.0 wav2vec2 models fine-tuned per language) hears the recording in 30-second windows; its
best guess is a string of letters, each with the 20 ms frame it was heard in. That string is matched to the text's
letters with edlib (an edit-distance alignment that leaves the recording's extra speech free at both ends: the
LibriVox announcement before the text and the closing words after it), and every word of the text takes the frames
of its matched letters. A word with no matched letter takes the time between its neighbours.

Chinese and Japanese have no spaces and the models write characters, which a reader may voice in more than one way.
Both sides are matched as romanised sound instead: Chinese as toneless pinyin (pypinyin, with phrase context), each
Han character a word; Japanese as Hepburn romaji (pykakasi), each of its segments a word, a heard segment's letters
spread over the frames of its characters.

The output is {durationMs, matched, words: [[paragraph, start, end, startMs, endMs], ...]} with the word's place as
code-point offsets in its paragraph (the Reader's offsets) and `matched` the share of the text's letters the model
heard as written. Nothing here is used at run time: the timings are committed with the text.

Needs ffmpeg, torch, transformers, numpy and edlib, and pypinyin or pykakasi for Chinese and Japanese
(scripts/audiobooks/requirements.txt).
"""

import argparse
import json
import re
import subprocess
import sys
import unicodedata

import edlib
import numpy as np
import torch
from transformers import Wav2Vec2ForCTC, Wav2Vec2Processor

MODELS = {
    "de": "jonatasgrosman/wav2vec2-large-xlsr-53-german",
    "en": "jonatasgrosman/wav2vec2-large-xlsr-53-english",
    "es": "jonatasgrosman/wav2vec2-large-xlsr-53-spanish",
    "fr": "jonatasgrosman/wav2vec2-large-xlsr-53-french",
    "it": "jonatasgrosman/wav2vec2-large-xlsr-53-italian",
    "ja": "jonatasgrosman/wav2vec2-large-xlsr-53-japanese",
    "pt": "jonatasgrosman/wav2vec2-large-xlsr-53-portuguese",
    "ru": "jonatasgrosman/wav2vec2-large-xlsr-53-russian",
    "zh": "jonatasgrosman/wav2vec2-large-xlsr-53-chinese-zh-cn",
}
# The models' revisions, so a rebuild hears with the same weights.
REVISIONS = {
    "de": "4b8a02957378d0f2da2ef74091156b032c485a89",
    "en": "569a6236e92bd5f7652a0420bfe9bb94c5664080",
    "es": "96d7e9b4e4a78af515a3c6d3cee7c0826045d276",
    "fr": "7c79e105a6525d38e1e69f640b974b4a679723cc",
    "it": "dab04a3e00d8326052f3fb22a6ff276b822f6131",
    "ja": "cf031e020336460d15a417eba710bbc5bb43be9a",
    "pt": "634ac655299bcdc46c83bc01da9bab52d2987e4f",
    "ru": "2329100508896c6d9b157019803ab5601e6f3406",
    "zh": "99ccb2737be22b8bb50dcfcc39ad4d567fb90cfd",
}
# Languages matched as romanised sound (see the module's comment).
SOUNDED = ("ja", "zh")
LATIN = set("abcdefghijklmnopqrstuvwxyz")
HAN = re.compile(r"[\u3400-\u4dbf\u4e00-\u9fff\uf900-\ufaff]+")

RATE = 16000
FRAME_MS = 20
WINDOW_S = 30
CONTEXT_S = 2


def load_audio(path):
    """The recording as 16 kHz mono float32 samples (ffmpeg decodes it)."""
    raw = subprocess.run(
        ["ffmpeg", "-nostdin", "-v", "error", "-i", path, "-ac", "1", "-ar", str(RATE), "-f", "f32le", "-"],
        check=True,
        capture_output=True,
    ).stdout
    return np.frombuffer(raw, dtype=np.float32)


def emissions(model, processor, audio):
    """Log-probabilities per 20 ms frame, heard in windows with context on both sides that is then dropped."""
    win = WINDOW_S * RATE
    ctx = CONTEXT_S * RATE
    frames = []
    for start in range(0, len(audio), win):
        lo = max(0, start - ctx)
        hi = min(len(audio), start + win + ctx)
        piece = audio[lo:hi]
        inputs = processor(piece, sampling_rate=RATE, return_tensors="pt")
        with torch.inference_mode():
            logits = model(inputs.input_values).logits[0]
        lp = torch.log_softmax(logits, dim=-1).numpy()
        per = len(piece) / max(1, lp.shape[0])
        first = int(round((start - lo) / per))
        last = int(round((min(start + win, len(audio)) - lo) / per))
        frames.append(lp[first:last])
    return np.concatenate(frames) if frames else np.zeros((0, 1), dtype=np.float32)


def fold(ch, alphabet):
    """A letter as the model writes it: lower case, a mark dropped where the model has no such letter; '' if none."""
    c = ch.lower()
    if c == "ß":
        return "ss" if "ß" not in alphabet else c
    if c in ("œ", "æ"):
        pair = "oe" if c == "œ" else "ae"
        return c if c in alphabet else pair
    if c in alphabet:
        return c
    base = "".join(x for x in unicodedata.normalize("NFD", c) if not unicodedata.combining(x))
    return base if base and all(x in alphabet for x in base) else ""


def letters_of(paragraphs, alphabet):
    """The text's letters as the model would write them, words split by one space, and each letter's word."""
    out = []
    owner = []
    words = []  # (paragraph, start, end)
    for p, text in enumerate(paragraphs):
        i = 0
        n = len(text)
        while i < n:
            if not (text[i].isalpha() or text[i].isdigit()):
                i += 1
                continue
            j = i
            while j < n and (text[j].isalpha() or text[j].isdigit() or (text[j] in "'’-" and j + 1 < n and text[j + 1].isalpha())):
                j += 1
            folded = "".join(fold(c, alphabet) for c in text[i:j] if c.isalpha())
            if folded:
                if out:
                    out.append(" ")
                    owner.append(-1)
                w = len(words)
                for c in folded:
                    out.append(c)
                    owner.append(w)
                words.append((p, i, j))
            i = j
    return "".join(out), owner, words


def pinyin_of(run):
    """Toneless pinyin of a run of Han characters, one syllable per character, read with the run's context."""
    from pypinyin import lazy_pinyin

    out = lazy_pinyin(run, v_to_u=False)
    if len(out) != len(run):
        out = [lazy_pinyin(c, v_to_u=False)[0] for c in run]
    return ["".join(c for c in x.lower() if c in LATIN) for x in out]


_kakasi = None


def romaji_of(text):
    """Japanese text as segments: (start, end, letters), the offsets in text and the segment's Hepburn letters."""
    global _kakasi
    if _kakasi is None:
        import pykakasi

        _kakasi = pykakasi.kakasi()
    out = []
    at = 0
    for seg in _kakasi.convert(text):
        orig = seg["orig"]
        k = text.find(orig, at) if orig else -1
        if k < 0:
            continue
        letters = "".join(c for c in seg["hepburn"].lower() if c in LATIN)
        out.append((k, k + len(orig), letters))
        at = k + len(orig)
    return out


def sounded_letters(paragraphs, lang):
    """letters_of for Chinese and Japanese: the text as romanised sound, words split by one space."""
    out = []
    owner = []
    words = []
    for p, text in enumerate(paragraphs):
        if lang == "zh":
            units = []
            for m in HAN.finditer(text):
                for i, py in enumerate(pinyin_of(m.group(0))):
                    units.append((m.start() + i, m.start() + i + 1, py))
        else:
            units = romaji_of(text)
        for s, e, letters in units:
            if not letters:
                continue
            if out:
                out.append(" ")
                owner.append(-1)
            w = len(words)
            for c in letters:
                out.append(c)
                owner.append(w)
            words.append((p, s, e))
    return "".join(out), owner, words


def sounded_heard(chars, frames, lang):
    """The model's characters as romanised sound, each letter with a frame of the character it came from."""
    text = "".join(chars)
    out = []
    at = []
    if lang == "zh":
        units = []
        for m in HAN.finditer(text):
            for i, py in enumerate(pinyin_of(m.group(0))):
                units.append((m.start() + i, m.start() + i + 1, py))
    else:
        units = romaji_of(text)
    for s, e, letters in units:
        if not letters:
            continue
        if out:
            out.append(" ")
            at.append(frames[s])
        for i, c in enumerate(letters):
            out.append(c)
            at.append(frames[s + (i * (e - s)) // len(letters)])
    return "".join(out), at


def heard(lp, vocab, lang=None):
    """The model's best guess: letters (words split by one space) and the frame each letter was heard in."""
    best = lp.argmax(axis=-1)
    blank = vocab.get("<pad>", 0)
    space = vocab.get("|")
    inv = {v: k for k, v in vocab.items()}
    chars = []
    at = []
    prev = -1
    for f, tok in enumerate(best):
        tok = int(tok)
        if tok == prev:
            continue
        prev = tok
        if tok == blank:
            continue
        if tok == space:
            if chars and chars[-1] != " ":
                chars.append(" ")
                at.append(f)
            continue
        c = inv.get(tok, "")
        if len(c) != 1 or not c.isalpha():
            continue
        chars.append(c)
        at.append(f)
    if lang in SOUNDED:
        kept = [(c, f) for c, f in zip(chars, at) if c != " "]
        return sounded_heard([c for c, _ in kept], [f for _, f in kept], lang)
    return "".join(chars), at


def align(paragraphs, lp, vocab, lang=None):
    if lang in SOUNDED:
        text, owner, words = sounded_letters(paragraphs, lang)
    else:
        alphabet = {k for k in vocab if len(k) == 1 and k.isalpha()}
        text, owner, words = letters_of(paragraphs, alphabet)
    hyp, at = heard(lp, vocab, lang)
    if not text or not hyp:
        return [], 0.0
    res = edlib.align(text, hyp, mode="HW", task="path")
    cigar = res["cigar"]
    t = 0
    h = res["locations"][0][0]
    first = [None] * len(words)
    last = [None] * len(words)
    matched = 0
    letters = sum(1 for c in text if c != " ")
    num = ""
    for ch in cigar:
        if ch.isdigit():
            num += ch
            continue
        n = int(num)
        num = ""
        for _ in range(n):
            if ch in "=X":
                w = owner[t]
                if w >= 0:
                    if ch == "=":
                        matched += 1
                    f = at[h]
                    if first[w] is None:
                        first[w] = f
                    last[w] = f
                t += 1
                h += 1
            elif ch == "I":
                t += 1
            else:
                h += 1
    total = lp.shape[0]
    out = []
    starts = [None if f is None else f * FRAME_MS for f in first]
    ends = [None if f is None else (f + 1) * FRAME_MS for f in last]
    # A word the model missed takes the gap between its timed neighbours, shared evenly by the missed run.
    k = 0
    while k < len(words):
        if starts[k] is not None:
            k += 1
            continue
        j = k
        while j < len(words) and starts[j] is None:
            j += 1
        lo = ends[k - 1] if k > 0 else 0
        hi = starts[j] if j < len(words) else total * FRAME_MS
        step = max(0, hi - lo) / (j - k)
        for m in range(k, j):
            starts[m] = int(lo + step * (m - k))
            ends[m] = int(lo + step * (m - k + 1))
        k = j
    for (p, s, e), a, b in zip(words, starts, ends):
        out.append([p, s, e, int(a), int(max(a, b))])
    return out, matched / letters


def paragraphs_of(path):
    with open(path, encoding="utf-8") as f:
        blocks = f.read().replace("\r\n", "\n").split("\n\n")
    return [" ".join(b.split()) for b in blocks if b.strip()]


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--lang", required=True, choices=sorted(MODELS))
    ap.add_argument("--audio", required=True)
    ap.add_argument("--text", required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()
    torch.set_num_threads(max(1, torch.get_num_threads()))
    processor = Wav2Vec2Processor.from_pretrained(MODELS[args.lang], revision=REVISIONS[args.lang])
    model = Wav2Vec2ForCTC.from_pretrained(MODELS[args.lang], revision=REVISIONS[args.lang]).eval()
    audio = load_audio(args.audio)
    lp = emissions(model, processor, audio)
    paragraphs = paragraphs_of(args.text)
    words, matched = align(paragraphs, lp, processor.tokenizer.get_vocab(), args.lang)
    result = {"durationMs": int(len(audio) * 1000 / RATE), "matched": round(matched, 4), "words": words}
    with open(args.out, "w", encoding="utf-8") as f:
        json.dump(result, f, ensure_ascii=False, separators=(",", ":"))
    print(f"{args.text}: {len(words)} words, matched {matched:.1%}", file=sys.stderr)


if __name__ == "__main__":
    main()
