package config

// Var is one QINQIN_* variable of the configuration reference
// (docs/wiki/Admin-environment-variables.md).
type Var struct {
	Name string
	// Table is the wiki table that documents it: "Stack variables", "Server
	// variables", "Set by the image" or "Command-line only".
	Table string
	// Default is the value it takes when unset, in the wiki's words; "" when
	// unset means off, empty or none (the wiki's row says what that does).
	Default string
	// Reader is who reads it: "config" (Load), "cmd" (cmd/qinqin: every
	// command's defaults, or one command) or "compose" (docker-compose.yml
	// only).
	Reader string
}

// The wiki's tables.
const (
	TableStack   = "Stack variables"
	TableServer  = "Server variables"
	TableImage   = "Set by the image"
	TableCommand = "Command-line only"
)

// Reference is every QINQIN_* variable qinqin reads or its compose file
// uses, with its default. The reference test checks it against the code
// (every name the server's Go code reads is here, read by the reader named)
// and against the wiki (names, tables, defaults); the defaults test checks
// that an empty environment loads these defaults.
var Reference = []Var{
	{"QINQIN_IMAGE", TableStack, "ghcr.io/elaktrato/qinqin:latest", "config"},
	{"QINQIN_PORT", TableStack, "8080", "compose"},
	{"QINQIN_DATA_VOLUME", TableStack, "qinqin-data", "compose"},

	{"QINQIN_SECRET", TableServer, "", "config"},
	{"QINQIN_SECRET_PREVIOUS", TableServer, "", "config"},
	{"QINQIN_TOKEN_DAYS", TableServer, "90", "config"},
	{"QINQIN_TOKEN_MAX_DAYS", TableServer, "365", "config"},
	{"QINQIN_BOOTSTRAP_ADMIN", TableServer, DefaultBootstrapAdmin, "config"},
	{"QINQIN_BOOTSTRAP_PASSWORD", TableServer, "", "config"},
	{"QINQIN_COMMON_PASSWORDS_FILE", TableServer, "", "config"},
	{"QINQIN_PUBLIC_URL", TableServer, "", "config"},
	{"QINQIN_VAPID_SUBJECT", TableServer, "", "config"},
	{"QINQIN_UPDATE_TOKEN", TableServer, "", "config"},
	{"QINQIN_UPDATE_PROVIDER", TableServer, "manual", "config"},
	{"QINQIN_UPDATE_URL", TableServer, "", "config"},
	{"QINQIN_UPDATE_URL_FILE", TableServer, "", "config"},
	{"QINQIN_UPDATE_PROVIDER_TOKEN", TableServer, "", "config"},
	{"QINQIN_UPDATE_PROVIDER_TOKEN_FILE", TableServer, "", "config"},
	{"QINQIN_UPDATE_ALLOW_PRIVATE", TableServer, "", "config"},
	{"QINQIN_UPDATE_AGENT_DIR", TableServer, "/data/updates", "config"},
	{"QINQIN_TRUSTED_PROXIES", TableServer, "private", "config"},
	{"QINQIN_EXTENSION_ORIGINS", TableServer, "chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg", "config"},
	{"QINQIN_APP_ORIGINS", TableServer, "http://*.localhost", "config"},
	{"QINQIN_SMTP_ALLOW_PRIVATE", TableServer, "", "config"},
	{"QINQIN_OIDC_ALLOW_PRIVATE", TableServer, "", "config"},
	{"QINQIN_IMPORT_ALLOW_PRIVATE", TableServer, "", "config"},
	{"QINQIN_BACKUP_LOCAL_DIR", TableServer, "", "config"},
	{"QINQIN_BACKUP_ALLOW_PRIVATE", TableServer, "", "config"},
	{"QINQIN_AI_PROVIDERS", TableServer, "", "config"},
	{"QINQIN_AI_ALLOW_PRIVATE", TableServer, "", "config"},
	{"QINQIN_AI_PROVIDER", TableServer, "", "config"},
	{"QINQIN_TESSERACT", TableServer, DefaultTesseract, "config"},
	{"QINQIN_SPEECH_ENGINE", TableServer, DefaultSpeechEngine, "config"},
	{"QINQIN_SPEECH_THREADS", TableServer, "2", "config"},
	{"QINQIN_SPEECH_IDLE", TableServer, "10m", "config"},
	{"QINQIN_SPEECH_CACHE_MB", TableServer, "500", "config"},
	{"QINQIN_PACK_FETCH", TableServer, "on", "config"},
	{"QINQIN_MAINTENANCE", TableServer, "", "config"},
	{"QINQIN_MAINTENANCE_MESSAGE", TableServer, "", "config"},
	{"QINQIN_METRICS_ADDR", TableServer, "", "config"},
	{"QINQIN_METRICS_TOKEN", TableServer, "", "config"},
	{"QINQIN_METRICS_TOKEN_FILE", TableServer, "", "config"},
	{"QINQIN_AUTO_SEED", TableServer, "on", "config"},
	{"QINQIN_SEED_LANGUAGES", TableServer, "", "config"},
	{"QINQIN_SEED_MEANINGS", TableServer, "", "config"},

	{"QINQIN_DATA", TableImage, "./data", "cmd"},
	{"QINQIN_PACKS", TableImage, "plugins/data", "cmd"},
	{"QINQIN_DATA_LANGUAGES", TableImage, "", "config"},
	{"QINQIN_DATA_MEANINGS", TableImage, "", "config"},
	{"QINQIN_RUN_AS", TableImage, "", "cmd"},
	{"QINQIN_HELPER_AS", TableImage, "", "cmd"},

	{"QINQIN_PASSWORD", TableCommand, "", "cmd"},
	{"QINQIN_BACKUP_PASSPHRASE", TableCommand, "", "cmd"},
}
