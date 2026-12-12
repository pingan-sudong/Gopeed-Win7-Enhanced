# 从源码构建

本指南记录如何从 Gopeed v1.5.3 源码完整构建本项目的 Win7 桌面 GUI 版（含网盘扩展）。

## 前置条件

| 工具 | 版本 | 说明 |
|---|---|---|
| Go | **1.20.14** | 最后一个支持 Win7 的 Go 版本；高版本会因最低 Win10 要求而无法编译出 Win7 兼容产物 |
| Flutter | **3.16.x** | 用于构建 Web 前端（Dart 3.x，匹配 v1.5.3） |
| Git | 任意 | 拉取源码 |

> Go 1.20 可从阿里云镜像下载：`https://mirrors.aliyun.com/golang/go1.20.14.linux-amd64.tar.gz`
> Flutter 3.16.9 可从官方源下载（`flutter_linux_3.16.9-stable.tar.xz`）。

## 步骤

### 1. 拉取 v1.5.3 源码

```bash
git clone --depth 1 --branch v1.5.3 https://github.com/GopeedLab/gopeed.git gopeed
cd gopeed
```

### 2. 应用内核修复补丁

```bash
git apply /path/to/Gopeed-Win7-Enhanced/patches/kernel-fixes.patch
```

这会让网盘扩展在老内核上正常运行（详见 [补丁说明](../patches/README.md)）。

### 3. 构建 Flutter Web 前端

```bash
cd ui/flutter
export PUB_HOSTED_URL=https://pub.flutter-io.cn
export FLUTTER_STORAGE_BASE_URL=https://storage.flutter-io.cn
flutter pub get
flutter build web --release
```

> 若 `pub get` 因 git 依赖（tray_manager fork）失败，可临时把该依赖替换为 pub.dev 稳定版 `tray_manager: ^0.2.0`（只影响 Linux 托盘，与 Web 无关）。

### 4. 放置 GUI 启动器与资源

```bash
mkdir -p cmd/gui
cp /path/to/Gopeed-Win7-Enhanced/src/gui/main.go cmd/gui/main.go
cp /path/to/Gopeed-Win7-Enhanced/src/gui/icon.ico cmd/gui/icon.ico
cp -r ui/flutter/build/web cmd/gui/dist
cp -r /path/to/Gopeed-Win7-Enhanced/bundled_extensions cmd/gui/bundled_extensions

# 添加 systray 依赖
go get github.com/getlantern/systray@v1.2.0
```

### 5. 交叉编译 GUI 程序

```bash
export GOROOT=/path/to/go1.20.14
export PATH=$GOROOT/bin:$PATH
export GOPROXY=https://goproxy.cn,direct GOSUMDB=off GOTOOLCHAIN=local
export CGO_ENABLED=0 GOOS=windows GOARCH=amd64

go build -ldflags="-H windowsgui -s -w" -o Gopeed.exe ./cmd/gui
```

`-H windowsgui` 让程序以图形子系统启动（双击无黑框）。

### 6. 校验产物

```bash
python3 - <<'PY'
import struct
d = open('Gopeed.exe', 'rb').read()
pe = struct.unpack_from('<I', d, 0x3c)[0]
opt = pe + 4 + 20
maj, minr = struct.unpack_from('<HH', d, opt + 40)   # 应为 6.1
subsys = struct.unpack_from('<H', d, opt + 68)[0]     # 应为 2 (GUI)
print(f"OSVersion={maj}.{minr}  Subsystem={subsys}")
assert (maj, minr) == (6, 1) and subsys == 2
PY
```

`OSVersion=6.1` 表示 Win7 兼容，`Subsystem=2` 表示图形界面子系统。

## 简化脚本

`build-win7.sh` 提供了一个基础的 Web 版构建流程（自动下载 Go 1.20、交叉编译、PE 校验）。完整版 GUI 需按上述完整步骤操作。
