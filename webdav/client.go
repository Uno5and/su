package webdav

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Sentinel errors returned by New for caller-side error matching / localization.
var (
	ErrEmptyURL   = errors.New("empty WebDAV URL")
	ErrInvalidURL = errors.New("invalid WebDAV URL")
	ErrInvalidDir = errors.New("invalid remote directory")
)

// Entry represents a single file or directory returned by PROPFIND.
type Entry struct {
	Name    string
	IsDir   bool
	Size    int64
	ModTime time.Time
}

// Client is a lightweight pure-Go WebDAV client compatible with Nutstore, Alist,
// Nextcloud, and standard WebDAV servers.
type Client struct {
	base      *url.URL
	directory string
	user      string
	pass      string
	http      *http.Client
}

// New validates connection parameters and creates a Client scoped to dir.
func New(rawURL, dir, user, pass string) (*Client, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil, fmt.Errorf("请先填写 WebDAV 地址: %w", ErrEmptyURL)
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("WebDAV 地址格式无效（需以 https:// 或 http:// 开头）: %w", ErrInvalidURL)
	}
	dir = strings.Trim(strings.TrimSpace(dir), "/")
	if dir == "" {
		dir = "Sync"
	}
	for _, part := range strings.Split(dir, "/") {
		if part == "" || part == "." || part == ".." || strings.ContainsAny(part, "\\\x00") {
			return nil, fmt.Errorf("远程目录名称无效: %w", ErrInvalidDir)
		}
	}
	return &Client{
		base:      u,
		directory: dir,
		user:      strings.TrimSpace(user),
		pass:      pass,
		http:      &http.Client{Timeout: 60 * time.Second},
	}, nil
}

// WithTimeout configures the HTTP client timeout when d > 0 and returns c for chaining.
func (c *Client) WithTimeout(d time.Duration) *Client {
	if d > 0 {
		c.http.Timeout = d
	}
	return c
}

func (c *Client) buildURL(parts ...string) *url.URL {
	dirParts := strings.Split(c.directory, "/")
	elems := make([]string, 0, len(dirParts)+len(parts))
	for _, p := range dirParts {
		if p != "" {
			elems = append(elems, p)
		}
	}
	for _, p := range parts {
		if p != "" {
			elems = append(elems, p)
		}
	}
	return c.base.JoinPath(elems...)
}

func (c *Client) newRequest(ctx context.Context, method string, uri *url.URL, headers http.Header, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, uri.String(), body)
	if err != nil {
		return nil, err
	}
	for k, vals := range headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	if c.user != "" || c.pass != "" {
		req.SetBasicAuth(c.user, c.pass)
	}
	return req, nil
}

