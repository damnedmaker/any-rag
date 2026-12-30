package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/damnedmaker/any-rag/internal/config"
	"github.com/damnedmaker/any-rag/internal/engine"
)

func newMigrateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Migrate the local database to the latest schema and exit",
		Long: `Open the configured local database (the SQLite file of the local tenant, or
Postgres), apply every pending migration and exit. Meant for init containers and
CI; startup migration is unchanged. Refused when remote.url is set.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			db, err := migrateDatabase(cmd)
			if err != nil {
				return err
			}
			version, err := engine.Migrate(cmd.Context(), db)
			if err != nil {
				return err
			}
			out := migrateResult{db.Driver, version}
			return printResult(cmd, out, func(w io.Writer) error {
				_, err := fmt.Fprintf(w, "migrated %s to version %d\n", out.Driver, out.Version)
				return err
			})
		},
	}
	addOutputFlag(cmd)
	cmd.AddCommand(newMigrateDownCmd())
	return cmd
}

func newMigrateDownCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "down <version>",
		Short: "Take the local database down to a schema version and exit",
		Long: `Revert the migrations after <version> and exit. Run it with the release that
migrated the database, with the servers stopped, before installing the older
one. Data held only by the reverted schema is lost.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			version, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return usagef("version %q is not a number", args[0])
			}
			db, err := migrateDatabase(cmd)
			if err != nil {
				return err
			}
			got, err := engine.MigrateDown(cmd.Context(), db, version)
			if err != nil {
				return err
			}
			out := migrateResult{db.Driver, got}
			return printResult(cmd, out, func(w io.Writer) error {
				_, err := fmt.Fprintf(w, "%s is at version %d\n", out.Driver, out.Version)
				return err
			})
		},
	}
}

type migrateResult struct {
	Driver  string `json:"driver"`
	Version int64  `json:"version"`
}

// migrateDatabase is the local database the migrate commands act on.
func migrateDatabase(cmd *cobra.Command) (config.Database, error) {
	cfg, err := loadConfig(cmd)
	if err != nil {
		return config.Database{}, err
	}
	if cfg.Remote.URL != "" {
		return config.Database{}, &ConfigError{Err: errors.New("migrate runs against the local database: unset remote.url")}
	}
	return cfg.Database, nil
}
