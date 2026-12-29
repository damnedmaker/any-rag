package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"

	"github.com/szymonrychu/any-rag/internal/rag"
)

// folderKey is the internal_meta key "ingest --prune" sets on the documents it
// ingests: "<folder>:<content>", the hashes of the host and folder path and of
// the content it wrote. Only a document carrying both as they are now is ever
// removed by it.
const folderKey = "any-rag.folder"

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// pruneFolder checks that args is one folder to prune from and returns it with
// symlinks resolved and its id, which differs per host and per path.
func pruneFolder(args []string) (dir, id string, err error) {
	if len(args) != 1 {
		return "", "", usagef("--prune takes exactly one folder")
	}
	if fi, err := os.Stat(args[0]); err != nil || !fi.IsDir() {
		return "", "", usagef("--prune: %s is not a folder", args[0])
	}
	if dir, err = filepath.EvalSymlinks(args[0]); err != nil {
		return "", "", err
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return "", "", err
	}
	host, err := os.Hostname()
	if err != nil {
		return "", "", err
	}
	return dir, sum(host + "\x00" + dir)[:32], nil
}

// markFiles sets folderKey on every file, keeping its other internal_meta.
func markFiles(files []rag.IngestFile, id string) {
	for i := range files {
		m := maps.Clone(files[i].InternalMeta)
		if m == nil {
			m = map[string]string{}
		}
		m[folderKey] = id + ":" + sum(rag.NormalizeMarkdown(string(files[i].Content)))
		files[i].InternalMeta = m
	}
}

// goneDocuments lists the documents of the collection that a --prune ingest of
// this folder wrote, unchanged since, whose file is gone, and counts the other
// pruned-folder documents without a file, which are left alone. It refuses a
// folder that holds none of the files ever synced into the collection: that is
// the wrong folder, or one that lost its content.
func goneDocuments(ctx context.Context, svc rag.Service, p rag.Principal, collection, dir, id string, files []rag.IngestFile) (gone []string, kept int, err error) {
	present := map[string]bool{}
	for _, f := range files {
		present[f.Path] = true
	}
	q := rag.MetaQuery{Internal: true, Key: folderKey, Limit: 200}
	marked, shared := 0, 0
	for {
		page, err := svc.FindByMeta(ctx, p, q)
		if err != nil {
			return nil, 0, err
		}
		for _, d := range page.Documents {
			if d.Collection != collection {
				continue
			}
			marked++
			if present[d.Path] {
				shared++
				continue
			}
			local := filepath.FromSlash(d.Path)
			if d.InternalMeta[folderKey] != id+":"+d.ContentHash || !filepath.IsLocal(local) {
				kept++
				continue
			}
			// Not collected is not yet gone (a symlinked folder is not walked).
			switch _, err := os.Lstat(filepath.Join(dir, local)); {
			case errors.Is(err, fs.ErrNotExist):
				gone = append(gone, d.Path)
			case err != nil:
				return nil, 0, err
			default:
				kept++
			}
		}
		if page.NextCursor == "" {
			break
		}
		q.Cursor = page.NextCursor
	}
	if marked > 0 && shared == 0 {
		return nil, 0, fmt.Errorf("--prune refused: %s holds none of the %d files synced into %q before (wrong folder?)", dir, marked, collection)
	}
	return gone, kept, nil
}

// removeDocuments deletes the paths and stops at the first failure; running the
// same ingest again removes the rest.
func removeDocuments(ctx context.Context, svc rag.Service, p rag.Principal, collection string, paths []string) error {
	for i, path := range paths {
		err := svc.DeleteDocument(ctx, p, rag.DocRef{Collection: collection, Path: path})
		if err != nil && !errors.Is(err, rag.ErrNotFound) {
			return fmt.Errorf("removed %d of %d documents, then %s/%s: %w", i, len(paths), collection, path, err)
		}
	}
	return nil
}
