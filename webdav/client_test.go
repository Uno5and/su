package webdav

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestClient_NoDoubleEscape(t *testing.T) {
	type recordedReq struct {
		method      string
		escapedPath string
		path        string
	}

	var mu sync.Mutex
	var reqs []recordedReq

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reqs = append(reqs, recordedReq{
			method:      r.Method,
			escapedPath: r.URL.EscapedPath(),
			path:        r.URL.Path,
		})
		mu.Unlock()
		switch r.Method {
		case "MKCOL":
			w.WriteHeader(http.StatusCreated)
		case http.MethodPut:
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	c, err := New(srv.URL+"/dav/Koofr", "Poro 同步", "user@example.com", "app-pass")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	ctx := context.Background()
	if err := c.EnsureDir(ctx, "packs"); err != nil {
		t.Fatalf("EnsureDir failed: %v", err)
	}
	if err := c.Put(ctx, "application/octet-stream", []byte("payload"), "packs", "demo pack.poro"); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if len(reqs) != 3 {
		t.Fatalf("expected 3 requests (2 MKCOL + 1 PUT), got %d: %+v", len(reqs), reqs)
	}

	for _, rq := range reqs {
		if strings.Contains(rq.escapedPath, "%25") {
			t.Errorf("double-escaped path detected for %s: %s", rq.method, rq.escapedPath)
		}
	}

	if reqs[0].method != "MKCOL" || reqs[0].path != "/dav/Koofr/Poro 同步" {
		t.Errorf("unexpected first request: %+v", reqs[0])
	}
	if reqs[1].method != "MKCOL" || reqs[1].path != "/dav/Koofr/Poro 同步/packs" {
		t.Errorf("unexpected second request: %+v", reqs[1])
	}
	if reqs[2].method != http.MethodPut || reqs[2].path != "/dav/Koofr/Poro 同步/packs/demo pack.poro" {
		t.Errorf("unexpected third request: %+v", reqs[2])
	}
}

func TestClient_KoofrEnsureDirAndList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "MKCOL":
			w.WriteHeader(http.StatusMethodNotAllowed)
		case "PROPFIND":
			w.Header().Set("Content-Type", "application/xml; charset=utf-8")
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>
<d:multistatus xmlns:d="DAV:">
  <d:response>
    <d:href>/dav/Koofr/Poro%20%E5%90%8C%E6%AD%A5/packs/</d:href>
    <d:propstat>
      <d:prop><d:resourcetype><d:collection/></d:resourcetype></d:prop>
      <d:status>HTTP/1.1 200 OK</d:status>
    </d:propstat>
  </d:response>
  <d:response>
    <d:href>/dav/Koofr/Poro%20%E5%90%8C%E6%AD%A5/packs/demo%20pack.poro</d:href>
    <d:propstat>
      <d:prop><d:resourcetype/></d:prop>
      <d:status>HTTP/1.1 200 OK</d:status>
    </d:propstat>
  </d:response>
  <d:response>
    <d:href>/dav/Koofr/Poro%20%E5%90%8C%E6%AD%A5/packs/%E4%B8%AD%E6%96%87%E7%9B%AE%E5%BD%95/</d:href>
    <d:propstat>
      <d:prop><d:resourcetype><d:collection/></d:resourcetype></d:prop>
      <d:status>HTTP/1.1 200 OK</d:status>
    </d:propstat>
  </d:response>
</d:multistatus>`))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	c, err := New(srv.URL+"/dav/Koofr", "Poro 同步", "user@example.com", "app-pass")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	ctx := context.Background()
	if err := c.TestConnection(ctx, "packs"); err != nil {
		t.Fatalf("TestConnection failed: %v", err)
	}

	entries, err := c.List(ctx, "packs")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d: %+v", len(entries), entries)
	}
	if entries[0].Name != "demo pack.poro" || entries[0].IsDir {
		t.Errorf("unexpected entry[0]: %+v", entries[0])
	}
	if entries[1].Name != "中文目录" || !entries[1].IsDir {
		t.Errorf("unexpected entry[1]: %+v", entries[1])
	}
}

func TestClient_NewSentinelErrorsAndTimeout(t *testing.T) {
	if _, err := New("", "Sync", "", ""); !errors.Is(err, ErrEmptyURL) {
		t.Fatalf("empty url err = %v, want ErrEmptyURL", err)
	}
	if _, err := New("ftp://example.com", "Sync", "", ""); !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("invalid url err = %v, want ErrInvalidURL", err)
	}
	if _, err := New("https://example.com", "../escape", "", ""); !errors.Is(err, ErrInvalidDir) {
		t.Fatalf("invalid dir err = %v, want ErrInvalidDir", err)
	}
	c, err := New("https://example.com", "Sync", "", "")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	c.WithTimeout(15 * time.Second)
	if c.http.Timeout != 15*time.Second {
		t.Fatalf("timeout = %v, want 15s", c.http.Timeout)
	}
}

func TestClient_ListMetadataStatDeleteAndGetReader(t *testing.T) {
	const modTimeStr = "Wed, 21 Oct 2015 07:28:00 GMT"
	var deletedPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PROPFIND":
			w.Header().Set("Content-Type", "application/xml; charset=utf-8")
			if r.Header.Get("Depth") == "0" {
				if strings.HasSuffix(r.URL.Path, "missing.txt") {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.WriteHeader(http.StatusMultiStatus)
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>
<d:multistatus xmlns:d="DAV:">
  <d:response>
    <d:href>/dav/Sync/hello.txt</d:href>
    <d:propstat>
      <d:prop>
        <d:resourcetype/>
        <d:getcontentlength>12</d:getcontentlength>
        <d:getlastmodified>` + modTimeStr + `</d:getlastmodified>
      </d:prop>
      <d:status>HTTP/1.1 200 OK</d:status>
    </d:propstat>
  </d:response>
</d:multistatus>`))
				return
			}
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>
<d:multistatus xmlns:d="DAV:">
  <d:response>
    <d:href>/dav/Sync/</d:href>
    <d:propstat>
      <d:prop><d:resourcetype><d:collection/></d:resourcetype></d:prop>
      <d:status>HTTP/1.1 200 OK</d:status>
    </d:propstat>
  </d:response>
  <d:response>
    <d:href>/dav/Sync/hello.txt</d:href>
    <d:propstat>
      <d:prop>
        <d:resourcetype/>
        <d:getcontentlength>12</d:getcontentlength>
        <d:getlastmodified>` + modTimeStr + `</d:getlastmodified>
      </d:prop>
      <d:status>HTTP/1.1 200 OK</d:status>
    </d:propstat>
  </d:response>
