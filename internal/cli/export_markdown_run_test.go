package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportMarkdownWritesLiveDocumentsIntoAnEmptyFolder(t *testing.T) {
	home := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		out, err := metaRun(t, home, args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	src := t.TempDir()
	const body = "---\ntags: [x]\n---\n# A\n\nalpha\n"
	for name, content := range map[string]string{"sub/a.md": body, "gone.md": "# Gone\n"} {
		f := filepath.Join(src, name)
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run("collections", "create", "docs", "--embedder", "e")
	run("ingest", src, "--collection", "docs")
	run("delete", "docs/gone.md")

	dir := filepath.Join(t.TempDir(), "out")
	run("export", "--markdown", dir)
	got, err := os.ReadFile(filepath.Join(dir, "docs", "sub", "a.md"))
	if err != nil || string(got) != body {
		t.Fatalf("exported %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs", "gone.md")); !os.IsNotExist(err) {
		t.Errorf("deleted document exported: %v", err)
	}
	if out, err := metaRun(t, home, "export", "--markdown", dir); err == nil || !strings.Contains(err.Error(), "not empty") {
		t.Errorf("export into a used folder: %v\n%s", err, out)
	}
}

func TestExportMarkdownWritesACollectionNamedTwiceOnce(t *testing.T) {
	home := t.TempDir()
	f := filepath.Join(t.TempDir(), "a.md")
	if err := os.WriteFile(f, []byte("# A\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"collections", "create", "docs", "--embedder", "e"},
		{"ingest", f, "--collection", "docs"},
		{"export", "--markdown", filepath.Join(t.TempDir(), "out"), "--collection", "docs", "--collection", "docs"},
	} {
		if out, err := metaRun(t, home, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
}

func TestExportMarkdownThatFailsBeforeWritingLeavesNoNewFolder(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "new", "out")
	if out, err := metaRun(t, t.TempDir(), "export", "--markdown", dir, "--collection", "nope"); err == nil {
		t.Fatalf("unknown collection exported:\n%s", out)
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
		t.Errorf("left behind: %v, %v", entries, err)
	}
}
