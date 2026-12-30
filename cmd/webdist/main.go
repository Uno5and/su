// Command webdist builds su/cmd/gallery into a self-contained static WebAssembly
// site ready for GitHub Pages (using relative URLs so subpaths like /su/ work cleanly).
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	outDir := flag.String("out", "dist/web", "output directory for the static WASM site")
	pkg := flag.String("pkg", "./cmd/gallery", "Go package to compile to js/wasm")
	title := flag.String("title", "su · MyGo UI Gallery", "HTML document title")
	flag.Parse()

	if err := run(*pkg, *outDir, *title); err != nil {
		fmt.Fprintf(os.Stderr, "webdist: %v\n", err)
		os.Exit(1)
	}
}

func run(pkg, outDir, title string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	// Clean stale wasm artifacts while preserving directory.
	if entries, err := os.ReadDir(outDir); err == nil {
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".wasm") || e.Name() == "index.html" || e.Name() == "wasm_exec.js" {
				_ = os.Remove(filepath.Join(outDir, e.Name()))
			}
		}
	}

	tmpWasm := filepath.Join(outDir, "app.tmp.wasm")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w -X github.com/egoist/mygo.production=1", "-o", tmpWasm, pkg)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=js", "GOARCH=wasm", "GOWORK=off")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	fmt.Printf("==> Compiling %s (js/wasm)...\n", pkg)
	if err := cmd.Run(); err != nil {
		_ = os.Remove(tmpWasm)
		return fmt.Errorf("go build js/wasm failed: %w", err)
	}

	wasmBytes, err := os.ReadFile(tmpWasm)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(wasmBytes)
	wasmName := fmt.Sprintf("su-gallery.%s.wasm", hex.EncodeToString(sum[:6]))
	wasmPath := filepath.Join(outDir, wasmName)
	if err := os.Rename(tmpWasm, wasmPath); err != nil {
		return err
	}

	execJS, err := findWasmExecJS()
	if err != nil {
		return err
	}
	loader, err := os.ReadFile(execJS)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "wasm_exec.js"), loader, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, ".nojekyll"), []byte(""), 0o644); err != nil {
		return err
	}

	page := renderHTML(title, wasmName, int64(len(wasmBytes)))
	if err := os.WriteFile(filepath.Join(outDir, "index.html"), []byte(page), 0o644); err != nil {
		return err
	}

	fmt.Printf("==> Built static site in %s (%s, %.2f MB)\n", outDir, wasmName, float64(len(wasmBytes))/(1024*1024))
	return nil
}

func findWasmExecJS() (string, error) {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return "", fmt.Errorf("go env GOROOT: %w", err)
	}
	goroot := strings.TrimSpace(string(out))
	for _, rel := range []string{
		filepath.Join("lib", "wasm", "wasm_exec.js"),
		filepath.Join("misc", "wasm", "wasm_exec.js"),
	} {
		p := filepath.Join(goroot, rel)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("wasm_exec.js not found under GOROOT=%s", goroot)
}

func renderHTML(title, wasmFile string, totalBytes int64) string {
	escTitle := html.EscapeString(title)
	return fmt.Sprintf(`<!doctype html>
<html lang="zh-CN">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <link rel="icon" href="data:image/svg+xml,%%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 64 64'%%3E%%3Crect width='64' height='64' rx='14' fill='%%239E8368'/%%3E%%3Ctext x='50%%25' y='54%%25' dominant-baseline='middle' text-anchor='middle' font-size='36' font-weight='700' fill='%%23FFFBF0'%%3E%%E7%%B4%%A0%%3C/text%%3E%%3C/svg%%3E" />
    <title>%s</title>
    <style>
      :root { color-scheme: light dark; }
      html, body { margin: 0; height: 100%%; background: #FFFBF0; color: #1F1E1C;
        font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif; }
      @media (prefers-color-scheme: dark) {
        html, body { background: #1F1E1C; color: #FFFBF0; }
      }
      #su-loader { position: fixed; inset: 0; display: flex; flex-direction: column;
        align-items: center; justify-content: center; gap: 14px; }
      .seal { width: 42px; height: 42px; border-radius: 10px; background: #9E8368; color: #FFFBF0;
        display: flex; align-items: center; justify-content: center; font-weight: 700; font-size: 22px; }
      .bar-wrap { width: 220px; height: 4px; border-radius: 99px; background: rgba(158,131,104,0.22); overflow: hidden; }
      .bar { height: 100%%; width: 6%%; background: #9E8368; transition: width 120ms ease; }
      .status { font-size: 12px; color: #808080; }
      .error { max-width: 80%%; white-space: pre-wrap; font: 12px ui-monospace, Menlo, monospace; color: #C04851; }
    </style>
  </head>
  <body>
    <div id="su-loader">
      <div class="seal">素</div>
      <div class="bar-wrap"><div class="bar" id="su-bar"></div></div>
      <div class="status" id="su-status">正在加载 MyGo WASM 展厅…</div>
    </div>
    <script src="./wasm_exec.js"></script>
    <script>
      (async () => {
        const bar = document.getElementById("su-bar");
        const status = document.getElementById("su-status");
        const totalHint = %d;
        const go = new Go();
        try {
          const resp = await fetch("./%s");
          if (!resp.ok) throw new Error("HTTP " + resp.status);
          let bytes;
          if (resp.body && resp.body.getReader) {
            const total = Number(resp.headers.get("content-length")) || totalHint;
            const reader = resp.body.getReader();
            const chunks = [];
            let received = 0;
            while (true) {
              const { done, value } = await reader.read();
              if (done) break;
              chunks.push(value);
              received += value.byteLength;
              const pct = Math.min(96, Math.max(6, Math.round((received / total) * 100)));
              bar.style.width = pct + "%%";
              status.textContent = "加载展厅中 " + (received / 1048576).toFixed(1) + " MB / " + (total / 1048576).toFixed(1) + " MB";
            }
            const merged = new Uint8Array(received);
            let offset = 0;
            for (const c of chunks) { merged.set(c, offset); offset += c.byteLength; }
            bytes = merged.buffer;
          } else {
            bytes = await resp.arrayBuffer();
          }
          bar.style.width = "100%%";
          status.textContent = "正在启动原生界面引擎…";
          const result = await WebAssembly.instantiate(bytes, go.importObject);
          const loader = document.getElementById("su-loader");
          if (loader) loader.remove();
          await go.run(result.instance);
        } catch (err) {
          const p = document.createElement("p");
          p.className = "error";
          p.textContent = "加载失败: " + err;
          document.body.replaceChildren(p);
        }
      })();
    </script>
  </body>
</html>
`, escTitle, totalBytes, wasmFile)
}