</d:multistatus>`))
		case http.MethodGet:
			if strings.HasSuffix(r.URL.Path, "missing.txt") {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("hello stream"))
		case http.MethodDelete:
			deletedPath = r.URL.Path
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	c, err := New(srv.URL+"/dav", "Sync", "", "")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	ctx := context.Background()

	entries, err := c.List(ctx)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	wantTime, _ := time.Parse(http.TimeFormat, modTimeStr)
	if len(entries) != 1 || entries[0].Name != "hello.txt" || entries[0].Size != 12 || !entries[0].ModTime.Equal(wantTime) {
		t.Fatalf("List metadata mismatch: %+v", entries)
	}

	st, exists, err := c.Stat(ctx, "hello.txt")
	if err != nil || !exists || st.Name != "hello.txt" || st.Size != 12 || !st.ModTime.Equal(wantTime) {
		t.Fatalf("Stat(hello.txt) = (%+v, %v, %v)", st, exists, err)
	}
	if _, exists, err := c.Stat(ctx, "missing.txt"); err != nil || exists {
		t.Fatalf("Stat(missing.txt) = (exists=%v, err=%v), want (false, nil)", exists, err)
	}

	rc, length, err := c.GetReader(ctx, "hello.txt")
	if err != nil {
		t.Fatalf("GetReader failed: %v", err)
	}
	body, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil || string(body) != "hello stream" || length != int64(len("hello stream")) {
		t.Fatalf("GetReader body=%q len=%d err=%v", string(body), length, err)
	}
	if _, _, err := c.GetReader(ctx, "missing.txt"); err == nil {
		t.Fatal("GetReader(missing.txt) expected error")
	}

	if err := c.Delete(ctx, "hello.txt"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if deletedPath != "/dav/Sync/hello.txt" {
		t.Fatalf("deletedPath = %q, want /dav/Sync/hello.txt", deletedPath)
	}
}
