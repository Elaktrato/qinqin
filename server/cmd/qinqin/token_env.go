package main

import (
	"context"
	"database/sql"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/config"
)

// tokenPolicy is the personal access token lifetime (#328) as config.Load
// read it (QINQIN_TOKEN_DAYS, QINQIN_TOKEN_MAX_DAYS); it logs the values
// that were ignored or adjusted.
func tokenPolicy(t config.Tokens, logf func(string, ...any)) auth.TokenPolicy {
	for _, w := range t.Warnings {
		logf("%s", w)
	}
	return t.Policy
}

// clampTokens applies a lowered maximum to the tokens made before it.
func clampTokens(ctx context.Context, sqlDB *sql.DB, p auth.TokenPolicy, logf func(string, ...any)) {
	n, err := auth.ClampTokenExpiry(ctx, sqlDB, p.MaxDays, time.Now())
	if err != nil {
		logf("access tokens: applying QINQIN_TOKEN_MAX_DAYS: %v", err)
	} else if n > 0 {
		logf("access tokens: %d tokens now expire %d days after they were made (QINQIN_TOKEN_MAX_DAYS)", n, p.MaxDays)
	}
}
