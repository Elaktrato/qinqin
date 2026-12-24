package pack

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// File is one file of a speech pack's manifest
// (docs/contracts/speech/manifest.json): its name relative to the pack
// root ('/'-separated), its role, for a voice file (and a Piper pack's
// model) which voice it is, its exact size and its SHA-256 (64 lowercase
// hex). The installed files are
// checked against Bytes and SHA256.
type File struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Voice  string `json:"voice,omitempty"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// The roles of a speech pack's files.
const (
	RoleModel     = "model"
	RoleVoice     = "voice"
	RoleTokenizer = "tokenizer"
	RoleG2PDict   = "g2p-dict"
	RoleLicence   = "licence"
	// RoleConfig is a Piper voice's config (.onnx.json).
	RoleConfig = "config"
)

// The voices of a speech pack: one of each.
const (
	VoiceFemale = "female"
	VoiceMale   = "male"
)

// SpeechRoles is every role, in the contract's order.
var SpeechRoles = []string{RoleModel, RoleVoice, RoleTokenizer, RoleG2PDict, RoleLicence, RoleConfig}

// SpeechDictDir is the folder of a Japanese pack's dictionary files.
const SpeechDictDir = "naist-jdic"

// SpeechDictFiles are the nine naist-jdic files (jpreprocess's build) a
// Japanese speech pack carries as g2p-dict, each as naist-jdic/<file>.
var SpeechDictFiles = []string{"metadata.json", "char_def.bin", "matrix.mtx", "dict.trie", "dict.vals", "dict.valsidx", "unk.bin", "dict.wordsidx", "dict.words"}

// speechLanguages are the languages a Kokoro speech pack may serve.
var speechLanguages = []string{"ja", "zh"}

// PiperLanguages are the languages a Piper voice may serve: those with a
// Piper voice whose whole training chain is permissively licensed
// (docs/sources.md, Speech packs).
var PiperLanguages = []string{"de", "en", "es", "pt", "ru"}

// speechNameSegment is one segment of a file name: plain characters, not
// starting with a dot (so never "." or ".." and no hidden file).
var speechNameSegment = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]{0,127}$`)

// sha256Hex is a SHA-256 written as 64 lowercase hex digits.
var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// validateSpeech checks a speech pack's language and files: exactly one
// model, two voices (one female, one male), one tokenizer, the nine
// naist-jdic files as g2p-dict for ja and none for zh, any number of
// licence files; safe, distinct names, only the dictionary in a folder;
// sizes above zero and lowercase SHA-256s.
func (m Manifest) validateSpeech() error {
	if m.Format == FormatPiperONNX {
		return m.validatePiper()
	}
	if !slices.Contains(speechLanguages, m.Language) {
		return fmt.Errorf("manifest: a %s pack's language is ja or zh, not %q", TypeSpeech, m.Language)
	}
	seen := map[string]bool{}
	count := map[string]int{}
	voices := map[string]int{}
	for i, f := range m.Files {
		if err := f.validate(); err != nil {
			return fmt.Errorf("manifest: files[%d]: %w", i, err)
		}
		if seen[f.Name] {
			return fmt.Errorf("manifest: files names %q twice", f.Name)
		}
		seen[f.Name] = true
		count[f.Role]++
		if f.Role == RoleVoice {
			voices[f.Voice]++
		}
	}
	switch {
	case count[RoleModel] != 1:
		return fmt.Errorf("manifest: a %s pack has exactly one model file, not %d", TypeSpeech, count[RoleModel])
	case count[RoleConfig] > 0:
		return fmt.Errorf("manifest: config files are for %s packs only", FormatPiperONNX)
	case m.kokoroModelVoice():
		return fmt.Errorf("manifest: a %s pack's model states no voice (its voice files do)", FormatKokoroONNX)
	case count[RoleVoice] != 2:
		return fmt.Errorf("manifest: a %s pack has exactly two voice files, not %d", TypeSpeech, count[RoleVoice])
	case voices[VoiceFemale] != 1 || voices[VoiceMale] != 1:
		return fmt.Errorf("manifest: a %s pack has one female and one male voice", TypeSpeech)
	case count[RoleTokenizer] != 1:
		return fmt.Errorf("manifest: a %s pack has exactly one tokenizer file, not %d", TypeSpeech, count[RoleTokenizer])
	}
	if err := m.validateSpeechDict(count[RoleG2PDict]); err != nil {
		return err
	}
	for _, f := range m.Files {
		if f.Role != RoleG2PDict && strings.Contains(f.Name, "/") {
			return fmt.Errorf("manifest: %q: only the g2p-dict files sit in a folder (%s/)", f.Name, SpeechDictDir)
		}
	}
	return nil
}

