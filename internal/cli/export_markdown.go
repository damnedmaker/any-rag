package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/damnedmaker/any-rag/internal/rag"
	"github.com/damnedmaker/any-rag/internal/sync"
)

// exportMarkdown writes every readable live document of the collections (all
// when none is named) to dir/<collection>/<path> and returns how many. dir must
// be empty or new, so nothing of the user's is overwritten. All writes go
// through os.Root, which refuses to leave dir, also through a symlink. A
// document that cannot be written is reported at the end; the rest are written.
// Folders it created stay only when something is in them.
func exportMarkdown(ctx context.Context, svc rag.Service, p rag.Principal, dir string, collections []string) (n int, err error) {
	var created []string // dir and its missing parents, deepest first
	for d := filepath.Clean(dir); ; d = filepath.Dir(d) {
		if _, err := os.Lstat(d); !errors.Is(err, fs.ErrNotExist) {
			break
		}
		created = append(created, d)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return 0, err
	}
	defer func() {
		if err == nil || n > 0 {
			return
		}
		for _, d := range created {
			if os.Remove(d) != nil { // not empty
				return
			}
		}
	}()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	if len(entries) > 0 {
		return 0, usagef("--markdown: %s is not empty", dir)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	if len(collections) == 0 {
		all, err := svc.ListCollections(ctx, p)
		if err != nil {
			return 0, err
		}
		for _, c := range all {
			collections = append(collections, c.Name)
		}
	}
	// A collection named twice is written once.
	collections = slices.Clone(collections)
	slices.Sort(collections)
	var skipped []error
	for _, col := range slices.Compact(collections) {
		recs, err := svc.Changes(ctx, p, rag.ChangesRequest{Collection: col})
		if err != nil {
			return n, err
		}
		err = func() error {
			dec := sync.NewDecoder(recs)
			for {
				r, err := dec.Next()
				if errors.Is(err, io.EOF) {
					return nil
				}
				if err != nil {
					return err
				}
				if r.Type != sync.TypeDocument {
					continue
				}
				if err := writeDocumentFile(root, col, r.Path, r.Content); err != nil {
					skipped = append(skipped, fmt.Errorf("%q: %w", col+"/"+r.Path, err))
					continue
				}
				n++
			}
		}()
		if err = errors.Join(err, recs.Close()); err != nil {
			return n, err
		}
	}
	if len(skipped) > 0 {
		return n, fmt.Errorf("exported %d documents, not exported %d:\n%w", n, len(skipped), errors.Join(skipped...))
	}
	return n, nil
}

// writeDocumentFile creates <collection>/<docPath> under root. Collection names
// and document paths are stored data: only clean relative ones are written, and
// an existing file (two paths differing in case on some systems) is kept.
func writeDocumentFile(root *os.Root, collection, docPath, content string) (err error) {
	if strings.ContainsAny(collection, `/\`) || !cleanRelative(collection) || !cleanRelative(docPath) {
		return errors.New("not a safe file path")
	}
	name := filepath.FromSlash(collection + "/" + docPath)
	if err := root.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		return err
	}
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	_, err = f.WriteString(content)
	return err
}

// cleanRelative reports whether p is a slash path naming a file below the
// folder it is relative to, without ".", ".." or empty elements.
func cleanRelative(p string) bool {
	return p != "." && path.Clean(p) == p && filepath.IsLocal(filepath.FromSlash(p))
}
