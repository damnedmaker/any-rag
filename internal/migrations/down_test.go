package migrations

import (
	"database/sql"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func embedded(t *testing.T, driver Driver) fs.FS {
	t.Helper()
	sub, err := fs.Sub(files, string(driver))
	if err != nil {
		t.Fatal(err)
	}
	return sub
}

// hasDown reports whether a migration has a statement in its Down section.
func hasDown(body string) bool {
	_, down, _ := strings.Cut(body, "-- +goose Down")
	for _, line := range strings.Split(down, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "--") {
			return true
		}
	}
	return false
}

func TestEveryNewMigrationHasDown(t *testing.T) {
	for _, driver := range []Driver{SQLite, Postgres} {
		fsys := embedded(t, driver)
		names, err := fs.Glob(fsys, "*.sql")
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			v, err := version(name)
			if err != nil {
				t.Fatal(err)
			}
			body, err := fs.ReadFile(fsys, name)
			if err != nil {
				t.Fatal(err)
			}
			if v > floor && !hasDown(string(body)) {
				t.Errorf("%s/%s: no Down section", driver, name)
			}
		}
	}
	for _, body := range []string{"-- +goose Up\nSELECT 1;\n", "-- +goose Up\nSELECT 1;\n-- +goose Down\n-- nothing\n"} {
		if hasDown(body) {
			t.Errorf("hasDown(%q) = true", body)
		}
	}
}

// withFixture is the embedded migrations plus a last one with a Down, so there
// is something to revert whatever the newest real migration is.
func withFixture(t *testing.T, driver Driver) fs.FS {
	t.Helper()
	out := fstest.MapFS{"99999_fixture.sql": {Data: []byte(
		"-- +goose Up\nALTER TABLE documents ADD COLUMN fixture TEXT NOT NULL DEFAULT '';\n" +
			"-- +goose Down\nALTER TABLE documents DROP COLUMN fixture;\n")}}
	sub := embedded(t, driver)
	names, err := fs.Glob(sub, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		body, err := fs.ReadFile(sub, name)
		if err != nil {
			t.Fatal(err)
		}
		out[name] = &fstest.MapFile{Data: body}
	}
	return out
}

// downDB is an empty database of driver; Postgres only with
// ANY_RAG_TEST_POSTGRES_URL, which CI provides.
func downDB(t *testing.T, driver Driver) *sql.DB {
	t.Helper()
	name, dsn := "sqlite", SQLiteDSN(filepath.Join(t.TempDir(), "a.db"), "_pragma=busy_timeout(5000)", "_pragma=foreign_keys(1)")
	if driver == Postgres {
		name, dsn = "pgx", os.Getenv("ANY_RAG_TEST_POSTGRES_URL")
		if dsn == "" {
			t.Skip("ANY_RAG_TEST_POSTGRES_URL not set; Postgres migrations are proven in CI")
		}
	}
	db, err := sql.Open(name, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if driver == Postgres {
		reset := func() {
			if _, err := db.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
				t.Fatal(err)
			}
		}
		reset()
		t.Cleanup(reset) // later CI steps share the database: leave no fixture version
	}
	return db
}

func TestUpDownUpKeepsRows(t *testing.T) {
	for _, driver := range []Driver{SQLite, Postgres} {
		t.Run(string(driver), func(t *testing.T) {
			db := downDB(t, driver)
			fsys := withFixture(t, driver)
			id, err := up(t.Context(), db, driver, fsys, false)
			if err != nil {
				t.Fatal(err)
			}
			for _, q := range []string{
				"INSERT INTO embedding_spaces (space_key, provider, model, dims) VALUES ('k', 'p', 'm', 3)",
				"INSERT INTO collections (id, tenant_id, name, space_id) VALUES ('c1', 'default', 'c', 1)",
				"INSERT INTO documents (id, tenant_id, collection_id, path, content_hash, origin_instance_id) VALUES ('d1', 'default', 'c1', 'a.md', 'h', 'o')",
				"INSERT INTO chunks (id, tenant_id, document_id, ordinal, kind, chunk_hash, text, start_line, end_line, start_byte, end_byte) " +
					"VALUES ('k1', 'default', 'd1', 0, 'paragraph', 'h', 'needle', 1, 1, 0, 1)",
			} {
				if _, err := db.Exec(q); err != nil {
					t.Fatal(err)
				}
			}
			refused := func(name string, fsys fs.FS, target int64) {
				t.Helper()
				if _, err := down(t.Context(), db, driver, fsys, target); err == nil {
					t.Errorf("%s must be refused", name)
				}
			}
			refused("a target below the floor", fsys, floor-1)
			refused("a target above the newest migration", embedded(t, driver), 99999)
			refused("a database newer than the binary", embedded(t, driver), floor)
			if v, err := down(t.Context(), db, driver, fsys, floor); err != nil || v != floor {
				t.Fatalf("down = %d (%v)", v, err)
			}
			refused("a target above the database", fsys, 99999)
			if _, err := db.Exec("SELECT fixture FROM documents"); err == nil {
				t.Error("column of the reverted migration is still there")
			}
			again, err := up(t.Context(), db, driver, fsys, false)
			if err != nil || again != id {
				t.Fatalf("up again = %q (%v), want %q", again, err, id)
			}
			var text, fixture string
			err = db.QueryRow("SELECT k.text, d.fixture FROM chunks k JOIN documents d ON d.id = k.document_id").Scan(&text, &fixture)
			if err != nil || text != "needle" || fixture != "" {
				t.Errorf("rows after up, down, up: %q %q (%v)", text, fixture, err)
			}
		})
	}
}