func (c *Client) do(ctx context.Context, method string, uri *url.URL, headers http.Header, body io.Reader) ([]byte, int, error) {
	req, err := c.newRequest(ctx, method, uri, headers, body)
	if err != nil {
		return nil, 0, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 256<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode >= 400 {
		return data, resp.StatusCode, fmt.Errorf("WebDAV %s 失败: HTTP %d", method, resp.StatusCode)
	}
	return data, resp.StatusCode, nil
}

type propfindMultiStatus struct {
	Responses []struct {
		Href  string `xml:"href"`
		Props []struct {
			Status        string    `xml:"status"`
			Collection    *struct{} `xml:"prop>resourcetype>collection"`
			ContentLength string    `xml:"prop>getcontentlength"`
			LastModified  string    `xml:"prop>getlastmodified"`
		} `xml:"propstat"`
	} `xml:"response"`
}

func parseModTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	layouts := []string{
		http.TimeFormat,
		time.RFC1123,
		time.RFC1123Z,
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func parseContentLength(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func cleanDAVPath(raw string) string {
	trimmed := strings.TrimRight(raw, "/")
	if unescaped, err := url.PathUnescape(trimmed); err == nil {
		trimmed = unescaped
	}
	return path.Clean("/" + trimmed)
}

// EnsureDir creates the configured root directory and optional sub-segments.
func (c *Client) EnsureDir(ctx context.Context, subParts ...string) error {
	var parts []string
	segs := append(strings.Split(c.directory, "/"), subParts...)
	for _, seg := range segs {
		if seg == "" {
			continue
		}
		parts = append(parts, seg)
		_, status, err := c.do(ctx, "MKCOL", c.base.JoinPath(parts...), nil, nil)
		// 405, 301, 302 commonly indicate the directory already exists on Nutstore/Alist.
		if err != nil && status != http.StatusMethodNotAllowed && status != http.StatusMovedPermanently && status != http.StatusFound {
			return err
		}
	}
	return nil
}

// List performs PROPFIND Depth: 1 on the given sub-path relative to the client directory.
func (c *Client) List(ctx context.Context, subParts ...string) ([]Entry, error) {
	folder := c.buildURL(subParts...)
	headers := http.Header{
		"Depth":        {"1"},
		"Content-Type": {"application/xml; charset=utf-8"},
	}
	body := `<?xml version="1.0" encoding="utf-8"?><d:propfind xmlns:d="DAV:"><d:prop><d:resourcetype/><d:getcontentlength/><d:getlastmodified/></d:prop></d:propfind>`
	raw, _, err := c.do(ctx, "PROPFIND", folder, headers, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	var ms propfindMultiStatus
	if err := xml.Unmarshal(raw, &ms); err != nil {
		return nil, fmt.Errorf("解析 WebDAV 目录响应失败: %w", err)
	}
	targetDir := cleanDAVPath(folder.Path)
	var items []Entry
	for _, r := range ms.Responses {
		u, err := url.Parse(strings.TrimSpace(r.Href))
		if err != nil {
			continue
		}
		p := cleanDAVPath(u.Path)
		if p == targetDir || path.Dir(p) != targetDir {
			continue
		}
		name := path.Base(p)
		if name == "" || name == "." || name == ".." {
			continue
		}
		for _, ps := range r.Props {
			if strings.Contains(ps.Status, " 200 ") {
				items = append(items, Entry{
					Name:    name,
					IsDir:   ps.Collection != nil,
					Size:    parseContentLength(ps.ContentLength),
					ModTime: parseModTime(ps.LastModified),
				})
				break
			}
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

// Stat performs PROPFIND Depth: 0 for a single remote path.
// Returns (Entry{}, false, nil) when the remote resource does not exist (HTTP 404).
func (c *Client) Stat(ctx context.Context, parts ...string) (Entry, bool, error) {
	target := c.buildURL(parts...)
	headers := http.Header{
		"Depth":        {"0"},
		"Content-Type": {"application/xml; charset=utf-8"},
	}
	body := `<?xml version="1.0" encoding="utf-8"?><d:propfind xmlns:d="DAV:"><d:prop><d:resourcetype/><d:getcontentlength/><d:getlastmodified/></d:prop></d:propfind>`
	raw, status, err := c.do(ctx, "PROPFIND", target, headers, strings.NewReader(body))
	if err != nil {
		if status == http.StatusNotFound {
			return Entry{}, false, nil
		}
		return Entry{}, false, err
	}
	var ms propfindMultiStatus
	if err := xml.Unmarshal(raw, &ms); err != nil {
		return Entry{}, false, fmt.Errorf("解析 WebDAV Stat 响应失败: %w", err)
	}
	if len(ms.Responses) == 0 {
		return Entry{}, false, nil
	}
	r := ms.Responses[0]
	u, err := url.Parse(strings.TrimSpace(r.Href))
	name := path.Base(cleanDAVPath(target.Path))
	if err == nil {
		if base := path.Base(cleanDAVPath(u.Path)); base != "" && base != "." && base != "/" {
			name = base
		}
	}
	for _, ps := range r.Props {
		if strings.Contains(ps.Status, " 200 ") {
			return Entry{
				Name:    name,
				IsDir:   ps.Collection != nil,
				Size:    parseContentLength(ps.ContentLength),
				ModTime: parseModTime(ps.LastModified),
			}, true, nil
		}
	}
	return Entry{}, false, nil
}

// Delete removes the remote file or directory at the given relative path segments.
func (c *Client) Delete(ctx context.Context, parts ...string) error {
	_, _, err := c.do(ctx, http.MethodDelete, c.buildURL(parts...), nil, nil)
	return err
}

// TestConnection ensures subParts exist and verifies directory listing succeeds.
func (c *Client) TestConnection(ctx context.Context, subParts ...string) error {
	if err := c.EnsureDir(ctx, subParts...); err != nil {
		return err
	}
	_, err := c.List(ctx, subParts...)
	return err
}

// Put uploads raw bytes to the given relative path segments.
func (c *Client) Put(ctx context.Context, contentType string, data []byte, parts ...string) error {
	return c.PutReader(ctx, contentType, bytes.NewReader(data), parts...)
}

// PutReader streams body to the given relative path segments.
func (c *Client) PutReader(ctx context.Context, contentType string, body io.Reader, parts ...string) error {
	headers := http.Header{}
	if contentType != "" {
		headers.Set("Content-Type", contentType)
	}
	_, _, err := c.do(ctx, http.MethodPut, c.buildURL(parts...), headers, body)
	return err
}

// Get downloads raw bytes from the given relative path segments.
func (c *Client) Get(ctx context.Context, parts ...string) ([]byte, error) {
	data, _, err := c.do(ctx, http.MethodGet, c.buildURL(parts...), nil, nil)
	return data, err
}

// GetReader opens a streaming GET response body for the given relative path segments.
// Callers must close the returned ReadCloser. Returns ContentLength (or -1 if unknown).
func (c *Client) GetReader(ctx context.Context, parts ...string) (io.ReadCloser, int64, error) {
	req, err := c.newRequest(ctx, http.MethodGet, c.buildURL(parts...), nil, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	if resp.StatusCode >= 400 {
		_ = resp.Body.Close()
		return nil, 0, fmt.Errorf("WebDAV GET 失败: HTTP %d", resp.StatusCode)
	}
	return resp.Body, resp.ContentLength, nil
}
