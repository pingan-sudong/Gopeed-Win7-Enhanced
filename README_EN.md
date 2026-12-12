# Gopeed Win7 Enhanced

> A community build that makes [Gopeed](https://github.com/GopeedLab/gopeed) fully usable on **Windows 7 x64**. Bundles Baidu Netdisk and Quark Netdisk extensions, with a desktop GUI launcher.

[简体中文](README.md) · [Download](#download) · [Usage](#usage) · [Build](#build-from-source) · [Disclaimer](#disclaimer)

---

## What it is

Gopeed is an excellent open-source download manager, but its latest version (v2.x) **no longer supports Windows 7**:

- Go 1.21+ requires Windows 10 minimum, and the latest `go.mod` requires Go 1.27;
- The Flutter desktop UI depends on WinRT components (`api-ms-win-core-winrt-*.dll`) that Win7 does not have, causing crashes;
- The maintainers closed related issues ([#1068](https://github.com/GopeedLab/gopeed/issues/1068), [#1069](https://github.com/GopeedLab/gopeed/issues/1069)) and only recommend v1.5.3 Web build for Win7 users.

This project is based on **v1.5.3 source**, compiled with the last Go version that supports Win7 (Go 1.20.14), with the following enhancements:

| Feature | Description |
|---|---|
| ✅ Win7 x64 desktop GUI | Go GUI launcher, no console window, system tray, auto-opens an app window |
| ✅ Bundled netdisk extensions | Pre-installed Baidu and Quark extensions, auto-installed on first launch |
| ✅ Fixed extension crashes | Fixed two bugs in the legacy engine that crashed netdisk extensions (see [patch notes](patches/README.md)) |
| ✅ Full feature parity | HTTP/HTTPS/BT/Magnet downloads, same UI as the official desktop build |
| ✅ Reproducible build | Full build scripts and kernel patches — anyone can audit and rebuild |

---

## Download

Grab the latest build from [Releases](../../releases):

- **[`Gopeed-Win7-x64.exe`](https://github.com/pingan-sudong/Gopeed-Win7-Enhanced/releases/download/v1.0.0/Gopeed-Win7-x64.exe)** — desktop GUI build with both netdisk extensions, ~45MB

> GitHub is not ideal for hosting large binaries, so builds are published via Releases. You can also build from source below.

---

## Usage

### 1. Run

1. Download `Gopeed-Win7-x64.exe` (double-click to run; keep the `.exe` extension if renaming)
2. Double-click `Gopeed.exe` (GUI, no console, system tray icon)
3. Install Chrome / Edge / Firefox (needed to render the app window)
4. The app window opens automatically; or visit `http://127.0.0.1:6688`

### 2. Confirm extensions installed

Open Gopeed's Extensions page and confirm "Baidu Netdisk" and "Quark Netdisk" appear (auto-installed on first launch).

### 3. Configure your netdisk Cookie (required)

Both extensions require your own login Cookie (enforced by the netdisk providers' APIs — no downloader can bypass this).

For Quark:

1. Open an **incognito window** and log in to `https://pan.quark.cn` (keep it open)
2. Press `F12` → switch to Network → check "Preserve log" → press `F5`
3. Type `list` in the filter, click a request containing `list`
4. Headers → Request Headers → find `Cookie:` → copy the entire value after the colon
5. Gopeed → Extensions → Quark → Settings → paste into "Quark Cookie" → Save

Same for Baidu: log in to `pan.baidu.com`, grab the Cookie from a `list` request.

> 💡 You can also use the [Cookie-Editor](https://cookie-editor.com/) browser extension to export in one click (enable Developer Mode to include HttpOnly `__puus`).

### 4. Create a download task

Paste a netdisk share link (Quark supports `?pwd=code`) into a new task. Set connections to `256` for Quark.

### 5. Exit

Right-click the tray icon → Exit. Download data is stored in the `storage` folder.

---

## Build from Source

See [BUILD.md](build/BUILD.md) for details. Quick overview:

```bash
# 1. Prepare Go 1.20.14 and Flutter 3.16.x
# 2. Clone v1.5.3 source
git clone --depth 1 --branch v1.5.3 https://github.com/GopeedLab/gopeed.git

# 3. Apply the kernel fix patch
cd gopeed && git apply /path/to/kernel-fixes.patch

# 4. Build Flutter Web frontend, place in cmd/gui/dist
# 5. Compile the GUI launcher
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -ldflags="-H windowsgui -s -w" -o Gopeed.exe ./cmd/gui
```

---

## Repository Structure

```
Gopeed-Win7-Enhanced/
├── README.md / README_EN.md
├── LICENSE                        # GPL-3.0 (from upstream)
├── NOTICE                         # Attribution
├── patches/
│   ├── kernel-fixes.patch         # Two kernel fixes (git apply ready)
│   └── README.md                  # Patch technical notes
├── src/gui/main.go                # GUI launcher source
├── bundled_extensions/            # Bundled Baidu/Quark extensions
├── build/
│   ├── BUILD.md                   # Build guide
│   └── build-win7.sh              # Reproducible build script
└── docs/
```

---

## Why

Windows 7 still has a significant installed base in old office machines, industrial control, and industry terminals. The community repeatedly asked for Win7 support. Upstream could not fulfill it due to tech-stack constraints — this project fills the gap.

This project is **not** official and is not affiliated with GopeedLab.

---

## Disclaimer

1. **Unofficial**: third-party community build, not an official Gopeed release.
2. **License**: [GPL-3.0](LICENSE). Modified source must be open-sourced with attribution preserved.
3. **Cookie safety**: Cookies are login credentials — never share them. Extensions run locally; cookies stay on your machine.
4. **False positives**: self-compiled binaries may trigger Windows Defender; source is public for audit.
5. **No warranty**: provided "as is", no guarantee of working on every Win7 environment.

---

## Credits

- [GopeedLab/gopeed](https://github.com/GopeedLab/gopeed) — excellent open-source downloader
- [monkeyWie/gopeed-extension-baiduwp](https://github.com/monkeyWie/gopeed-extension-baiduwp) — Baidu extension
- [muyan556/gopeed-extension-quark](https://github.com/muyan556/gopeed-extension-quark) — Quark extension
