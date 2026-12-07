package config

import (
	"strings"

	"qinqin/internal/update"
)

// DefaultBootstrapAdmin is the bootstrap administrator's name when
// QINQIN_BOOTSTRAP_ADMIN is empty (#211).
const DefaultBootstrapAdmin = "admin"

// Bootstrap is QINQIN_BOOTSTRAP_ADMIN and QINQIN_BOOTSTRAP_PASSWORD as set.
// They are checked only at a start while no user exists (cmd/qinqin's
// bootstrap step): a wrong value never stops an instance that has users.
type Bootstrap struct {
	Admin    string // "": DefaultBootstrapAdmin; "off" (any case): no bootstrap
	Password string // "": a generated password, logged once
}

// autoSeedOff reports whether QINQIN_AUTO_SEED is 0, false or off (any
// case, spaces around).
func autoSeedOff(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "0", "false", "off":
		return true
	}
	return false
}

// DefaultTesseract is the OCR binary when QINQIN_TESSERACT is empty: the
// tesseract on PATH.
const DefaultTesseract = "tesseract"

// Tesseract is the offline OCR binary: QINQIN_TESSERACT, and the third-party
// TESSDATA_PREFIX, which the binary gets when the operator set it.
type Tesseract struct {
	Path       string
	DataPrefix string
}

// Update is the release check's token (QINQIN_UPDATE_TOKEN), the running
// image (QINQIN_IMAGE, passed in by the compose file) and the update
// provider's settings, which update.NewProviderConfig resolves against the
// data directory.
type Update struct {
	Provider update.ProviderSettings
	Token    string
	Image    string
}
