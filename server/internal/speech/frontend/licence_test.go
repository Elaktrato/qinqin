package frontend

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"qinqin/internal/speech/kokoro"
)

// LICENSE-misaki is the Apache-2.0 text, byte for byte the copy the speech
// packs ship (fetchpack/licences/APACHE-2.0.txt), and NOTICE names misaki
// at the ported commit and PaddleSpeech; LICENSING.md lists the folder as
// an Apache-2.0 exception.
func TestLicenceFiles(t *testing.T) {
	ours, err := os.ReadFile("LICENSE-misaki")
	if err != nil {
		t.Fatal(err)
	}
	pack, err := os.ReadFile("../../fetchpack/licences/APACHE-2.0.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ours, pack) || !bytes.Contains(ours, []byte("Apache License\n                           Version 2.0, January 2004")) {
		t.Error("LICENSE-misaki is not the Apache-2.0 text of fetchpack/licences/APACHE-2.0.txt")
	}
	notice, err := os.ReadFile("NOTICE")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"https://github.com/hexgrad/misaki", MisakiCommit, "PaddleSpeech", "cutlet", "Apache License, Version 2.0"} {
		if !bytes.Contains(notice, []byte(want)) {
			t.Errorf("NOTICE does not name %q", want)
		}
	}
	licensing, err := os.ReadFile("../../../../LICENSING.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(licensing), "`server/internal/speech/frontend/`") {
		t.Error("LICENSING.md does not list server/internal/speech/frontend/ as an exception")
	}
	for _, name := range []string{"ja.go", "zh.go", "zhmap.go"} {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(src, []byte("misaki")) || !bytes.Contains(src, []byte("Apache")) {
			t.Errorf("%s: the header does not credit misaki (Apache-2.0)", name)
		}
	}
}

// LICENSE-cutlet is cutlet's MIT licence, verbatim, from
// https://raw.githubusercontent.com/polm/cutlet/8503424854f02214b3a2f5a6ed50461561314907/LICENSE
// ("Copyright (c) 2020 Paul O'Leary McCann"), and NOTICE points to it.
func TestCutletLicenceIsVerbatim(t *testing.T) {
	raw, err := os.ReadFile("LICENSE-cutlet")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	if got, want := hex.EncodeToString(sum[:]), "8736ad0d4636cb6dabae3e97e99c08f5c0c08b8c451f1d489b29a0d63bebf074"; got != want {
		t.Errorf("LICENSE-cutlet sha256 = %s, want %s", got, want)
	}
	notice, err := os.ReadFile("NOTICE")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(notice, []byte("LICENSE-cutlet")) {
		t.Error("NOTICE does not point to LICENSE-cutlet")
	}
}

// Maintainer-only: QQ_KOKORO_JA_TOKENIZER and QQ_KOKORO_ZH_TOKENIZER name
// local copies of the packs' tokenizer.json (pinned in fetchpack's recipes).
// Every character the front ends write is in the real vocab: jaSymbols and
// the ja fixture phonemes (except « and », which the contract drops), and
// ZH_MAP, R, the tone digits and the punctuation for zh.
func TestFrontEndsMatchTheRealVocab(t *testing.T) {
	jaPath, zhPath := os.Getenv("QQ_KOKORO_JA_TOKENIZER"), os.Getenv("QQ_KOKORO_ZH_TOKENIZER")
	if jaPath == "" || zhPath == "" {
		t.Skip("QQ_KOKORO_JA_TOKENIZER and QQ_KOKORO_ZH_TOKENIZER not set")
	}
	vocab := func(p string) kokoro.Vocab {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		v, err := kokoro.ParseVocab(raw)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	ja, zh := vocab(jaPath), vocab(zhPath)
	if len(ja) != len([]rune(jaSymbols)) {
		t.Errorf("ja vocab has %d entries, jaSymbols %d", len(ja), len([]rune(jaSymbols)))
	}
	for _, r := range jaSymbols {
		if _, ok := ja[r]; !ok {
			t.Errorf("jaSymbols: %q is not in the ja vocab", r)
		}
	}
	var fx jaFixture
	readJSON(t, "speech/ja-g2p.json", &fx)
	for _, c := range fx.Cases {
		for _, r := range c.Phonemes {
			if _, ok := ja[r]; !ok && r != '«' && r != '»' {
				t.Errorf("%s: %q is not in the ja vocab", c.Name, r)
			}
		}
	}
	var zhChars []string
	for _, v := range zhMap {
		zhChars = append(zhChars, v)
	}
	for _, v := range zhPunctuation {
		zhChars = append(zhChars, v)
	}
	zhChars = append(zhChars, "R12345")
	for _, s := range zhChars {
		for _, r := range s {
			if _, ok := zh[r]; !ok {
				t.Errorf("%q is not in the zh vocab", r)
			}
		}
	}
}
