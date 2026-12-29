package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExportedDocumentPathsStayInsideTheTargetFolder(t *testing.T) {
	outside := t.TempDir()
	dir := filepath.Join(outside, "export")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	// A symlink that appears in the folder and points out of it.
	if err := os.Symlink(outside, filepath.Join(dir, "linked")); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	for _, c := range []struct{ collection, path string }{
		{"docs", "../../escaped.md"},
		{"docs", "a/../../../escaped.md"},
		{"docs", filepath.ToSlash(filepath.Join(outside, "escaped.md"))},
		{"docs", "."},
		{"docs", ""},
		{"..", "escaped.md"},
		{"a/b", "escaped.md"},
		{"linked", "escaped.md"},
	} {
		if err := writeDocumentFile(root, c.collection, c.path, "x"); err == nil {
			t.Errorf("%q %q was written", c.collection, c.path)
		}
	}
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("written outside the target folder: %v", entries)
	}
}
