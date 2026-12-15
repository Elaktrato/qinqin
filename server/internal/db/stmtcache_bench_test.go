package db

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// BenchmarkStatementCache runs a typical joined read of the schema through
// a fresh prepare per call (uncached) and through the cache (#585).
func BenchmarkStatementCache(b *testing.B) {
	path := filepath.Join(b.TempDir(), "b.db")
	migrated, err := Open(path)
	if err != nil {
		b.Fatal(err)
	}
	if _, err := migrated.Exec(`INSERT INTO users (id, username, hash, updated_at) VALUES (1, 'a', 'x', 't')`); err != nil {
		b.Fatal(err)
	}
	if _, err := migrated.Exec(`INSERT INTO workspaces (id, user_id, name, language, updated_at) VALUES (1, 1, 'w', 'zh', 't')`); err != nil {
		b.Fatal(err)
	}
	migrated.Close()
	const q = `SELECT w.id, w.name, w.language, u.username FROM workspaces w JOIN users u ON u.id = w.user_id
		WHERE w.user_id = ? ORDER BY w.id`
	run := func(b *testing.B, sqlDB *sql.DB) {
		defer sqlDB.Close()
		sqlDB.SetMaxIdleConns(1)
		b.ResetTimer()
		for range b.N {
			rows, err := sqlDB.Query(q, 1)
			if err != nil {
				b.Fatal(err)
			}
			for rows.Next() {
				var id int64
				var name, lang, user string
				if err := rows.Scan(&id, &name, &lang, &user); err != nil {
					b.Fatal(err)
				}
			}
			rows.Close()
		}
	}
	b.Run("uncached", func(b *testing.B) {
		sqlDB, err := sql.Open("sqlite", path+"?"+Params("FULL"))
		if err != nil {
			b.Fatal(err)
		}
		run(b, sqlDB)
	})
	b.Run("cached", func(b *testing.B) {
		sqlDB, err := openCached(path + "?" + Params("FULL"))
		if err != nil {
			b.Fatal(err)
		}
		run(b, sqlDB)
	})
}
