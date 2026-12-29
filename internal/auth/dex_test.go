package auth_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/szymonrychu/any-rag/internal/auth"
	"github.com/szymonrychu/any-rag/internal/config"
	"github.com/szymonrychu/any-rag/internal/engine"
	"github.com/szymonrychu/any-rag/internal/login"
	"github.com/szymonrychu/any-rag/internal/rag"
)

// TestDexLogin signs in through a running Dex (testdata/dex.yaml, started by
// scripts/dex-test.sh), whose tokens carry no typ claim.
func TestDexLogin(t *testing.T) {
	issuer := os.Getenv("ANY_RAG_TEST_DEX_ISSUER")
	if issuer == "" {
		t.Skip("ANY_RAG_TEST_DEX_ISSUER is not set; mise run test:dex")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	// The test Dex approves at once, so fetching the URL is the whole sign-in.
	open := func(u string) error {
		go func() {
			resp, err := http.Get(u)
			if err != nil {
				t.Error("sign-in request failed") // err names the URL with its parameters
				cancel()
				return
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusOK {
				t.Errorf("sign-in ended with %s", resp.Status)
				cancel()
			}
		}()
		return nil
	}
	// Dex puts groups in a token only when the groups scope is asked for.
	e, err := login.Browser(ctx, login.Params{Issuer: issuer, ClientID: "any-rag", ExtraScopes: []string{"groups"}}, io.Discard, open)
	if err != nil {
		t.Fatal(err)
	}

	// "authors" is the group of the user of Dex's mockCallback connector.
	cfg := config.Default()
	cfg.Database.URL = "file:" + filepath.Join(t.TempDir(), "any-rag.db")
	cfg.Tenancy.Tenants = []config.TenantConfig{{Name: "team", Groups: []string{"authors"}}}
	eng, err := engine.New(ctx, &cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = eng.Close() }()

	for _, check := range []string{config.TokenTypeBearer, config.TokenTypeNone} {
		a := config.Auth{OIDC: config.OIDC{Issuer: issuer, Audience: "any-rag", TokenTypeCheck: check}, Claims: cfg.Auth.Claims}
		v, err := auth.New(ctx, a, cfg.Tenancy, eng.Resolve)
		if err != nil {
			t.Fatal(err)
		}
		r, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://example.com/", nil)
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Authorization", "Bearer "+e.AccessToken)
		p, err := v.Authenticate(r)
		if check == config.TokenTypeNone {
			if err != nil || p.TenantID != "team" {
				t.Fatalf("%s: tenant = %q, %v", check, p.TenantID, err)
			}
			if _, err := eng.ListCollections(ctx, p); err != nil {
				t.Fatalf("%s: list collections: %v", check, err)
			}
			continue
		}
		var ue rag.Unauthenticated
		if !errors.As(err, &ue) || ue.Reason != "not an access token" {
			t.Fatalf("%s: err = %v, want the token type refused", check, err)
		}
	}
}
