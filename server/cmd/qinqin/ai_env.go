package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"qinqin/internal/ai"
	"qinqin/internal/aibudget"
	"qinqin/internal/config"
	"qinqin/internal/periodic"
)

// newAIService builds the AI service from the configuration (QINQIN_SECRET,
// QINQIN_SECRET_PREVIOUS, QINQIN_AI_PROVIDER, QINQIN_AI_PROVIDERS and
// QINQIN_AI_ALLOW_PRIVATE). It never fails: a missing or malformed secret turns
// AI off with a reason (the key store stays nil, so nothing can be stored in
// plain text) and the server still starts. It logs state words only, never a
// secret or its fingerprint.
func newAIService(sqlDB *sql.DB, cfg config.AI, sec config.Secrets, logf func(string, ...any)) *ai.Service {
	allowPrivate := cfg.AllowPrivate
	policy := ai.GuardPolicy{AllowPrivate: allowPrivate}
	reg := &ai.Registry{Custom: &ai.CustomStore{DB: sqlDB, Policy: policy}}
	svc := &ai.Service{
		Registry:  reg,
		Selection: &ai.Selection{DB: sqlDB},
		Limiter:   &ai.Limiter{DB: sqlDB, PerHour: ai.HourlyLimit},
	}

	state := sec.State
	svc.Secret = state
	logf("AI: QINQIN_SECRET %s", state)
	switch state {
	case ai.SecretInvalid:
		logf("AI disabled: QINQIN_SECRET is not 32 bytes of base64")
	case ai.SecretMissing:
		logf("AI keys cannot be stored: QINQIN_SECRET is not set")
	}
	if allowPrivate {
		logf("AI: custom endpoints may reach private addresses")
	}

	realAdapters := func() {
		builtin := ai.NewBuiltinClient(nil)
		svc.Adapters = map[ai.Kind]ai.Provider{
			ai.KindAnthropic: ai.NewClaude(option.WithHTTPClient(builtin)),
			ai.KindOpenAI:    &ai.OpenAICompat{HTTP: builtin, CustomHTTP: ai.NewGuardedClient(policy, nil), Spec: reg.Lookup},
			ai.KindGemini:    &ai.Gemini{HTTP: builtin},
		}
	}
	switch p := cfg.Provider; p {
	case "":
		realAdapters()
	case "anthropic":
		realAdapters()
		reg.Enabled = map[string]bool{"anthropic": true}
		logf("AI: QINQIN_AI_PROVIDER=anthropic limits AI to Anthropic; use QINQIN_AI_PROVIDERS to choose providers")
	case "fake":
		svc.Fake = true
		logf("AI provider: fake (test only, no real AI)")
	default:
		logf("AI disabled: unknown QINQIN_AI_PROVIDER %q", p)
	}
	if cfg.Providers != nil {
		for _, w := range cfg.Warnings {
			logf("%s", w)
		}
		reg.Enabled = cfg.Providers
	}

	if state != ai.SecretOK {
		return svc
	}
	svc.Keys = &ai.KeyStore{DB: sqlDB, Current: sec.Current, AADFor: reg.AADFor}
	svc.ServerKey = &ai.ServerKeyStore{DB: sqlDB, Current: sec.Current, AADFor: reg.ServerAADFor}
	if sec.PreviousInvalid {
		logf("AI: QINQIN_SECRET_PREVIOUS is not 32 bytes of base64; ignored")
		return svc
	}
	if sec.Previous != nil {
		svc.Keys.Previous = sec.Previous
		n, err := svc.Keys.Rotate(context.Background())
		if err != nil {
			logf("AI: rotating keys to the new QINQIN_SECRET failed: %v", err)
		} else {
			logf("rotated %d AI keys to the new QINQIN_SECRET", n)
		}
		svc.ServerKey.Previous = sec.Previous
		if n, err := svc.ServerKey.Rotate(context.Background()); err != nil {
			logf("AI: rotating the server's AI key to the new QINQIN_SECRET failed: %v", err)
		} else if n > 0 {
			logf("rotated the server's AI key to the new QINQIN_SECRET")
		}
	}
	return svc
}

// aiJanitor prunes AI call rows older than 7 days, and the spending of the
// server's key older than aibudget.KeepMonths, at start and then every
// interval, until ctx ends.
func aiJanitor(ctx context.Context, svc *ai.Service, every time.Duration, logf func(string, ...any)) {
	if svc == nil || svc.Limiter == nil {
		return
	}
	sweep := func() {
		if err := svc.Limiter.Prune(ctx, 7*24*time.Hour); err != nil && ctx.Err() == nil {
			logf("AI janitor: %v", err)
		}
		// #342: the months of spending of the server's key past the kept ones.
		if err := aibudget.Prune(ctx, svc.Limiter.DB, time.Now()); err != nil && ctx.Err() == nil {
			logf("AI janitor: %v", err)
		}
	}
	periodic.Job{Name: "AI janitor", Every: every, Logf: logf, Pass: func(context.Context) { sweep() }}.Run(ctx)
}
