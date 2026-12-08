// Package step038 is the frozen code of migration 038's Go step, which
// moves the flashcard rows of the retired qinqin-flashcards plugin
// (plugin_data rows in Namespace) into the typed study_* tables: the legacy
// key codec (FamilyOf, FromLegacy, ToLegacy), the row shapes and their
// validation (Decode, Validate) and the insert into the tables as 038
// created them (Insert).
//
// It is a copy of server/internal/study/rows as the migration shipped it
// (v0.3.0 rows), so a later change to the live codec or the study tables can
// never change how an old database upgrades. Never edit it;
// testdata/legacy-codec-038.json pins its results, and a later migration
// that needs other behaviour gets its own frozen package. It imports nothing
// of the application (TestMigrationCodeImportsNoLiveCode in package db);
// server/internal/db/migrations/README.md describes the pattern.
package step038
