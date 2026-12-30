# su（素）— MyGo 主题、组件与 Headless 交互底座

`su` 是面向所有 **纯 Go + MyGo (`v0.11.1`, `CGO_ENABLED=0`)** 项目的共享 UI 底座，整合了 8 色中国风极简主题、`Neinote_X` 的语义 Token 体系与现代色板、按需字体加载、226 个内置 SVG 图标、可扩展的 `headless` 交互协调原语，以及带动画与无障碍角色的组件库。

- **在线实时交互展厅（WASM / GitHub Pages）**：[https://uno5and.github.io/su/](https://uno5and.github.io/su/)

## 子包一览

| 子包 | 职责 |
| :--- | :--- |
| `theme` | 统一 200+ 语义 `Tokens`（L0 外壳 / L1 纸面 / L2 浮层）、`TokensOf(c)`、`ApplyNativeTheme`、3 套 8 色中国风预设（默认）+ 6 套 `Neinote_X` 现代色板，并完整兼容 `TokenConfig` / `Palette` |
| `fonts` | 可选 CDN 懒加载字体管理器（零二进制体积膨胀），支持实时下载进度、缓存与 SHA-256 校验（`js/wasm` 下跳过落盘） |
| `icons` & `icons/lucide` | 43 个 Phosphor Thin 细线图标（`stroke-width="1.15"`）+ 183 个 Lucide 图标（`stroke-width="2"`），均提供 `Catalog()` 检索目录 |
| `headless` | 可持续扩展的交互协调原语层：`Present`（进退场保活）、`OverlayStack` + `EscapeRouter`（叠层与防嵌套 Popover 守卫）、`ToastBus`（通知与原地进度队列）、`TypedDrag[T]`（泛型原生拖放 + WASM 点选移放）、`FocusCue` / `ListNav` / `ShortcutRegistry` |
| `components` | 整合原有 `Kit` API（零破坏兼容）并新增 `Modal`（含 `Flush` 双栏设置弹窗）、`Tabs`、`DropdownMenu` / `ContextMenu` / `Popover`、`Tooltip`、`PushButton`、`IconControl`、`ToggleControl`、`RangeSlider`、`SegmentedControl`、`Checkbox`、`Input`/`PasswordInput`/`SearchBox`/`TextArea`、`HotkeyInput`/`Keycap`、`Tag`、`Alert`、`ActiveProgress`、`Surface` L1/L2/L3 与 `ToastViewport` |
| `shell` | 统一无边框顶部栏 + 系统托盘 + `ApplyNativeTheme` 语义 Token 桥接（`js/wasm` 下自动退化为满屏网页模式） |
| `webdav` | 纯 Go WebDAV 客户端 |
| `cmd/gallery` | 交互展厅（`Headless` / `Components` / `Theme` / `Icons`、`Ctrl+K` 命令面板、`Appearance` 实时换肤），同时支持桌面端与 WebAssembly |
| `cmd/webdist` | 纯 Go 静态 WASM 打包器（自动哈希 `.wasm`、拷贝 `wasm_exec.js` 并生成相对路径加载页） |

## 本地运行与构建

```bash
# 质检与单测
GOWORK=off CGO_ENABLED=0 go vet ./...
GOWORK=off CGO_ENABLED=0 go test ./...

# 桌面端运行展厅
GOWORK=off go run ./cmd/gallery

# 打包为 GitHub Pages 静态 WASM 站点
GOWORK=off go run ./cmd/webdist -out dist/web
```

## 开源许可说明

部分语义 Token、动效曲线与控件适配自 `Neinote_X` / LobeHub（MIT 协议），详见 [LICENSE.lobe-mygo](./LICENSE.lobe-mygo)。
