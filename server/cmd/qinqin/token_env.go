package main

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	"qinqin/internal/auth"
)

// tokenPolicyFromEnv reads the personal access token lifetime (#328):
// QINQIN_TOKEN_DAYS (the default, 90) and QINQIN_TOKEN_MAX_DAYS (the
// longest, 365; it may be lowered, never raised). A value that is not a
// whole number in range is ignored with a log line; a default above the
// maximum becomes the maximum.
func tokenPolicyFromEnv(getenv func(string) string, logf func(string, ...any)) auth.TokenPolicy {
	p := auth.DefaultTokenPolicy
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
	read("QINQIN_TOKEN_MAX_DAYS", &p.MaxDays)
	read("QINQIN_TOKEN_DAYS", &p.DefaultDays)
	if p.DefaultDays > p.MaxDays {
		logf("access tokens: QINQIN_TOKEN_DAYS is above QINQIN_TOKEN_MAX_DAYS; new tokens default to %d days", p.MaxDays)
		p.DefaultDays = p.MaxDays
	}
	return p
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
