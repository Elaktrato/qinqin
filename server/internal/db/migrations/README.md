# Database migrations

Each file here changes the SQLite schema (or the data in it) once. The server carries all of them: they are embedded
in the binary (`//go:embed migrations/*.sql` in `../db.go`) and the schema of a database is what they add up to.
The result is generated into the wiki page [Database schema](https://github.com/Elaktrato/qinqin/wiki/Database-schema)
(`docs/wiki/Database-schema.md`, written by `server/tools/schemadoc`; regenerate it after adding a migration).

## How they are applied

- A file is named `NNN_name.sql`: three digits, an underscore, a lower-case name. Its **version** is the file name
  without `.sql` (`032_accounts`), and the table `schema_migrations (version, updated_at)` records each applied one.
- `db.Open` (and `db.OpenForSeed`) applies every migration whose version is not recorded yet, in file-name order.
  `qinqin serve`, `seed`, `adduser`, `recover`, `secret` and `maintenance` open the database this way, so starting
  the server is what upgrades it. `qinqin backup` and `qinqin doctor` never migrate (`db.OpenReadOnly`,
  `db.OpenExisting`).
- Each migration runs in **one transaction** together with its row in `schema_migrations`: a migration that fails is
  rolled back and not recorded, and the next start tries it again.
- Migrations run with SQLite's default `foreign_keys=OFF`, which is what lets a migration rebuild a referenced table
  (create a new table, copy, drop, rename) without the drop cascading into its children. `secure_delete` is on while
  migrating, so pages a migration frees are zeroed.
- `qinqin doctor` (and Settings → Admin → Health) compares the recorded versions with the binary's
  (`db.Migrations()`, `db.Applied()`): migrations not applied yet are a warning that starting the server fixes;
  versions the binary does not know mean a newer qinqin wrote the database, and that is a problem (an older binary
  cannot run on it: run the newer version again or restore a backup made for this one).

## Go steps and the frozen pattern

Some migrations need work SQL cannot do (hashing tokens, folding usernames, decoding the JSON of a retired plugin).
Such a migration has a **Go step**: a function in the map `goSteps` in `../gosteps.go`, keyed by the full version
(`"032_accounts"`). It runs right after the migration's SQL, inside the same transaction, so a failing step rolls the
SQL back and leaves the version unapplied. The steps today: 032, 038, 039 (`gosteps.go`), 044, 045 and 056
(`step044.go`, `step045.go`, `step056.go`).

A Go step must upgrade an old database the same way forever, whatever later releases change in the live code. So
migration code never imports application code (`qinqin/internal/...`). What a step needs of an application rule is
**copied** and frozen:

- into its own package `../stepNNN/` (`step032`: the username key; `step038`: the v0.3.0 flashcard row codec), a
  verbatim copy marked `FROZEN`, with a fixture in its `testdata/` written once from the live code when the
  migration shipped and a test that pins the copy to it; or
- into the step's own file in package `db` (`step044.go`, `step045.go`, `step056.go`), with a comment naming what it
  copies.

A frozen package is never edited and imports nothing of the application; a later migration that needs other
behaviour gets its own frozen copy. `TestMigrationCodeImportsNoLiveCode` (`../frozen_step_test.go`) enforces both
import rules, and a test in `../migrate_032_test.go` checks that every `goSteps` key names a migration file, so a
renamed file cannot silently lose its step.

## Rules

- **Never edit a migration that has shipped.** A database that already ran it never runs it again, so an edit makes
  new databases differ from upgraded ones. Change the schema with a new migration instead.
- **Never rename or delete one.** The version is the whole file name: a renamed file runs again on every existing
  database, and a deleted one leaves new databases without its change.
- **Numbers only go up.** A new migration takes the number after the newest file. Two migrations never share a
  number.
- **Gaps are allowed and stay empty.** There is no 066, 068, 070, 075, 077, 078, 086 or 093, and since v0.11.0 no
  104, 106, 108, 109, 110, 112, 113, 114 or 115. These are numbers that were reserved by work that then needed no
  migration (068 for #310, 070 for #309; in v0.11.0, placeholders handed out to parallel branches and renumbered at
  their merge: 106 for #356, 108 for #358, 110 for #360, 112 for #362) or that a branch used before it was renumbered
  at its merge (093 became 098 for #142); the reasons for the others were not recorded. The release notes of
  v0.10.0, v0.10.1 and v0.11.0 list the gaps too. A gap is never filled: a migration numbered below the newest one
  would run after the later migrations on an upgraded database but before them on a new one.

`TestMigrationNumbersOnlyGoUp` (`../numbering_test.go`) checks the names, that no number is used twice, that no new
gap appears below the newest migration (a file was removed or renumbered) and that no old gap is filled. Its list of
known gaps and the list above must agree.

## Adding a migration

1. Create `NNN_what_it_does.sql` with the next number. Plain SQL; several statements are fine (they run as one
   `Exec` in the migration's transaction). Begin with a comment saying what it does and for which issue.
2. To change a column or a constraint, rebuild the table: create the new table, copy the rows, drop the old one,
   rename the new one, then recreate its indexes and triggers. Keep every user's data; the migration tests check it.
3. If it needs a Go step, add it to `goSteps` and freeze what it uses (above). Never call live code from it.
4. Write `../migrate_NNN_test.go`: build a database at the previous version with `db.MigrateThrough(sqlDB,
   "<previous version>")` (on a fresh file such as `open030` in `../migrate_030_test.go` opens), insert the rows an
   older release would have left, migrate through the new version, and check that the data survived and the new rules
   hold. Tests in other packages use `db.OpenThrough(path, version)` for the same.
5. Run `go test ./internal/db/...` (and the whole `go test ./...`: `dbtest` and many packages build on the full
   schema).
6. Regenerate the schema page: `go run ./tools/schemadoc` from `server/` (CI runs it with `--check`).
