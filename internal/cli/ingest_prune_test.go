package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// pruneEnv is a "docs" collection and a folder of one file per name, synced
// into it with --prune.
type pruneEnv struct {
	t         *testing.T
	home, dir string
}

func newPruneEnv(t *testing.T, names ...string) pruneEnv {
	t.Helper()
	e := pruneEnv{t: t, home: t.TempDir(), dir: t.TempDir()}
	for _, n := range names {
		e.write(e.dir, n, "# "+n+"\n")
	}
	e.run("collections", "create", "docs", "--embedder", "e")
	e.run("ingest", e.dir, "--collection", "docs", "--prune")
	return e
}

func (e pruneEnv) run(args ...string) string {
	e.t.Helper()
	out, err := metaRun(e.t, e.home, args...)
	if err != nil {
		e.t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return out
}

func (e pruneEnv) prune(extra ...string) string {
	e.t.Helper()
	return e.run(append([]string{"ingest", e.dir, "--collection", "docs", "--prune"}, extra...)...)
}

func (e pruneEnv) write(dir, name, body string) {
	e.t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		e.t.Fatal(err)
	}
}

func (e pruneEnv) remove(name string) {
	e.t.Helper()
	if err := os.RemoveAll(filepath.Join(e.dir, name)); err != nil {
		e.t.Fatal(err)
	}
}

func (e pruneEnv) wantDocs(want bool, names ...string) {
	e.t.Helper()
	for _, n := range names {
		out, err := metaRun(e.t, e.home, "get", "docs/"+n)
		if live := err == nil && !strings.Contains(out, "status: deleted"); live != want {
			e.t.Errorf("%s: live = %v, want %v (%v)\n%s", n, live, want, err, out)
		}
	}
}

func TestIngestPruneRemovesOnlyUnchangedDocumentsOfTheFolder(t *testing.T) {
	e := newPruneEnv(t, "keep.md", "gone.md", "edited.md")
	manual, other := t.TempDir(), t.TempDir()
	e.write(manual, "manual.md", "# By hand\n")
	e.run("ingest", manual, "--collection", "docs")
	e.write(other, "edited.md", "# Rewritten elsewhere\n")
	e.run("ingest", other, "--collection", "docs")
	e.remove("gone.md")
	e.remove("edited.md")

	if out := e.prune(); !strings.Contains(out, "removed docs/gone.md\n") || strings.Count(out, "removed") != 1 {
		t.Errorf("prune:\n%s", out)
	}
	e.wantDocs(false, "gone.md")
	e.wantDocs(true, "manual.md", "keep.md", "edited.md")
}

func TestIngestWithoutPruneRemovesNothing(t *testing.T) {
	e := newPruneEnv(t, "keep.md", "gone.md")
	e.remove("gone.md")
	e.run("ingest", e.dir, "--collection", "docs")
	e.wantDocs(true, "gone.md")
}

func TestIngestPruneDryRun(t *testing.T) {
	e := newPruneEnv(t, "keep.md", "gone.md")
	for _, tc := range []struct{ format, want string }{{"text", "nothing to remove\n"}, {"json", `"would_remove": []`}} {
		if out := e.prune("--dry-run", "-o", tc.format); !strings.Contains(out, tc.want) {
			t.Errorf("empty %s dry run, want %q:\n%s", tc.format, tc.want, out)
		}
	}
	e.remove("gone.md")
	if out := e.prune("--dry-run"); out != "would remove docs/gone.md\n" {
		t.Errorf("dry run:\n%s", out)
	}
	e.wantDocs(true, "gone.md")
}

func TestIngestPruneRemovesBelowAFolderThatBecameAFile(t *testing.T) {
	e := newPruneEnv(t, "keep.md", "sub/gone.md")
	e.remove("sub")
	e.write(e.dir, "sub", "now a file")
	e.prune()
	e.wantDocs(false, "sub/gone.md")
}

func TestIngestPruneRefuses(t *testing.T) {
	e := newPruneEnv(t, "keep.md")
	empty := t.TempDir()
	for folder, want := range map[string]string{empty: "no markdown files", filepath.Join(e.dir, "keep.md"): "not a folder"} {
		if out, err := metaRun(t, e.home, "ingest", folder, "--collection", "docs", "--prune"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q\n%s", folder, err, want, out)
		}
	}
	// The folder lost what it synced, only a stranger is there now.
	e.remove("keep.md")
	e.write(e.dir, "stranger.md", "# Stranger\n")
	if out, err := metaRun(t, e.home, "ingest", e.dir, "--collection", "docs", "--prune"); err == nil || !strings.Contains(err.Error(), "none of the 1 files") {
		t.Errorf("lost content: %v\n%s", err, out)
	}
	e.wantDocs(true, "keep.md")
	e.wantDocs(false, "stranger.md")
}

func TestIngestPruneRefusesAnUnrelatedFolder(t *testing.T) {
	e := newPruneEnv(t, "keep.md", "gone.md")
	other := t.TempDir()
	e.write(other, "theirs.md", "# Theirs\n")
	for _, extra := range [][]string{nil, {"--dry-run"}} {
		args := append([]string{"ingest", other, "--collection", "docs", "--prune"}, extra...)
		if out, err := metaRun(t, e.home, args...); err == nil || !strings.Contains(err.Error(), "none of the 2 files") {
			t.Errorf("%v: %v\n%s", extra, err, out)
		}
	}
	e.wantDocs(false, "theirs.md")
	e.wantDocs(true, "keep.md", "gone.md")
}

// One shared path makes a folder count as the synced one: it takes that
// document over and still removes nothing of the other folder's.
func TestIngestPruneFromAFolderSharingAPathRemovesNothing(t *testing.T) {
	e := newPruneEnv(t, "keep.md", "gone.md")
	other := t.TempDir()
	e.write(other, "keep.md", "# Unrelated\n")
	if out := e.run("ingest", other, "--collection", "docs", "--prune"); strings.Contains(out, "removed") {
		t.Errorf("prune:\n%s", out)
	}
	e.wantDocs(true, "keep.md", "gone.md")
}

func TestIngestPruneRefusesAFileNameThatIsNotUTF8(t *testing.T) {
	e := newPruneEnv(t, "keep.md")
	_ = os.WriteFile(filepath.Join(e.dir, "bad\xff.md"), []byte("# Bad\n"), 0o600)
	entries, err := os.ReadDir(e.dir)
	if err != nil {
		t.Fatal(err)
	}
	stored := false
	for _, f := range entries {
		stored = stored || !utf8.ValidString(f.Name())
	}
	if !stored {
		t.Skip("this file system keeps only Unicode file names")
	}
	if out, err := metaRun(t, e.home, "ingest", e.dir, "--collection", "docs", "--prune"); err == nil || !strings.Contains(err.Error(), "not valid UTF-8") {
		t.Errorf("%v\n%s", err, out)
	}
}
