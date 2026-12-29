package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIngestPruneRemovesOnlyWhatTheFolderSynced(t *testing.T) {
	home := t.TempDir()
	try := func(args ...string) (string, error) { return metaRun(t, home, args...) }
	run := func(args ...string) string {
		t.Helper()
		out, err := try(args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	write := func(dir, name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	remove := func(path string) {
		t.Helper()
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	wantDocs := func(want bool, names ...string) {
		t.Helper()
		for _, n := range names {
			out, err := try("get", "docs/"+n)
			if live := err == nil && !strings.Contains(out, "status: deleted"); live != want {
				t.Errorf("%s: live = %v, want %v (%v)\n%s", n, live, want, err, out)
			}
		}
	}
	dir := t.TempDir()
	for _, n := range []string{"keep.md", "gone.md", "edited.md"} {
		write(dir, n, "# "+n+"\n")
	}
	manual := t.TempDir()
	write(manual, "manual.md", "# By hand\n")
	run("collections", "create", "docs", "--embedder", "e")
	run("ingest", manual, "--collection", "docs")
	run("ingest", dir, "--collection", "docs", "--prune")
	wantDocs(true, "manual.md", "keep.md", "gone.md", "edited.md")

	// Someone else rewrites a synced document; then both files go.
	other := t.TempDir()
	write(other, "edited.md", "# Rewritten elsewhere\n")
	run("ingest", other, "--collection", "docs")
	remove(filepath.Join(dir, "gone.md"))
	remove(filepath.Join(dir, "edited.md"))

	run("ingest", dir, "--collection", "docs")
	wantDocs(true, "gone.md", "edited.md")

	out := run("ingest", dir, "--collection", "docs", "--prune", "--dry-run")
	if !strings.Contains(out, "would remove docs/gone.md\n") || strings.Count(out, "would remove") != 1 {
		t.Errorf("dry run:\n%s", out)
	}
	wantDocs(true, "gone.md", "edited.md")

	empty, wrong := t.TempDir(), t.TempDir()
	write(wrong, "stranger.md", "# Stranger\n")
	for folder, want := range map[string]string{empty: "no markdown files", wrong: "wrong folder", filepath.Join(dir, "keep.md"): "not a folder"} {
		if out, err := try("ingest", folder, "--collection", "docs", "--prune"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q\n%s", folder, err, want, out)
		}
	}
	wantDocs(false, "stranger.md")

	out = run("ingest", dir, "--collection", "docs", "--prune")
	if !strings.Contains(out, "removed docs/gone.md\n") || strings.Count(out, "removed") != 1 {
		t.Errorf("prune:\n%s", out)
	}
	wantDocs(false, "gone.md")
	wantDocs(true, "manual.md", "keep.md", "edited.md")
}
