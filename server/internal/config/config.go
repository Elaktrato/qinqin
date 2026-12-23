// Package config is the server's configuration: every QINQIN_* variable
// `qinqin serve` reads, read once at start-up by Load, checked, and handed to
// the packages as values (#420). No package below cmd/qinqin reads the
// environment itself (the guard test in this package checks it); the names,
// defaults and meanings are the wiki's reference
// (docs/wiki/Admin-environment-variables.md), which Reference mirrors and
// the reference test compares.
//
// Load fails only where a start fails today: a malformed
// QINQIN_TRUSTED_PROXIES, QINQIN_EXTENSION_ORIGINS, QINQIN_APP_ORIGINS, QINQIN_PUBLIC_URL,
// QINQIN_MAINTENANCE or its message, metrics settings, or an unreadable
// QINQIN_COMMON_PASSWORDS_FILE. Every other wrong value is ignored with a log
// line, as before: the section keeps the line in Warnings and the wiring step
// that logged it logs it.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"qinqin/internal/api"
	"qinqin/internal/auth"
	"qinqin/internal/doctor"
	"qinqin/internal/mail"
	"qinqin/internal/maintenance"
	"qinqin/internal/seedchoice"
	"qinqin/internal/update"
)

// Config is the configuration of a serving instance. It holds secrets: never
// log or print it.
type Config struct {
	// TrustedProxies is QINQIN_TRUSTED_PROXIES as api.ParseTrustedProxies
	// read it (empty: the private networks).
	TrustedProxies []netip.Prefix
	// ExtensionOrigins is QINQIN_EXTENSION_ORIGINS (the browser add-on's
	// origins, #58) as api.ParseExtensionOrigins read it.
	ExtensionOrigins []string
	// AppOrigins is QINQIN_APP_ORIGINS (the Android app's bundled web app,
	// #456) as api.ParseAppOrigins read it.
	AppOrigins []string
	// CommonPasswords is the list QINQIN_COMMON_PASSWORDS_FILE names; nil
	// when it is unset.
	CommonPasswords *auth.CommonPasswords
	// PublicURL is QINQIN_PUBLIC_URL, normalised; "" when unset.
	PublicURL string
	// Maintenance is QINQIN_MAINTENANCE=on with QINQIN_MAINTENANCE_MESSAGE;
	// nil when maintenance is not forced (#340).
	Maintenance *maintenance.Forced
	// Metrics is the separate metrics listener (#158).
	Metrics Metrics

	// Secrets is QINQIN_SECRET and QINQIN_SECRET_PREVIOUS as parsed.
	Secrets Secrets
	// AI is the AI service's switches.
	AI AI
	// SMTPAllowPrivate is QINQIN_SMTP_ALLOW_PRIVATE: the mail server may be
	// on loopback or a private network.
	SMTPAllowPrivate bool
	// OIDCAllowPrivate is QINQIN_OIDC_ALLOW_PRIVATE: sign-in providers may
	// be reached at private addresses (#337).
	OIDCAllowPrivate bool
	// ImportAllowPrivate is QINQIN_IMPORT_ALLOW_PRIVATE: the reader's text
	// import may fetch pages from private addresses (#69).
	ImportAllowPrivate bool
	// Backup is the off-site backups' switches (#233).
	Backup Backup
	// Tokens is the personal access token lifetime (#328).
	Tokens Tokens
	// VAPIDSubject is QINQIN_VAPID_SUBJECT, the web push contact (#139);
	// "": the project page.
	VAPIDSubject string

	// Bootstrap is the first administrator of a fresh instance (#211).
	Bootstrap Bootstrap
	// AutoSeed is false when QINQIN_AUTO_SEED is 0, false or off: the first
	// start does not install the bundled packs.
	AutoSeed bool
	// SeedChoice is QINQIN_SEED_LANGUAGES and QINQIN_SEED_MEANINGS (else the
	// image's QINQIN_DATA_LANGUAGES and QINQIN_DATA_MEANINGS): the languages
	// the first start installs the bundled packs of, without asking the
	// first administrator (SeedChosen false: unset, Setup asks).
	SeedChoice seedchoice.Choice
	SeedChosen bool
	// Tesseract is the offline OCR binary (#150).
	Tesseract Tesseract
	// Speech is the natural voice's engine and the pack fetching switch
	// (docs/contracts/speech/).
	Speech Speech
	// Update is the release check and the update provider (#153, #155).
	Update Update
	// Doctor is what the health checks read (the health page and the
	// dashboard's Health section), as set: see LoadDoctor.
	Doctor doctor.Settings
}

