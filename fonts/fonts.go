// On-demand font loader generalized from Neinote_X internal/theme/fonts.go.
package fonts

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

// FontOption describes an on-demand CDN-backed font that is not bundled into the binary.
type FontOption struct {
	ID        string
	Name      string
	Family    string
	RemoteURL string
	FileExt   string
	SHA256    string // Optional lowercase hex SHA-256 verification digest.
}

// DefaultOptions lists curated Chinese UI fonts loaded lazily on demand.
var DefaultOptions = []FontOption{
	{
		ID:     "system",
		Name:   "系统默认",
		Family: "",
	},
	{
		ID:        "harmony-sans",
		Name:      "鸿蒙黑体",
		Family:    "HarmonyOS Sans SC",
		RemoteURL: "https://cdn.jsdelivr.net/gh/IKKI2000/harmonyos-fonts@main/fonts/HarmonyOS_Sans_SC/HarmonyOS_Sans_SC_Regular.ttf",
		FileExt:   ".ttf",
	},
	{
		ID:        "lxgw-xihei",
		Name:      "霞鹜晰黑",
		Family:    "LXGW Marker Gothic",
		RemoteURL: "https://cdn.jsdelivr.net/gh/lxgw/LxgwMarkerGothic@main/fonts/ttf/LXGWMarkerGothic-Regular.ttf",
		FileExt:   ".ttf",
	},
	{
		ID:        "smiley-sans",
		Name:      "得意黑",
		Family:    "Smiley Sans",
		RemoteURL: "https://cdn.jsdelivr.net/npm/font-smiley-sans@1.0.0/SmileySans-Oblique.ttf",
		FileExt:   ".ttf",
	},
	{
		ID:        "misans",
		Name:      "小米黑体",
		Family:    "MiSans",
		RemoteURL: "https://cdn.jsdelivr.net/gh/Explore0416/MiSans-ttf@main/MiSans-Regular.ttf",
		FileExt:   ".ttf",
	},
	{
		ID:        "source-han-sans",
		Name:      "思源黑体",
		Family:    "Source Han Sans CN",
		RemoteURL: "https://cdn.jsdelivr.net/gh/adobe-fonts/source-han-sans@release/SubsetOTF/CN/SourceHanSansCN-Regular.otf",
		FileExt:   ".otf",
	},
}

// DownloadState tracks live font download progress for UI progress bars and toasts.
type DownloadState struct {
	Active       bool
	FontID       string
	FontName     string
	Percent      float32
	DownloadedKB int64
	TotalKB      int64
	Error        string
}

// Manager manages lazy font loading, optional SHA-256 verification, and disk caching.
type Manager struct {
	mu         sync.RWMutex
	options    []FontOption
	cacheDir   string
	httpClient *http.Client
	register   func(data []byte, family string) error
	maxBytes   int64
	registered map[string]string
	dlState    DownloadState
}

// NewManager creates a font Manager using opts and cacheDir (defaults to UserCacheDir/su/fonts).
func NewManager(opts []FontOption, cacheDir string) *Manager {
	if len(opts) == 0 {
		opts = DefaultOptions
	}
	if cacheDir == "" {
		cacheDir = defaultCacheDir()
	}
	copied := append([]FontOption(nil), opts...)
	return &Manager{
		options:    copied,
		cacheDir:   cacheDir,
		httpClient: &http.Client{Timeout: 35 * time.Second},
		register:   ui.RegisterFont,
		maxBytes:   30 * 1024 * 1024,
		registered: make(map[string]string),
	}
}

func defaultCacheDir() string {
	if runtime.GOOS == "js" {
		return ""
	}
	if dir, err := os.UserCacheDir(); err == nil && dir != "" {
		return filepath.Join(dir, "su", "fonts")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".su", "fonts")
	}
	return ""
}

// SetCacheDir overrides the local cache directory (ignored on js/wasm).
func (m *Manager) SetCacheDir(dir string) {
	m.mu.Lock()
	m.cacheDir = dir
	m.mu.Unlock()
}

// Options returns a copy of the configured font options.
func (m *Manager) Options() []FontOption {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]FontOption(nil), m.options...)
}

func (m *Manager) findOption(id string) (FontOption, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, opt := range m.options {
		if opt.ID == id {
			return opt, true
		}
	}
	return FontOption{}, false
}

func (m *Manager) cachePath(opt FontOption) string {
	if runtime.GOOS == "js" {
		return ""
	}
	m.mu.RLock()
	dir := m.cacheDir
	m.mu.RUnlock()
	if dir == "" {
		return ""
	}
	ext := opt.FileExt
	if ext == "" {
		ext = ".ttf"
	}
	return filepath.Join(dir, opt.ID+ext)
}

// GetDownloadState returns a snapshot of the active or most recent font download.
func (m *Manager) GetDownloadState() DownloadState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.dlState
}

