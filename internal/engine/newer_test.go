package engine_test

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/szymonrychu/any-rag/internal/backup"
	"github.com/szymonrychu/any-rag/internal/config"
	"github.com/szymonrychu/any-rag/internal/engine"
)

func TestOpenRefusesNewerDatabase(t *testing.T) {
	for driver, sqlDriver := range map[string]string{"sqlite": "sqlite", "postgres": "pgx"} {
		t.Run(driver, func(t *testing.T) {
			const marker = "placeholder-marker"
			d := databases(t)[driver](t)
			if driver == "sqlite" {
				d.URL = "file:" + filepath.Join(t.TempDir(), marker+".db")
			}
			ctx := context.Background()
			latest, err := engine.Migrate(ctx, d)
			if err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open(sqlDriver, d.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			if _, err := db.Exec("INSERT INTO goose_db_version (version_id, is_applied) VALUES (99999, true)"); err != nil {
				t.Fatal(err)
			}

			_, err = engine.Migrate(ctx, d)
			if err == nil {
				t.Fatal("a newer database must be refused")
			}
			for _, want := range []string{"version 99999", fmt.Sprintf("version %d,", latest), "unsafe_allow_newer_schema"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q lacks %q", err, want)
				}
			}
			for _, secret := range []string{d.URL, marker} {
				if strings.Contains(err.Error(), secret) {
					t.Errorf("error %q holds the database URL", err)
				}
			}

			d.UnsafeAllowNewerSchema = true
			var logged bytes.Buffer
			old := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
			defer slog.SetDefault(old)
			if _, err := engine.Migrate(ctx, d); err != nil {
				t.Fatalf("with the unsafe flag: %v", err)
			}
			for _, want := range []string{"level=WARN", "database_version=99999", fmt.Sprintf("known_version=%d", latest)} {
				if strings.Count(logged.String(), want) != 1 {
					t.Errorf("log %q lacks one %q", logged.String(), want)
				}
			}
			if strings.Contains(logged.String(), marker) {
				t.Errorf("log %q holds the database URL", logged.String())
			}
		})
	}
}

// An export of a newer database holds only this binary's tables and columns.
func TestExportOfNewerDatabaseCarriesThisBinarysVersion(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "rag.db")
	d := config.Database{Driver: "sqlite", URL: "file:" + path}
	latest, err := engine.Migrate(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec("INSERT INTO goose_db_version (version_id, is_applied) VALUES (99999, true)"); err != nil {
		t.Fatal(err)
	}
	d.UnsafeAllowNewerSchema = true
	e := open(t, stubConfig(d, "m"), nil, engine.WithoutReconcile())

	var buf bytes.Buffer
	rep, err := e.AdminExport(ctx, admin(e), &buf)
	if err != nil {
		t.Fatal(err)
	}
	rd, err := backup.NewReader(ctx, &buf, backup.DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rd.Close() }()
	if rep.SchemaVersion != latest || rd.Manifest.SchemaVersion != latest {
		t.Fatalf("version = %d in the report, %d in the archive, want %d", rep.SchemaVersion, rd.Manifest.SchemaVersion, latest)
	}
}