// Load reads and checks the configuration. getenv is os.Getenv, readFile
// os.ReadFile (a *_FILE variable). The checks that stop a start run in the
// order serve always ran them, and the first failure is returned with the
// message it always had.
func Load(getenv func(string) string, readFile func(string) ([]byte, error)) (Config, error) {
	var c Config
	var err error
	if c.TrustedProxies, err = api.ParseTrustedProxies(getenv("QINQIN_TRUSTED_PROXIES")); err != nil {
		return Config{}, fmt.Errorf("QINQIN_TRUSTED_PROXIES: %w", err)
	}
	if c.ExtensionOrigins, err = api.ParseExtensionOrigins(getenv("QINQIN_EXTENSION_ORIGINS")); err != nil {
		return Config{}, fmt.Errorf("QINQIN_EXTENSION_ORIGINS: %w", err)
	}
	if c.AppOrigins, err = api.ParseAppOrigins(getenv("QINQIN_APP_ORIGINS")); err != nil {
		return Config{}, fmt.Errorf("QINQIN_APP_ORIGINS: %w", err)
	}
	if c.CommonPasswords, err = CommonPasswords(getenv); err != nil {
		return Config{}, err
	}
	if c.PublicURL, err = publicURL(getenv("QINQIN_PUBLIC_URL")); err != nil {
		return Config{}, err
	}
	if c.Maintenance, err = Maintenance(getenv); err != nil {
		return Config{}, err
	}
	if c.Metrics, err = loadMetrics(getenv, readFile); err != nil {
		return Config{}, err
	}
	c.Secrets = LoadSecrets(getenv)
	c.AI = loadAI(getenv)
	c.SMTPAllowPrivate = truthy(getenv("QINQIN_SMTP_ALLOW_PRIVATE"))
	c.OIDCAllowPrivate = truthy(getenv("QINQIN_OIDC_ALLOW_PRIVATE"))
	c.ImportAllowPrivate = truthy(getenv("QINQIN_IMPORT_ALLOW_PRIVATE"))
	c.Backup = Backup{AllowPrivate: truthy(getenv("QINQIN_BACKUP_ALLOW_PRIVATE")), LocalDir: getenv("QINQIN_BACKUP_LOCAL_DIR")}
	c.Tokens = loadTokens(getenv)
	c.VAPIDSubject = getenv("QINQIN_VAPID_SUBJECT")
	c.Bootstrap = Bootstrap{Admin: getenv("QINQIN_BOOTSTRAP_ADMIN"), Password: getenv("QINQIN_BOOTSTRAP_PASSWORD")}
	c.AutoSeed = !autoSeedOff(getenv("QINQIN_AUTO_SEED"))
	if c.SeedChoice, c.SeedChosen, err = LoadSeedChoice(getenv); err != nil {
		return Config{}, err
	}
	c.Tesseract = Tesseract{Path: TesseractPath(getenv), DataPrefix: getenv("TESSDATA_PREFIX")}
	c.Speech = loadSpeech(getenv)
	c.Update = Update{
		Provider: update.ProviderSettings{
			Provider:     getenv("QINQIN_UPDATE_PROVIDER"),
			URL:          getenv("QINQIN_UPDATE_URL"),
			URLFile:      getenv("QINQIN_UPDATE_URL_FILE"),
			Token:        getenv("QINQIN_UPDATE_PROVIDER_TOKEN"),
			TokenFile:    getenv("QINQIN_UPDATE_PROVIDER_TOKEN_FILE"),
			AgentDir:     getenv("QINQIN_UPDATE_AGENT_DIR"),
			AllowPrivate: getenv("QINQIN_UPDATE_ALLOW_PRIVATE"),
		},
		Token: getenv("QINQIN_UPDATE_TOKEN"),
		Image: getenv("QINQIN_IMAGE"),
	}
	c.Doctor = LoadDoctor(getenv)
	return c, nil
}

