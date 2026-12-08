// Package step032 is the frozen code of migration 032's Go step: UsernameKey,
// the username identity (NFKC, then full case folding) that the step stores
// as users.username_key for every account of a v0.2.x database.
//
// It is a copy of model.UsernameKey as the migration shipped it (#171), so a
// later change to the live rule can never change how an old database
// upgrades. Never edit it; testdata/username-keys-032.json pins its results,
// and a later migration that needs other behaviour gets its own frozen
// package. It imports nothing of the application (TestMigrationCodeImportsNoLiveCode
// in package db); server/internal/db/migrations/README.md describes the pattern.
package step032
