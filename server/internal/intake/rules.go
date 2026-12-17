package intake

import (
	"net/http"
	"time"
)

// The deadlines of an upload (docs/contracts/uploads/intake.json).
const (
	// IdleWindow is the longest pause without a byte before an upload is cut.
	IdleWindow = 60 * time.Second
	// The whole upload's deadline by size class.
	TotalSmall = 2 * time.Minute  // pictures
	TotalText  = 5 * time.Minute  // texts and books
	TotalLarge = 30 * time.Minute // packs, dictionaries, backups
)

// The rules of every upload route. A route copies its rule and may lower
// MaxBytes (tests do); nothing raises it.
var (
	// Pack is POST /api/admin/packs: a data pack or a plain Yomitan zip.
	Pack = Rule{
		Name: "pack", Field: "pack", MaxBytes: 128 << 20, Types: []Type{TypeZip}, Fields: []string{"language"},
		Total: TotalLarge, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "too_large", "The pack zip is larger than 128 MiB — use qinqin seed for larger packs."},
		BadType:  Refusal{http.StatusBadRequest, "pack_invalid", "invalid pack: the upload is not a zip file"},
	}
	// Dictionary is POST /api/admin/dictionaries: a dictionary pack zip.
	Dictionary = Rule{
		Name: "dictionary", Field: "pack", MaxBytes: 128 << 20, Types: []Type{TypeZip},
		Total: TotalLarge, Idle: IdleWindow,
		TooLarge: Pack.TooLarge,
		BadType:  Pack.BadType,
	}
	// Epub is POST /api/library/upload.
	Epub = Rule{
		Name: "epub", Field: "file", MaxBytes: 20 << 20, Types: []Type{TypeZip}, Fields: []string{"workspace", "language"},
		Memory: true, Total: TotalText, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "too_large", "Epub too large."},
		BadType:  Refusal{http.StatusUnprocessableEntity, "epub_unreadable", "Not a readable epub."},
		Quota:    "books",
	}
	// TextImport is POST /api/library/import (#69): a paste or a text,
	// subtitle or epub file; the URL kind sends no file.
	TextImport = Rule{
		Name: "text", Field: "file", Optional: true, MaxBytes: 20 << 20, Types: []Type{TypeText, TypeZip},
		Fields: []string{"workspace", "kind", "url", "title", "preview", "videoName", "videoMs", "lines"},
		Memory: true, Total: TotalText, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "too_large", "Text too large."},
		BadType:  Refusal{http.StatusUnsupportedMediaType, "import_unsupported", "Not a text, epub, subtitle file or web page this import reads."},
		Quota:    "books",
	}
	// Avatar is POST /api/account/avatar.
	Avatar = Rule{
		Name: "avatar", Field: "file", MaxBytes: 5 << 20, Types: []Type{TypeJPEG, TypePNG, TypeWebP},
		Memory: true, Total: TotalSmall, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "photo_too_large", "That picture is larger than 5 MB."},
		BadType:  Refusal{http.StatusUnsupportedMediaType, "unsupported_image", "Choose a JPEG, PNG or WebP picture."},
		Quota:    "avatars",
	}
	// Logo is POST /api/admin/branding/logo (#339): the server's logo,
	// drawn again as a PNG (internal/branding). Server data: no quota.
	Logo = Rule{
		Name: "logo", Field: "file", MaxBytes: 5 << 20, Types: []Type{TypeJPEG, TypePNG, TypeWebP},
		Memory: true, Total: TotalSmall, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "photo_too_large", "That picture is larger than 5 MB."},
		BadType:  Refusal{http.StatusUnsupportedMediaType, "unsupported_image", "Choose a JPEG, PNG or WebP picture."},
	}
	// Photo is POST /api/journal/photos.
	Photo = Rule{
		Name: "photo", Field: "file", MaxBytes: 10 << 20, Types: []Type{TypeJPEG, TypePNG, TypeWebP}, Fields: []string{"workspace"},
		Memory: true, Total: TotalSmall, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "photo_too_large", "That photo is larger than 10 MB."},
		BadType:  Refusal{http.StatusUnsupportedMediaType, "unsupported_image", "Choose a JPEG, PNG or WebP photo."},
		Quota:    "journalPhotos",
	}
	// Theme is POST /api/themes/own/import (#311): a theme file
	// (themes.json) read as drafts of your own themes; JSON text only.
	Theme = Rule{
		Name: "theme", Field: "file", MaxBytes: 256 << 10, Types: []Type{TypeText},
		Memory: true, Total: TotalSmall, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "too_large", "The theme file is larger than 256 KiB."},
		BadType:  Refusal{http.StatusBadRequest, "theme_invalid", "Not a theme file: choose a themes.json."},
	}
	// Anki is POST /api/import/anki/preview and POST /api/import/anki (#60):
	// an Anki package (a zip) or a CSV or text export. Nothing of it is kept:
	// it is read and removed, so no quota counts it.
	Anki = Rule{
		Name: "anki", Field: "file", MaxBytes: 128 << 20, Types: []Type{TypeZip, TypeText},
		Fields: []string{"workspace", "mapping", "deck"},
		Total:  TotalLarge, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "too_large", "The file is larger than 128 MiB. In Anki, export it without media, or a deck at a time."},
		BadType:  Refusal{http.StatusUnsupportedMediaType, "anki_import_unsupported", "Choose an Anki package (.apkg, .colpkg) or a CSV or text export."},
	}
	// Recognize is POST /api/recognize (#467): a photo read for a lookup in
	// memory and dropped with the request; nothing is stored, so no quota
	// counts it.
	Recognize = Rule{
		Name: "recognize", Field: "file", MaxBytes: 10 << 20, Types: []Type{TypeJPEG, TypePNG, TypeWebP}, Fields: []string{"workspace", "engine", "layout"},
		Memory: true, Total: TotalSmall, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "photo_too_large", "That photo is larger than 10 MB."},
		BadType:  Refusal{http.StatusUnsupportedMediaType, "unsupported_image", "Choose a JPEG, PNG or WebP photo."},
	}
	// Hearing is POST /api/hearing (#430): a recording of the learner,
	// transcribed in memory and dropped with the request; nothing is
	// stored, so no quota counts it. The WAV's format and length are
	// hearing.CheckWAV's (16 kHz mono 16-bit PCM, at most 15 s).
	Hearing = Rule{
		Name: "hearing", Field: "file", MaxBytes: 481024, Types: []Type{TypeWAV}, Fields: []string{"workspace", "text", "reading"},
		Memory: true, Total: TotalSmall, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "recording_too_long", "That recording is longer than 15 seconds."},
		BadType:  Refusal{http.StatusUnsupportedMediaType, "unsupported_audio", "Send the recording as a 16 kHz mono WAV."},
	}
	// SubtitlePiece is POST /api/hearing/subtitles: a piece of an audio or
	// video file on the learner's device, cut at a pause by the web app
	// for its automatic subtitles, transcribed in memory like Hearing and
	// dropped with the request; hearing.CheckPieceWAV's WAV, at most 30 s.
	// The texts' five minutes, so a weak phone link still gets it through.
	SubtitlePiece = Rule{
		Name: "subtitlePiece", Field: "file", MaxBytes: 961024, Types: []Type{TypeWAV}, Fields: []string{"workspace"},
		Memory: true, Total: TotalText, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "recording_too_long", "That piece is longer than 30 seconds."},
		BadType:  Refusal{http.StatusUnsupportedMediaType, "unsupported_audio", "Send the piece as a 16 kHz mono WAV."},
	}
	// Transcribe is POST /api/hearing/transcribe: a reply spoken in a
	// conversation with the AI partner, transcribed in memory like Hearing
	// and dropped with the request; hearing.CheckSpokenWAV's WAV, at most
	// 60 s. Up to 1.9 MB: the texts' five minutes, so a weak phone link
	// still gets a minute's take through.
	Transcribe = Rule{
		Name: "transcribe", Field: "file", MaxBytes: 1921024, Types: []Type{TypeWAV}, Fields: []string{"workspace"},
		Memory: true, Total: TotalText, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "recording_too_long", "That recording is longer than 60 seconds."},
		BadType:  Refusal{http.StatusUnsupportedMediaType, "unsupported_audio", "Send the recording as a 16 kHz mono WAV."},
	}
	// Backup is POST /api/account/restore: the body is the zip.
	Backup = Rule{
		Name: "backup", MaxBytes: 128 << 20, Types: []Type{TypeZip},
		Total: TotalLarge, Idle: IdleWindow,
		TooLarge: Refusal{http.StatusRequestEntityTooLarge, "backup_too_large", "This file is larger than 128 MiB, the most a backup upload may be."},
		BadType:  Refusal{http.StatusUnprocessableEntity, "backup_invalid", "This is not a readable zip archive."},
	}
)

