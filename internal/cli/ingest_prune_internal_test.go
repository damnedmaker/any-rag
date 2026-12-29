package cli

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/szymonrychu/any-rag/internal/rag"
)

// oneDoc is a service holding one document, as it is at the time of the delete.
type oneDoc struct {
	rag.Service
	doc     rag.Document
	deleted bool
}

func (s *oneDoc) GetDocument(context.Context, rag.Principal, rag.DocRef, rag.GetOptions) (rag.Document, error) {
	return s.doc, nil
}

func (s *oneDoc) DeleteDocument(context.Context, rag.Principal, rag.DocRef) error {
	s.deleted = true
	return nil
}

func TestPruneRechecksEachDocumentBeforeDeleting(t *testing.T) {
	for name, tc := range map[string]struct {
		marker, hash string
		fileBack     bool
		want         []string
	}{
		"nothing changed":       {marker: "id:h", hash: "h", want: []string{"a.md"}},
		"marked by another":     {marker: "other:h", hash: "h"},
		"marker removed":        {hash: "h"},
		"content changed":       {marker: "id:h", hash: "new"},
		"written and re-marked": {marker: "id:new", hash: "new"},
		"file is back":          {marker: "id:h", hash: "h", fileBack: true},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.fileBack {
				if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("back"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			svc := &oneDoc{doc: rag.Document{ContentHash: tc.hash, InternalMeta: map[string]string{folderKey: tc.marker}}}
			got, err := removeDocuments(context.Background(), svc, rag.Principal{}, "docs", dir, "id", []goneDoc{{"a.md", "h"}}, io.Discard)
			if err != nil || !slices.Equal(got, tc.want) || svc.deleted != (tc.want != nil) {
				t.Errorf("removed %v (deleted %v), %v; want %v", got, svc.deleted, err, tc.want)
			}
		})
	}
}
