# Gopeed Win7 Enhanced

> 一个让 [Gopeed](https://github.com/GopeedLab/gopeed) 在 **Windows 7 x64** 上完整可用的社区增强版。内置百度网盘、夸克网盘扩展，带桌面 GUI 启动器。

[English](README_EN.md) · [下载](#下载) · [使用方法](#使用方法) · [构建](#从源码构建) · [免责声明](#免责声明)

---

## 这是什么

Gopeed 是一款优秀的开源下载器，但官方最新版（v2.x）**不再支持 Windows 7**：

- Go 1.21+ 最低要求 Windows 10，而最新版 `go.mod` 要求 Go 1.27；
- Flutter 桌面端依赖 WinRT 组件（`api-ms-win-core-winrt-*.dll`），Win7 天生没有，导致闪退；
- 官方已关闭相关 issue（[#1068](https://github.com/GopeedLab/gopeed/issues/1068)、[#1069](https://github.com/GopeedLab/gopeed/issues/1069)），仅建议 Win7 用户使用 v1.5.3 Web 版。

本项目基于 **v1.5.3 源码**，用最后一个支持 Win7 的 Go 版本（Go 1.20.14）编译，并做了以下增强：

| 特性 | 说明 |
|---|---|
| ✅ Win7 x64 桌面 GUI | Go 图形界面启动器，双击无黑框，带系统托盘，自动弹出应用窗口 |
| ✅ 内置网盘扩展 | 预置百度网盘、夸克网盘扩展，首次启动自动安装，无需手动装 |
| ✅ 修复扩展崩溃 | 修复老内核导致网盘扩展崩溃的两个 bug（详见 [补丁说明](patches/README.md)） |
| ✅ 与桌面版一致的功能 | HTTP/HTTPS/BT/磁力下载，界面与官方桌面版相同 |
| ✅ 可复现构建 | 提供完整构建脚本与内核补丁，任何人可自行审计、编译 |

---

## 下载

前往 [Releases](../../releases) 页面下载最新版：

- **[`Gopeed-Win7-x64.exe`](https://github.com/pingan-sudong/Gopeed-Win7-Enhanced/releases/download/v1.0.0/Gopeed-Win7-x64.exe)** — 桌面 GUI 版（含两个网盘扩展），约 45MB

> 由于 GitHub 不便于存放大体积二进制，成品通过 Releases 发布。你也可以按下方步骤从源码自行构建。

---

## 使用方法

### 1. 运行

1. 下载 `Gopeed-Win7-x64.exe`（可直接双击运行；如需改名请保持 `.exe` 后缀）
2. 双击 `Gopeed.exe`（图形界面，无黑框，带托盘图标）
3. 电脑上需装有 Chrome / Edge / Firefox 任意一个（用于显示应用窗口）
4. 程序会自动打开窗口；也可手动访问 `http://127.0.0.1:6688`

### 2. 确认扩展已安装

启动后到 Gopeed 的「扩展」页面，确认出现「百度网盘下载」和「夸克网盘下载」两项（首次启动自动安装）。

### 3. 配置网盘 Cookie（必须）

两个网盘扩展都需要你自己的登录 Cookie 才能下载（这是网盘官方接口的强制要求，任何下载工具都无法绕过）。

以夸克为例：

1. 用浏览器**无痕窗口**登录 `https://pan.quark.cn`（窗口别关）
2. 按 `F12` → 切到「网络 / Network」→ 勾选「保留日志」→ 按 `F5` 刷新
3. 在过滤框输入 `list`，点开名字含 `list` 的请求
4. 「标头 / Headers」→「请求标头 / Request Headers」→ 找到 `Cookie:` → 复制冒号后整串
5. Gopeed →「扩展」→「夸克网盘下载」→ 设置 → 粘贴到「夸克 Cookie」→ 保存

百度网盘同理：登录 `pan.baidu.com`，抓 `list` 请求的 Cookie 填入百度扩展设置。

> 💡 也可以用 [Cookie-Editor](https://cookie-editor.com/) 浏览器插件一键导出（需开启开发者模式以包含 HttpOnly 的 `__puus`）。详见 [网盘使用说明](docs/网盘下载验证结论.md)。

### 4. 新建下载任务

粘贴网盘分享链接（夸克可带 `?pwd=提取码`）到新建任务即可解析。夸克网盘建议连接数设为 `256`。

### 5. 退出

托盘图标右键 →「退出」。下载数据保存在同目录 `storage` 文件夹。

---

## 从源码构建

详细步骤见 [BUILD.md](build/BUILD.md)。简要流程：

```bash
# 1. 准备 Go 1.20.14（最后支持 Win7 的版本）和 Flutter 3.16.x
# 2. 克隆 v1.5.3 源码
git clone --depth 1 --branch v1.5.3 https://github.com/GopeedLab/gopeed.git

# 3. 应用内核修复补丁（让网盘扩展在老内核上正常工作）
cd gopeed && git apply /path/to/kernel-fixes.patch

# 4. 构建 Flutter Web 前端，放入 cmd/gui/dist
# 5. 编译 GUI 启动器
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -ldflags="-H windowsgui -s -w" -o Gopeed.exe ./cmd/gui
```

---

## 目录结构

```
Gopeed-Win7-Enhanced/
├── README.md / README_EN.md      # 项目说明
├── LICENSE                        # GPL-3.0（沿用上游）
├── NOTICE                         # 来源与版权声明
├── patches/
│   ├── kernel-fixes.patch         # 两个内核修复（git apply 可用）
│   └── README.md                  # 补丁技术说明
├── src/gui/main.go                # GUI 启动器源码
├── bundled_extensions/            # 内置的百度/夸克扩展
├── build/
│   ├── BUILD.md                   # 构建指南
│   └── build-win7.sh              # 可复现构建脚本
└── docs/
    ├── 网盘下载验证结论.md
    └── 使用说明.txt
```

---

## 为什么要做这个

Windows 7 在老旧办公机、工业控制、特定行业终端仍有可观存量，社区反复询问 Win7 支持。官方因技术栈限制无法满足，本项目填补这个空缺，让这些机器也能用上现代下载器。

本项目**不是**官方项目，与 GopeedLab 无关联。

---

## 免责声明

1. **非官方**：本项目是第三方社区构建，不是 Gopeed 官方发布。
2. **开源协议**：遵循 [GPL-3.0](LICENSE)，修改源码必须开源，保留原作者版权声明。
3. **Cookie 安全**：Cookie 是登录凭据，请勿外泄。扩展仅在你本机运行，Cookie 保存在本地。
4. **杀毒误报**：自编译程序可能被 Windows Defender 误报，可自行判断是否放行，源码公开可供审计。
5. **无担保**：按"原样"提供，不保证在所有 Win7 环境可用。使用者自行承担风险。

---

## 致谢

- [GopeedLab/gopeed](https://github.com/GopeedLab/gopeed) — 优秀的开源下载器
- [monkeyWie/gopeed-extension-baiduwp](https://github.com/monkeyWie/gopeed-extension-baiduwp) — 百度网盘扩展
- [muyan556/gopeed-extension-quark](https://github.com/muyan556/gopeed-extension-quark) — 夸克网盘扩展
