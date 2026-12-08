package config

import (
	"fmt"
	"strconv"
	"strings"

	"qinqin/internal/ai"
	"qinqin/internal/auth"
	"qinqin/internal/secretbox"
)

// Secrets is QINQIN_SECRET and QINQIN_SECRET_PREVIOUS as read once, handed to
// the AI key store, the mail settings, the two-factor store, the sign-in
// providers, the web push key and the off-site backup credential.
type Secrets struct {
	State           secretbox.SecretState
	Current         *secretbox.Sealer // nil unless State is ok
	Previous        *secretbox.Sealer // nil when unset or unusable
	PreviousInvalid bool              // QINQIN_SECRET_PREVIOUS was set but is not 32 bytes of base64
}

// LoadSecrets parses the two variables (serve, and `qinqin secret`). It
// never fails and logs nothing: each consumer words its own state.
// QINQIN_SECRET_PREVIOUS is read only when QINQIN_SECRET is usable.
func LoadSecrets(getenv func(string) string) Secrets {
	raw, state := secretbox.ParseSecret(getenv("QINQIN_SECRET"))
	sec := Secrets{State: state}
	if state != secretbox.SecretOK {
		return sec
	}
	sec.Current = secretbox.NewSealer(raw)
	if p := getenv("QINQIN_SECRET_PREVIOUS"); p != "" {
		prev, pstate := secretbox.ParseSecret(p)
		if pstate != secretbox.SecretOK {
			sec.PreviousInvalid = true
			return sec
		}
		sec.Previous = secretbox.NewSealer(prev)
	}
	return sec
}

// AI is the AI service's switches. The service is built in cmd/qinqin; it
// logs Warnings where it reads Providers.
type AI struct {
	// AllowPrivate is QINQIN_AI_ALLOW_PRIVATE: custom endpoints may be on
	// loopback and private addresses.
	AllowPrivate bool
	// Provider is the legacy QINQIN_AI_PROVIDER as set: "" (real providers),
	// "anthropic", "fake", or anything else (AI off).
	Provider string
	// Providers is QINQIN_AI_PROVIDERS: the providers users may choose; nil
	// when it is unset or blank (all). Unknown ids are left out.
	Providers map[string]bool
	// Warnings are the log lines for the unknown ids in QINQIN_AI_PROVIDERS.
	Warnings []string
}

func loadAI(getenv func(string) string) AI {
	a := AI{AllowPrivate: truthy(getenv("QINQIN_AI_ALLOW_PRIVATE")), Provider: getenv("QINQIN_AI_PROVIDER")}
	if list := getenv("QINQIN_AI_PROVIDERS"); strings.TrimSpace(list) != "" {
		a.Providers, a.Warnings = parseProviders(list)
	}
	return a
}

// parseProviders reads QINQIN_AI_PROVIDERS: built-in ids plus "custom".
// Unknown ids are ignored with a warning; the map is never nil.
func parseProviders(list string) (map[string]bool, []string) {
	known := map[string]bool{"custom": true}
	for _, b := range ai.Builtins() {
		known[b.ID] = true
	}
	out := map[string]bool{}
	var warnings []string
	// logf keeps a log line for the wiring step that logs it (named so the
	// log-secret check of internal/atrest reads its arguments).
	logf := func(format string, a ...any) { warnings = append(warnings, fmt.Sprintf(format, a...)) }
	for _, id := range strings.Split(list, ",") {
		id = strings.TrimSpace(id)
		switch {
		case id == "":
		case known[id]:
			out[id] = true
		default:
			logf("AI: QINQIN_AI_PROVIDERS: unknown provider %q ignored", id)
		}
	}
	return out, warnings
}

// Backup is the off-site backups' switches (#233).
type Backup struct {
	// AllowPrivate is QINQIN_BACKUP_ALLOW_PRIVATE: targets may be on
	// loopback or a private network.
	AllowPrivate bool
	// LocalDir is QINQIN_BACKUP_LOCAL_DIR as set. Whether it is usable (an
	// absolute, existing directory outside the data directory) is checked
	// when the runner is built, against the data directory.
	LocalDir string
}

// Tokens is the personal access token lifetime (#328).
type Tokens struct {
	Policy auth.TokenPolicy
	// Warnings are the log lines for ignored or adjusted values.
	Warnings []string
}

// loadTokens reads QINQIN_TOKEN_DAYS (the default, 90) and
// QINQIN_TOKEN_MAX_DAYS (the longest, 365; it may be lowered, never raised).
// A value that is not a whole number in range is ignored with a warning; a
// default above the maximum becomes the maximum.
func loadTokens(getenv func(string) string) Tokens {
	t := Tokens{Policy: auth.DefaultTokenPolicy}
	// logf keeps a log line for the wiring step that logs it (named so the
	// log-secret check of internal/atrest reads its arguments).
	logf := func(format string, a ...any) { t.Warnings = append(t.Warnings, fmt.Sprintf(format, a...)) }
	read := func(name string, into *int) {
		v := strings.TrimSpace(getenv(name))
		if v == "" {
			return
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > auth.MaxTokenDays {
			logf("access tokens: %s must be a number of days from 1 to %d; ignored", name, auth.MaxTokenDays)
			return
		}
		*into = n
	}
	read("QINQIN_TOKEN_MAX_DAYS", &t.Policy.MaxDays)
	read("QINQIN_TOKEN_DAYS", &t.Policy.DefaultDays)
	if t.Policy.DefaultDays > t.Policy.MaxDays {
		logf("access tokens: QINQIN_TOKEN_DAYS is above QINQIN_TOKEN_MAX_DAYS; new tokens default to %d days", t.Policy.MaxDays)
		t.Policy.DefaultDays = t.Policy.MaxDays
	}
	return t
}