// Rules lists every upload rule, in the contract's order.
func Rules() []Rule {
	return []Rule{Pack, Dictionary, Epub, TextImport, Avatar, Logo, Photo, Backup, Theme, Anki, Recognize, Hearing, Transcribe, SubtitlePiece}
}

// The archive limits by kind (docs/contracts/uploads/intake.json
// "archives"). Each reader may hold its own lower caps on top.
var (
	PackZip    = ZipLimits{MaxEntries: 2000, MaxEntry: 512 << 20, MaxTotal: 512 << 20, MaxRatio: 200}
	YomitanZip = ZipLimits{MaxEntries: 50_000, MaxEntry: 256 << 20, MaxTotal: 2 << 30, MaxRatio: 200}
	EpubZip    = ZipLimits{MaxEntries: 2000, MaxEntry: 50 << 20, MaxTotal: 200 << 20, MaxRatio: 200}
	BackupZip  = ZipLimits{MaxEntries: 10_000, MaxEntry: 64 << 20, MaxTotal: 2 << 30, MaxRatio: 200}
	// AnkiZip: an Anki package; only its collection is read (at most
	// 256 MiB), its media members are counted, never read.
	AnkiZip = ZipLimits{MaxEntries: 100_000, MaxEntry: 512 << 20, MaxTotal: 4 << 30, MaxRatio: 200}
)