// LoadDoctor reads what the health checks read, raw and unchecked: the
// doctor words what is wrong with each, and `qinqin doctor` must run on
// values serve would refuse (a malformed QINQIN_PUBLIC_URL) or skip (a bad
// QINQIN_SECRET_PREVIOUS next to a missing QINQIN_SECRET).
func LoadDoctor(getenv func(string) string) doctor.Settings {
	return doctor.Settings{
		Secret:           getenv("QINQIN_SECRET"),
		SecretPrevious:   getenv("QINQIN_SECRET_PREVIOUS"),
		PublicURL:        getenv("QINQIN_PUBLIC_URL"),
		SMTPAllowPrivate: getenv("QINQIN_SMTP_ALLOW_PRIVATE"),
	}
}

// truthy is how serve reads its on/off switches (the *_ALLOW_PRIVATE ones):
// 1 or true, in any case and with spaces around; anything else is off.
func truthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true":
		return true
	}
	return false
}

// CommonPasswords loads QINQIN_COMMON_PASSWORDS_FILE; nil, nil when it is
// unset. A set but unreadable file is an error: serve, `qinqin adduser` and
// `qinqin recover` refuse to run rather than skip the check they were told
// to make.
func CommonPasswords(getenv func(string) string) (*auth.CommonPasswords, error) {
	path := strings.TrimSpace(getenv("QINQIN_COMMON_PASSWORDS_FILE"))
	if path == "" {
		return nil, nil
	}
	c, err := auth.LoadCommonPasswordsFile(path)
	if err != nil {
		return nil, fmt.Errorf("QINQIN_COMMON_PASSWORDS_FILE: %w", err)
	}
	return c, nil
}

// Maintenance reads QINQIN_MAINTENANCE and QINQIN_MAINTENANCE_MESSAGE (serve,
// and `qinqin maintenance`, whose status says when the environment forces
// it on); see maintenance.ParseForced.
func Maintenance(getenv func(string) string) (*maintenance.Forced, error) {
	return maintenance.ParseForced(getenv("QINQIN_MAINTENANCE"), getenv("QINQIN_MAINTENANCE_MESSAGE"))
}

// publicURL checks QINQIN_PUBLIC_URL, the canonical public address (passkeys
// bind to its host, #156). Unset is fine ("" then); a malformed value stops
// the start.
func publicURL(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	u, err := mail.NormalisePublicURL(raw)
	if err != nil {
		return "", errors.New("QINQIN_PUBLIC_URL: use an address such as https://qinqin.example.org (no path, query or login)")
	}
	return u, nil
}

// MinMetricsToken is the shortest bearer token the metrics listener accepts.
const MinMetricsToken = 32

// Metrics is the metrics listener (#158): off unless Addr is set.
type Metrics struct {
	Addr  string // host:port of the separate listener; "" = off
	Token string // bearer token; required unless Addr is a loopback address
}

// On reports whether the metrics listener is configured.
func (m Metrics) On() bool { return m.Addr != "" }

