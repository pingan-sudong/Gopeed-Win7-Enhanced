# 内核修复补丁说明

`kernel-fixes.patch` 基于 Gopeed **v1.5.3** 源码，包含两个修复 v1.5.3 内核 bug 的改动，让百度/夸克网盘扩展能在老内核上正常运行。

## 背景

网盘扩展依赖第三方 HTTP 库 superagent，而 v1.5.3 的 JS 扩展引擎（goja）环境与新版不同，导致两处崩溃。

## 修复 1：注入 `self` / `window` 全局对象

**文件：** `pkg/download/engine/engine.go`

**现象：** 夸克扩展报错 `Cannot read property 'XMLHttpRequest' of undefined`。

**原因：** superagent 内部通过 `self.XMLHttpRequest` 或 `window.XMLHttpRequest` 访问引擎注入的 XHR 对象。v1.5.3 引擎只注入了 `global`，没有 `self` 和 `window`，导致取不到 XHR 构造函数。

**修复：** 在引擎初始化时把 `self` 和 `window` 都指向全局对象：

```go
runtime.Set("self", runtime.GlobalObject())
runtime.Set("window", runtime.GlobalObject())
```

## 修复 2：`getResponseHeader` 大小写不敏感

**文件：** `pkg/download/engine/inject/xhr/module.go`

**现象：** 扩展报错 `Cannot read property 'code' of undefined`。

**原因：** Go 的 `http.Header` 键是规范化的（`Content-Type`），superagent 用小写 `getResponseHeader("content-type")` 查询时取不到，导致无法判定响应为 JSON，body 解析为空。

**修复：** 存储与查询响应头时统一转小写：

```go
xhr.responseHeaders[strings.ToLower(k)] = v[0]  // 存储
return xhr.responseHeaders[strings.ToLower(key)] // 查询
```

## 验证

两个修复均已用 goja 引擎端到端实测：

| 测试 | 修复前 | 修复后 |
|---|---|---|
| `new self.XMLHttpRequest()` | 报错 | 返回 object |
| `getResponseHeader("content-type")` | `""` | `application/json;charset=UTF-8` |
| 真实夸克扩展 `onResolve` | 崩溃 | 正常注册、调用 |

对照实验显示：修复前 content-type 取不到导致 body 无法解析（正是 `code of undefined` 的成因），修复后正常。

## 为什么不上游主线

注意：**这两个 bug 在最新版 v2.x 中已用不同方式解决**——XHR 已由 Go 重写为 JS（`Headers.get()` 天然大小写不敏感），且已注入 `window`。因此这两个补丁只适用于 v1.5.3 legacy 内核，不作为上游 PR 提交。

## 应用方法

```bash
cd /path/to/gopeed-v1.5.3
git apply /path/to/kernel-fixes.patch
```