// ActiveFontFamily returns the registered family name if already loaded or cached,
// or "" for the system default font.
func (m *Manager) ActiveFontFamily(id string) string {
	if id == "" || id == "system" {
		return ""
	}
	m.mu.RLock()
	fam := m.registered[id]
	reg := m.register
	m.mu.RUnlock()
	if fam != "" {
		return fam
	}
	opt, ok := m.findOption(id)
	if !ok || opt.RemoteURL == "" {
		return ""
	}
	p := m.cachePath(opt)
	if p == "" {
		return ""
	}
	if data, err := os.ReadFile(p); err == nil && len(data) > 0 {
		if err := verifyDigest(data, opt.SHA256); err != nil {
			return ""
		}
		if err := reg(data, opt.Family); err == nil {
			m.mu.Lock()
			m.registered[id] = opt.Family
			m.mu.Unlock()
			return opt.Family
		}
	}
	return ""
}

// EnsureLoaded loads a font from cache or downloads it lazily with progress callbacks.
// On js/wasm it registers the downloaded bytes directly in memory without disk caching.
func (m *Manager) EnsureLoaded(id string, onProgress func(DownloadState), onDone func(FontOption, error)) {
	opt, ok := m.findOption(id)
	if !ok || opt.RemoteURL == "" {
		if onDone != nil {
			onDone(opt, nil)
		}
		return
	}
	if m.ActiveFontFamily(id) != "" {
		if onDone != nil {
			onDone(opt, nil)
		}
		return
	}

	m.mu.Lock()
	if m.dlState.Active && m.dlState.FontID == id {
		m.mu.Unlock()
		return
	}
	m.dlState = DownloadState{
		Active:   true,
		FontID:   id,
		FontName: opt.Name,
		Percent:  5,
	}
	snap := m.dlState
	client := m.httpClient
	reg := m.register
	maxBytes := m.maxBytes
	m.mu.Unlock()

	if onProgress != nil {
		onProgress(snap)
	}

	go func() {
		finishErr := func(err error) {
			m.mu.Lock()
			m.dlState.Active = false
			m.dlState.Error = err.Error()
			m.mu.Unlock()
			if onDone != nil {
				onDone(opt, err)
			}
		}

		resp, err := client.Get(opt.RemoteURL)
		if err != nil {
			finishErr(err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			finishErr(fmt.Errorf("fonts: HTTP %d", resp.StatusCode))
			return
		}

		total := resp.ContentLength
		var buf bytes.Buffer
		chunk := make([]byte, 32*1024)
		var downloaded int64
		lastNotify := time.Now()

		for {
			n, readErr := resp.Body.Read(chunk)
			if n > 0 {
				downloaded += int64(n)
				if maxBytes > 0 && downloaded > maxBytes {
					finishErr(fmt.Errorf("fonts: file exceeds %d bytes", maxBytes))
					return
				}
				buf.Write(chunk[:n])

				pct := float32(15)
				if total > 0 {
					pct = float32(downloaded) * 95 / float32(total)
					if pct < 5 {
						pct = 5
					}
					if pct > 95 {
						pct = 95
					}
				} else {
					pct = float32(15 + (downloaded/(64*1024))%75)
				}

				m.mu.Lock()
				m.dlState.Percent = pct
				m.dlState.DownloadedKB = downloaded / 1024
				m.dlState.TotalKB = total / 1024
				st := m.dlState
				m.mu.Unlock()

				if onProgress != nil && time.Since(lastNotify) >= 80*time.Millisecond {
					lastNotify = time.Now()
					onProgress(st)
				}
			}
			if readErr != nil {
				if readErr == io.EOF {
					break
				}
				finishErr(readErr)
				return
			}
		}

		data := buf.Bytes()
		if err := verifyDigest(data, opt.SHA256); err != nil {
			finishErr(err)
			return
		}
		if err := reg(data, opt.Family); err != nil {
			finishErr(fmt.Errorf("fonts: register %s: %w", opt.Family, err))
			return
		}

		if p := m.cachePath(opt); p != "" {
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err == nil {
				tmp := p + ".tmp"
				if err := os.WriteFile(tmp, data, 0o644); err == nil {
					_ = os.Rename(tmp, p)
				}
			}
		}

		m.mu.Lock()
		m.registered[id] = opt.Family
		m.dlState = DownloadState{
			Active:       false,
			FontID:       id,
			FontName:     opt.Name,
			Percent:      100,
			DownloadedKB: downloaded / 1024,
			TotalKB:      downloaded / 1024,
		}
		m.mu.Unlock()

		if onDone != nil {
			onDone(opt, nil)
		}
	}()
}

func verifyDigest(data []byte, wantHex string) error {
	want := strings.ToLower(strings.TrimSpace(wantHex))
	if want == "" {
		return nil
	}
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if got != want {
		return fmt.Errorf("fonts: sha256 mismatch: got %s, want %s", got, want)
	}
	return nil
}

var defaultManager = NewManager(DefaultOptions, "")

// SetCacheDir overrides the default manager's cache directory.
func SetCacheDir(dir string) { defaultManager.SetCacheDir(dir) }

// GetDownloadState returns the default manager's download state snapshot.
func GetDownloadState() DownloadState { return defaultManager.GetDownloadState() }

// ActiveFontFamily checks the default manager for a loaded or cached font family.
func ActiveFontFamily(id string) string { return defaultManager.ActiveFontFamily(id) }

// EnsureLoaded loads a font via the default manager.
func EnsureLoaded(id string, onProgress func(DownloadState), onDone func(FontOption, error)) {
	defaultManager.EnsureLoaded(id, onProgress, onDone)
}
