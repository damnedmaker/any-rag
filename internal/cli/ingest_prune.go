package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"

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

// checkPaths refuses file names that are not valid UTF-8: a remote server
// stores them changed, so their documents would look like the files are gone.
func checkPaths(files []rag.IngestFile) error {
	for _, f := range files {
		if !utf8.ValidString(f.Path) {
			return usagef("--prune refused: file name %q is not valid UTF-8", f.Path)
		}
	}
	return nil
}

// fileGone reports whether nothing is at local below dir, also when a folder
// on the way became a file.
func fileGone(dir, local string) (bool, error) {
	_, err := os.Lstat(filepath.Join(dir, local))
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return true, nil
	}
	return false, err
}

// goneDoc is a document to remove, with the content hash it was listed with.
type goneDoc struct{ path, hash string }

func gonePaths(gone []goneDoc) []string {
	paths := make([]string, len(gone))
	for i, g := range gone {
		paths[i] = g.path
	}
	return paths
}

// goneDocuments lists the documents of the collection that a --prune ingest of
// this folder wrote, unchanged since, whose file is gone, and counts the other
// pruned-folder documents without a file, which are left alone. It refuses a
// folder that holds none of the files it synced into the collection before
// (that folder lost its content), or none of the paths any --prune run synced
// into it (an unrelated folder).
func goneDocuments(ctx context.Context, svc rag.Service, p rag.Principal, collection, dir, id string, files []rag.IngestFile) (gone []goneDoc, kept int, err error) {
	present := map[string]bool{}
	for _, f := range files {
		present[f.Path] = true
	}
	q := rag.MetaQuery{Internal: true, Key: folderKey, Limit: 200}
	marked, shared := 0, 0 // documents this folder marked
	all, allShared := 0, 0 // documents any --prune run marked
	for {
		page, err := svc.FindByMeta(ctx, p, q)
		if err != nil {
			return nil, 0, err
		}
		for _, d := range page.Documents {
			if d.Collection != collection {
				continue
			}
			own := strings.HasPrefix(d.InternalMeta[folderKey], id+":")
			all++
			if own {
				marked++
			}
			if present[d.Path] {
				allShared++
				if own {
					shared++
				}
				continue
			}
			local := filepath.FromSlash(d.Path)
			if d.InternalMeta[folderKey] != id+":"+d.ContentHash || !filepath.IsLocal(local) {
				kept++
				continue
			}
			// Not collected is not yet gone (a symlinked folder is not walked).
			switch missing, err := fileGone(dir, local); {
			case err != nil:
				return nil, 0, err
			case missing:
				gone = append(gone, goneDoc{d.Path, d.ContentHash})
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
		return nil, 0, fmt.Errorf("--prune refused: %s holds none of the %d files it synced into %q before (wrong or emptied folder?)", dir, marked, collection)
	}
	if all > 0 && allShared == 0 {
		return nil, 0, fmt.Errorf("--prune refused: %s holds none of the %d files --prune synced into %q before (wrong folder?)", dir, all, collection)
	}
	return gone, kept, nil
}

// removeDocuments deletes the listed documents and returns the paths it
// deleted. The list is older than the ingest, so each document is read again
// just before its delete and skipped with a warning when its marker or content
// changed or its file is back. It stops at the first failure; running the same
// ingest again removes the rest.
func removeDocuments(ctx context.Context, svc rag.Service, p rag.Principal, collection, dir, id string, gone []goneDoc, warn io.Writer) ([]string, error) {
	var removed []string
	for _, g := range gone {
		ref := rag.DocRef{Collection: collection, Path: g.path}
		var missing bool
		d, err := svc.GetDocument(ctx, p, ref, rag.GetOptions{})
		if err == nil && d.Deleted {
			continue
		}
		if err == nil {
			missing, err = fileGone(dir, filepath.FromSlash(g.path))
		}
		if err == nil {
			if !missing || d.ContentHash != g.hash || d.InternalMeta[folderKey] != id+":"+g.hash {
				_, _ = fmt.Fprintf(warn, "warning: %s/%s is kept: it or its file changed during this run\n", collection, g.path)
				continue
			}
			err = svc.DeleteDocument(ctx, p, ref)
		}
		if errors.Is(err, rag.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("removed %d of %d documents, then %s/%s: %w", len(removed), len(gone), collection, g.path, err)
		}
		removed = append(removed, g.path)
	}
	return removed, nil
}
