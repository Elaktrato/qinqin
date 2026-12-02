package main

import (
	"context"
	"database/sql"

	"qinqin/internal/doctor"
)

// warnStalePackTerms logs one warning per installed pack of any type whose
// stored license, attribution or notice differs from its manifest under
// roots: the Sources page shows the stored copy, which only `qinqin seed`
// refreshes. The typical case is an upgrade past migration 024, which adds
// every notice empty. qinqin doctor reports the same (doctor.FindStaleTerms).
//
// It is advisory and read-only: a missing root is silent, an unreadable
// or invalid pack is skipped with a log line, a failed query is logged,
// and nothing is ever written.
func warnStalePackTerms(ctx context.Context, sqlDB *sql.DB, roots []string, logf func(format string, args ...any)) {
	found, skipped := doctor.WalkPacks(roots)
	stale, err := doctor.FindStaleTerms(ctx, sqlDB, found)
	if err != nil {
		logf("pack notice check: %v", err)
		return
	}
	for _, s := range skipped {
		logf("pack notice check: skipped %s: %v", s.Path, s.Err)
	}
	for _, s := range stale {
		logf(`pack %s: stored license/attribution/notice differs from %s; run "qinqin seed" to refresh`, s.PackID, s.Manifest)
	}
}

// warnMissingPackTexts logs one line per installed pack whose licence
// files were never collected (imported before the server kept them), so
// its data package says licenseTexts false until an administrator re-seeds.
// Advisory and read-only like warnStalePackTerms: a failed query is logged.
func warnMissingPackTexts(ctx context.Context, sqlDB *sql.DB, logf func(format string, args ...any)) {
	missing, err := doctor.MissingTexts(ctx, sqlDB)
	if err != nil {
		logf("pack licence text check: %v", err)
		return
	}
	for _, p := range missing {
		logf(`pack %s: no licence texts stored; run "qinqin seed"`, p.PackID)
	}
}
