# 发往 GopeedLab/gopeed 的 Issue / Discussion 文案

> 用途：在上游仓库开 issue 或 discussion，分享 Win7 增强成果，方便其他 Win7 用户。
> 注意：这是"分享/提案"，不是代码 PR（PR 会被拒，原因见 GitHub贡献发布方案.md）。

---

## 英文版（推荐，Issue 用英文更容易被维护者和其他用户看到）

**Title:** Windows 7 x64 build with bundled Baidu/Quark netdisk extensions — sharing my community fork

**Body:**

Hi gopeed team and community,

I know Windows 7 is no longer officially supported (issues #1068/#1069 were closed, and the official recommendation for Win7 is the v1.5.3 web build). I'm sharing a community fork I built for users who still need Gopeed on old Win7 x64 machines, in case it helps anyone.

**What it is:**
- A desktop-style launcher for Win7 x64: Go 1.20 + system tray + browser app-mode window (no console window, looks like a native app).
- Bundles the Baidu and Quark netdisk extensions so users don't have to install them separately.
- Built from the v1.5.3 source with Go 1.20.14 (the last Go version supporting Win7).

**Two kernel fixes needed to make the netdisk extensions work on the legacy engine (v1.5.3):**
1. Inject `self` and `window` globals into the JS runtime — superagent (used by the Quark extension) does `self.XMLHttpRequest` and crashed with `Cannot read property 'XMLHttpRequest' of undefined`.
2. Make `getResponseHeader` case-insensitive — the extension's HTTP lib queries `content-type` in lowercase, but the Go XHR stored `Content-Type`, so the JSON body failed to parse (`Cannot read property 'code' of undefined`).

Both are already solved differently in the current v2.x engine (JS-based XHR, `window` injected), so I'm NOT proposing these upstream. I'm only sharing the legacy build for Win7 users.

**Verified:**
- PE header `OperatingSystemVersion = 6.1` (Win7), `Subsystem = 2` (GUI), no WinRT/api-ms-win-core dependencies.
- Both netdisk extensions load and parse correctly (tested with local HTTP + goja engine).

Repo / download: [填你的仓库链接]

Not affiliated with the official project; GPL-3.0, source and patches available for audit.

---

## 中文版（Discussion / 国内社区用）

**标题：** 分享一个 Win7 x64 可用的 Gopeed 增强版（内置百度/夸克网盘扩展）

**正文：**

各位好，

我知道 Windows 7 已不再官方支持（#1068/#1069 已关闭，官方建议 Win7 用 v1.5.3 Web 版）。这里分享一个我做的社区 fork，给还在用老 Win7 x64 机器的朋友，希望能帮到有需要的人。

**这是什么：**
- Win7 x64 桌面版启动器：Go 1.20 + 系统托盘 + 浏览器 app 模式独立窗口（无黑框，像原生软件）
- 内置百度网盘、夸克网盘扩展，无需手动安装
- 基于 v1.5.3 源码，用 Go 1.20.14（最后支持 Win7 的 Go 版本）编译

**为让网盘扩展在老内核上工作，做了两个内核修复：**
1. 给 JS 引擎注入 `self`、`window` 全局对象——夸克扩展用的 superagent 会访问 `self.XMLHttpRequest`，老内核没注入导致报错
2. `getResponseHeader` 改为大小写不敏感——扩展底层库用小写 `content-type` 查询，Go 版 XHR 存的是 `Content-Type`，导致 JSON 响应体解析失败

这两点在最新版 v2.x 引擎里已经用别的方式解决了（XHR 改用 JS 实现、已注入 window），所以**不向上游提这两个 PR**，只是分享 legacy 构建给 Win7 用户。

**已验证：**
- PE 头 `OperatingSystemVersion = 6.1`（Win7）、`Subsystem = 2`（GUI）、无 WinRT 依赖
- 两个网盘扩展均能正常加载和解析（本地 HTTP + goja 引擎实测）

仓库/下载：[填你的仓库链接]

非官方项目，遵循 GPL-3.0，源码和补丁公开可审计。

---

## 发布前 checklist

- [ ] 把 `[填你的仓库链接]` 换成实际地址
- [ ] 确认已创建 GitHub 仓库并上传文件
- [ ] README 里写明"非官方 / third-party"
- [ ] 附带 kernel-fixes.patch 和构建脚本
- [ ] 保留 GPL-3.0 协议和原作者声明
