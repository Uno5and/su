package fonts

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManagerDownloadCacheAndSHA256(t *testing.T) {
	payload := []byte("fake-font-data-for-testing")
	sum := sha256.Sum256(payload)
	digest := hex.EncodeToString(sum[:])

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok.ttf":
			_, _ = w.Write(payload)
		case "/bad.ttf":
			_, _ = w.Write([]byte("corrupted"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	cacheDir := t.TempDir()
	var registered []string
	opts := []FontOption{
		{ID: "system", Name: "系统默认"},
		{ID: "ok", Name: "OK Font", Family: "OK Sans", RemoteURL: srv.URL + "/ok.ttf", FileExt: ".ttf", SHA256: digest},
		{ID: "bad", Name: "Bad Font", Family: "Bad Sans", RemoteURL: srv.URL + "/bad.ttf", FileExt: ".ttf", SHA256: digest},
	}

	mgr := NewManager(opts, cacheDir)
	mgr.register = func(data []byte, family string) error {
		registered = append(registered, family)
		return nil
	}

	done := make(chan error, 1)
	mgr.EnsureLoaded("ok", nil, func(_ FontOption, err error) {
		done <- err
	})
	if err := <-done; err != nil {
		t.Fatalf("expected success download, got: %v", err)
	}
	if got := mgr.ActiveFontFamily("ok"); got != "OK Sans" {
		t.Fatalf("ActiveFontFamily(ok) = %q, want OK Sans", got)
	}
	if _, err := os.Stat(filepath.Join(cacheDir, "ok.ttf")); err != nil {
		t.Fatalf("expected cached file ok.ttf: %v", err)
	}

	// Verify fresh manager picks up disk cache without hitting network.
	mgr2 := NewManager(opts, cacheDir)
	mgr2.register = func(data []byte, family string) error { return nil }
	if got := mgr2.ActiveFontFamily("ok"); got != "OK Sans" {
		t.Fatalf("cache hit failed: got %q", got)
	}

	// Verify SHA-256 mismatch rejects bad font.
	badDone := make(chan error, 1)
	mgr.EnsureLoaded("bad", nil, func(_ FontOption, err error) {
		badDone <- err
	})
	err := <-badDone
	if err == nil || !strings.Contains(err.Error(), "sha256 mismatch") {
		t.Fatalf("expected sha256 mismatch error, got: %v", err)
	}
	if got := mgr.ActiveFontFamily("bad"); got != "" {
		t.Fatalf("bad font should not be registered, got %q", got)
	}
}