// validatePiper checks a Piper voice: a language of PiperLanguages, one
// model that states its voice (female or male), one config, any number of
// licence files (the model card among them), nothing else, and every file
// at the pack's root.
func (m Manifest) validatePiper() error {
	if !slices.Contains(PiperLanguages, m.Language) {
		return fmt.Errorf("manifest: a %s pack's language is one of %s, not %q", FormatPiperONNX, strings.Join(PiperLanguages, ", "), m.Language)
	}
	seen := map[string]bool{}
	count := map[string]int{}
	for i, f := range m.Files {
		if err := f.validate(); err != nil {
			return fmt.Errorf("manifest: files[%d]: %w", i, err)
		}
		if seen[f.Name] {
			return fmt.Errorf("manifest: files names %q twice", f.Name)
		}
		seen[f.Name] = true
		count[f.Role]++
		if strings.Contains(f.Name, "/") {
			return fmt.Errorf("manifest: %q: a %s pack's files sit at its root", f.Name, FormatPiperONNX)
		}
		switch f.Role {
		case RoleModel, RoleConfig, RoleLicence:
		default:
			return fmt.Errorf("manifest: a %s pack has model, config and licence files, not %s", FormatPiperONNX, f.Role)
		}
	}
	model, _ := m.SpeechFile(RoleModel, "")
	switch {
	case count[RoleModel] != 1:
		return fmt.Errorf("manifest: a %s pack has exactly one model file, not %d", FormatPiperONNX, count[RoleModel])
	case count[RoleConfig] != 1:
		return fmt.Errorf("manifest: a %s pack has exactly one config file, not %d", FormatPiperONNX, count[RoleConfig])
	case model.Voice == "":
		return fmt.Errorf("manifest: a %s pack's model states its voice, female or male", FormatPiperONNX)
	}
	return nil
}

// kokoroModelVoice reports whether a Kokoro pack's model states a voice.
func (m Manifest) kokoroModelVoice() bool {
	f, ok := m.SpeechFile(RoleModel, "")
	return ok && f.Voice != ""
}

// PiperVoice is the voice a Piper pack speaks ("" for any other pack).
func (m Manifest) PiperVoice() string {
	if m.Format != FormatPiperONNX {
		return ""
	}
	f, _ := m.SpeechFile(RoleModel, "")
	return f.Voice
}

// validateSpeechDict checks the g2p-dict files: none for zh; for ja exactly
// the nine naist-jdic files, each once.
func (m Manifest) validateSpeechDict(n int) error {
	if m.Language != "ja" {
		if n > 0 {
			return fmt.Errorf("manifest: g2p-dict files are for ja speech packs only, not %s", m.Language)
		}
		return nil
	}
	for _, f := range m.Files {
		if f.Role != RoleG2PDict {
			continue
		}
		dir, file, ok := strings.Cut(f.Name, "/")
		if !ok || dir != SpeechDictDir || !slices.Contains(SpeechDictFiles, file) {
			return fmt.Errorf("manifest: the g2p-dict file %q is not %s/<one of %s>", f.Name, SpeechDictDir, strings.Join(SpeechDictFiles, ", "))
		}
	}
	if n != len(SpeechDictFiles) {
		// The names are distinct and each is one of the nine, so n is how many
		// of them the pack has.
		return fmt.Errorf("manifest: a ja %s pack has exactly the %d %s files as g2p-dict, not %d", TypeSpeech, len(SpeechDictFiles), SpeechDictDir, n)
	}
	return nil
}

// validate checks one file on its own: a known role, voice only on a voice
// file (then female or male) or a model (then female, male or none: a Piper
// model states it, a Kokoro model does not, validateSpeech), a safe name, a
// size and a hash.
func (f File) validate() error {
	if !slices.Contains(SpeechRoles, f.Role) {
		return fmt.Errorf("role %q is not one of %s", f.Role, strings.Join(SpeechRoles, ", "))
	}
	if f.Role == RoleVoice && f.Voice != VoiceFemale && f.Voice != VoiceMale {
		return fmt.Errorf("the voice file %q states voice female or male, not %q", f.Name, f.Voice)
	}
	if f.Role == RoleModel && f.Voice != "" && f.Voice != VoiceFemale && f.Voice != VoiceMale {
		return fmt.Errorf("the model %q states voice female or male, not %q", f.Name, f.Voice)
	}
	if f.Role != RoleVoice && f.Role != RoleModel && f.Voice != "" {
		return fmt.Errorf("%q: only a voice file or a model states voice", f.Name)
	}
	if err := checkSpeechName(f.Name); err != nil {
		return err
	}
	if f.Bytes <= 0 {
		return fmt.Errorf("%q: bytes must be above 0", f.Name)
	}
	if !sha256Hex.MatchString(f.SHA256) {
		return fmt.Errorf("%q: sha256 must be 64 lowercase hex digits", f.Name)
	}
	return nil
}

// checkSpeechName accepts a relative, '/'-separated name of plain segments.
func checkSpeechName(name string) error {
	if name == manifestFile {
		return errors.New("the pack's own manifest.json is not one of its files")
	}
	if len(name) > 255 {
		return fmt.Errorf("the file name %.40q... is longer than 255 bytes", name)
	}
	for _, seg := range strings.Split(name, "/") {
		if !speechNameSegment.MatchString(seg) {
			return fmt.Errorf("the file name %q is not a safe relative name (letters, digits, '.', '_' and '-' in '/'-separated parts, none empty or starting with '.')", name)
		}
	}
	return nil
}

// SpeechFile returns the first file of role (and, for a voice, of voice; ""
// matches any).
func (m Manifest) SpeechFile(role, voice string) (File, bool) {
	for _, f := range m.Files {
		if f.Role == role && (voice == "" || f.Voice == voice) {
			return f, true
		}
	}
	return File{}, false
}

// LicenceFiles returns the names of the licence files, in manifest order.
func (m Manifest) LicenceFiles() []string {
	out := []string{}
	for _, f := range m.Files {
		if f.Role == RoleLicence {
			out = append(out, f.Name)
		}
	}
	return out
}