// loadMetrics reads QINQIN_METRICS_ADDR and QINQIN_METRICS_TOKEN or
// QINQIN_METRICS_TOKEN_FILE. Metrics are off without an address. A listener
// on anything but loopback needs a token, and a token must be at least 32
// printable characters. Errors never show the token.
func loadMetrics(getenv func(string) string, readFile func(string) ([]byte, error)) (Metrics, error) {
	addr := strings.TrimSpace(getenv("QINQIN_METRICS_ADDR"))
	if addr == "" {
		return Metrics{}, nil
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return Metrics{}, fmt.Errorf("QINQIN_METRICS_ADDR: want host:port such as 127.0.0.1:9090, got %q", addr)
	}
	if n, err := strconv.Atoi(port); err != nil || n < 0 || n > 65535 {
		return Metrics{}, fmt.Errorf("QINQIN_METRICS_ADDR: %q is not a port number", port)
	}
	cfg := Metrics{Addr: addr}

	token, file := getenv("QINQIN_METRICS_TOKEN"), getenv("QINQIN_METRICS_TOKEN_FILE")
	switch {
	case token != "" && file != "":
		return Metrics{}, errors.New("QINQIN_METRICS_TOKEN and QINQIN_METRICS_TOKEN_FILE: set one, not both")
	case file != "":
		b, err := readFile(file)
		if err != nil {
			return Metrics{}, fmt.Errorf("QINQIN_METRICS_TOKEN_FILE: cannot read %s", file)
		}
		token = strings.TrimRight(string(b), "\r\n")
	}
	if token != "" || file != "" {
		if len(token) < MinMetricsToken {
			return Metrics{}, fmt.Errorf("the metrics token must be at least %d characters (generate one with: head -c 32 /dev/urandom | base64)", MinMetricsToken)
		}
		for _, r := range token {
			if r <= ' ' || r > '~' {
				return Metrics{}, errors.New("the metrics token must be printable ASCII without spaces")
			}
		}
		cfg.Token = token
	}
	if cfg.Token == "" && !loopbackHost(host) {
		return Metrics{}, fmt.Errorf("QINQIN_METRICS_ADDR %q is reachable from the network: set QINQIN_METRICS_TOKEN or QINQIN_METRICS_TOKEN_FILE, or listen on 127.0.0.1", addr)
	}
	return cfg, nil
}

// loopbackHost reports whether host names only this machine: "localhost" or
// a loopback IP. An empty host (all interfaces) is not.
func loopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// TesseractPath is the OCR binary: QINQIN_TESSERACT, or DefaultTesseract.
// cmd/qinqin also reads it at a root start, for the helper launcher (#574).
func TesseractPath(getenv func(string) string) string {
	if p := getenv("QINQIN_TESSERACT"); p != "" {
		return p
	}
	return DefaultTesseract
}

// HostDirs are the directories the server writes that the host may have
// mounted: a local backup directory (empty when unset) and, with the agent
// update provider, the host agent's shared directory (its default
// <dataDir>/updates when unset; empty for another provider). cmd/qinqin hands
// them to the server's user at a root start (#574), before Load runs.
func HostDirs(getenv func(string) string, dataDir string) (backupLocal, agentDir string) {
	backupLocal = strings.TrimSpace(getenv("QINQIN_BACKUP_LOCAL_DIR"))
	s := update.ProviderSettings{Provider: getenv("QINQIN_UPDATE_PROVIDER"), AgentDir: getenv("QINQIN_UPDATE_AGENT_DIR")}
	if strings.ToLower(strings.TrimSpace(s.Provider)) == update.KindAgent {
		noFile := func(string) ([]byte, error) { return nil, os.ErrNotExist }
		agentDir = update.NewProviderConfig(s, noFile, dataDir).AgentDir()
	}
	return backupLocal, agentDir
}

// LoadSeedChoice reads QINQIN_SEED_LANGUAGES and QINQIN_SEED_MEANINGS: the
// languages whose bundled packs the first start (and `qinqin seed`)
// installs; ok is false when none is named.
//
// When QINQIN_SEED_LANGUAGES is empty, QINQIN_DATA_LANGUAGES and
// QINQIN_DATA_MEANINGS stand in: an image built with DATA_LANGUAGES sets them
// to the languages it holds (the compose file passes QINQIN_SEED_LANGUAGES
// empty, which would otherwise hide the image's choice).
func LoadSeedChoice(getenv func(string) string) (c seedchoice.Choice, ok bool, err error) {
	languages, meanings, names := getenv("QINQIN_SEED_LANGUAGES"), getenv("QINQIN_SEED_MEANINGS"), "QINQIN_SEED_LANGUAGES / QINQIN_SEED_MEANINGS"
	if strings.TrimSpace(languages) == "" && strings.TrimSpace(meanings) == "" {
		languages, meanings, names = getenv("QINQIN_DATA_LANGUAGES"), getenv("QINQIN_DATA_MEANINGS"), "QINQIN_DATA_LANGUAGES / QINQIN_DATA_MEANINGS"
	}
	c, ok, err = seedchoice.Parse(languages, meanings)
	if err != nil {
		err = fmt.Errorf("%s: %w", names, err)
	}
	return c, ok, err
}
