package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damnedmaker/any-rag/internal/selfupdate"
)

// ChildEnv makes the test binary play the new release that self-update runs (see TestMain).
const ChildEnv = "SELF_UPDATE_TEST_CHILD"

type fakeUpdater struct {
	res    selfupdate.Result
	err    error
	notice bool // whether Notice was called with the notice enabled
}

func (f *fakeUpdater) Run(context.Context, selfupdate.Options, io.Writer) (selfupdate.Result, error) {
	return f.res, f.err
}

func (f *fakeUpdater) Notice(_ context.Context, _ string, enabled func() bool, _ io.Writer) {
	f.notice = enabled()
}

// runWith runs the command line with home as the home and working directory.
func runWith(t *testing.T, home string, u updater, args ...string) (string, error) {
	t.Helper()
	for name, v := range map[string]string{
		"HOME": home, "USERPROFILE": home, "XDG_CONFIG_HOME": home, "XDG_CACHE_HOME": home, "AppData": home, "LocalAppData": home,
		"ANY_RAG_DIR": "", "ANY_RAG_CONFIG": "", "ANY_RAG_TENANT": "",
	} {
		t.Setenv(name, v)
	}
	t.Chdir(home)
	cmd := NewRootCmd(func(d *rootDeps) { d.updater = u })
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestSelfUpdateMigrates(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	upgraded := selfupdate.Result{Version: "9.9.9", Path: self, Upgraded: true}
	const hint = "installed agent skills are not updated with the program: run 'any-rag skills install' again as you did before\n"
	for name, tc := range map[string]struct {
		yaml  string
		args  []string
		res   selfupdate.Result
		child string
		out   string // expected arguments after --config, "" when nothing may run
		err   string
	}{
		"database":              {res: upgraded, out: "migrate"},
		"database of a tenant":  {res: upgraded, args: []string{"--tenant", "acme"}, out: "--tenant=acme migrate"},
		"no database of tenant": {res: upgraded, args: []string{"--tenant", "other"}},
		"no database":           {res: upgraded, args: []string{"--database-url", "file:absent.db"}},
		"remote":                {res: upgraded, yaml: "remote: {url: 'https://rag.example.com'}\n"},
		"downgrade":             {res: selfupdate.Result{Version: "0.0.1", Path: self}},
		"nothing replaced":      {},
		"migrate fails":         {res: upgraded, child: "fail", err: "updated to 9.9.9, but the database was not migrated"},
		"config does not load":  {res: upgraded, yaml: "nonsense: 1\n", err: "updated to 9.9.9, but the database was not migrated"},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			tenants := filepath.Join(home, ".local", "share", "any-rag", "tenants")
			if err := os.MkdirAll(tenants, 0o700); err != nil {
				t.Fatal(err)
			}
			cfg, db := filepath.Join(home, "cfg.yaml"), filepath.Join(home, "any-rag.db")
			for file, text := range map[string]string{
				cfg: "database: {url: 'file:" + db + "'}\n" + tc.yaml,
				db:  "", filepath.Join(tenants, "acme.db"): "",
			} {
				if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv(ChildEnv, "ok")
			if tc.child != "" {
				t.Setenv(ChildEnv, tc.child)
			}
			out, err := runWith(t, home, &fakeUpdater{res: tc.res}, append([]string{"self-update", "--config", cfg}, tc.args...)...)
			want := ""
			if tc.res.Version != "" {
				want = hint
			}
			if tc.out != "" {
				want += "child [--config=" + cfg + " " + tc.out + "]\n"
			}
			if out != want {
				t.Errorf("output %q, want %q", out, want)
			}
			if (err == nil) != (tc.err == "") || err != nil && !strings.Contains(err.Error(), tc.err) {
				t.Errorf("error %v", err)
			}
			if _, err := os.Stat(filepath.Join(tenants, "other.db")); err == nil {
				t.Error("a database was created")
			}
		})
	}
}

func TestSelfUpdateWrongFlagsAreUsageErrors(t *testing.T) {
	_, err := runWith(t, t.TempDir(), &fakeUpdater{err: fmt.Errorf("%w: x", selfupdate.ErrUsage)}, "self-update")
	if ExitCode(err) != ExitUsage {
		t.Errorf("error %v", err)
	}
}

func TestUpdateNotice(t *testing.T) {
	for args, want := range map[string]bool{
		"version": true, "config schema": true,
		"self-update": false, "completion bash": false, "__complete ver": false,
	} {
		u := &fakeUpdater{}
		if _, err := runWith(t, t.TempDir(), u, strings.Fields(args)...); err != nil || u.notice != want {
			t.Errorf("%s: notice %v (error %v), want %v", args, u.notice, err, want)
		}
	}
	t.Setenv("ANY_RAG_UPDATE__NOTICE", "false")
	u := &fakeUpdater{}
	if _, err := runWith(t, t.TempDir(), u, "version"); err != nil || u.notice {
		t.Errorf("turned off: notice %v (error %v)", u.notice, err)
	}
}
