// Copied from misaki (https://github.com/hexgrad/misaki), misaki/zh_frontend.py
// at commit d67010ea49951087bd93e86a24f48f877edb2425 (2025-03-18):
// Copyright hexgrad, Apache-2.0. zh_frontend.py is adapted from PaddleSpeech
// (https://github.com/PaddlePaddle/PaddleSpeech, paddlespeech/t2s/frontend/zh_frontend.py),
// Copyright (c) 2021 PaddlePaddle Authors, Apache-2.0. See LICENSE-misaki and
// NOTICE. Changed: written as Go maps; the punctuation is the subset of
// docs/contracts/speech/zh-g2p.json (full-width marks folded to misaki's ASCII
// ones).

package frontend

// MisakiCommit is the misaki commit ZH_MAP and the initial/final rules are
// ported from (zh-g2p.json source.commit).
const MisakiCommit = "d67010ea49951087bd93e86a24f48f877edb2425"

// zhMap is misaki's ZH_MAP: pinyin initials and finals (paddlespeech's
// spelling: v for ü, ii and iii the apical finals) to Kokoro v1.1-zh tokens.
var zhMap = map[string]string{
	"b": "ㄅ", "p": "ㄆ", "m": "ㄇ", "f": "ㄈ", "d": "ㄉ", "t": "ㄊ", "n": "ㄋ", "l": "ㄌ", "g": "ㄍ", "k": "ㄎ",
	"h": "ㄏ", "j": "ㄐ", "q": "ㄑ", "x": "ㄒ", "zh": "ㄓ", "ch": "ㄔ", "sh": "ㄕ", "r": "ㄖ", "z": "ㄗ", "c": "ㄘ",
	"s": "ㄙ", "a": "ㄚ", "o": "ㄛ", "e": "ㄜ", "ie": "ㄝ", "ai": "ㄞ", "ei": "ㄟ", "ao": "ㄠ", "ou": "ㄡ", "an": "ㄢ",
	"en": "ㄣ", "ang": "ㄤ", "eng": "ㄥ", "er": "ㄦ", "i": "ㄧ", "u": "ㄨ", "v": "ㄩ", "ii": "ㄭ", "iii": "十",
	"ve": "月", "ia": "压", "ian": "言", "iang": "阳", "iao": "要", "in": "阴", "ing": "应", "iong": "用", "iou": "又",
	"ong": "中", "ua": "穵", "uai": "外", "uan": "万", "uang": "王", "uei": "为", "uen": "文", "ueng": "瓮", "uo": "我",
	"van": "元", "vn": "云",
}

// zhPunctuation maps the punctuation the front end reads (zh-g2p.json
// punctuation); any other symbol is ErrNoReading.
var zhPunctuation = map[rune]string{
	'。': ".", '，': ",", '、': ",", '？': "?", '！': "!",
	'.': ".", ',': ",", '?': "?", '!': "!",
}
