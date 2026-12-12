#!/usr/bin/env bash
# 用 Go 1.20（最后一个支持 Windows 7 的 Go 版本）交叉编译可在 Win7 x64 运行的 Gopeed Web 版。
# 原理：Web 版是纯 Go 静态程序，通过浏览器提供 UI，绕开 Flutter 桌面的 WinRT 依赖。
set -euo pipefail

GO_VERSION="1.20.14"          # Go 1.20 是官方最后一个支持 Win7 的版本
GOPEED_TAG="v1.5.3"           # 社区验证可在 Win7 运行的最后版本
GO_MIRROR="https://mirrors.aliyun.com/golang"   # 国内下载镜像
GOPROXY_VAL="https://goproxy.cn,direct"

WORKDIR="${WORKDIR:-$(pwd)/gopeed-build}"
OUT="${OUT:-$(pwd)/gopeed-web-win7-amd64.exe}"

echo "==> [1/5] 下载 Go ${GO_VERSION}"
if [ ! -x "${WORKDIR}/go/bin/go" ]; then
  mkdir -p "${WORKDIR}"
  curl -fsSL "${GO_MIRROR}/go${GO_VERSION}.linux-amd64.tar.gz" -o "${WORKDIR}/go.tgz"
  tar -xzf "${WORKDIR}/go.tgz" -C "${WORKDIR}"
fi
export GOROOT="${WORKDIR}/go"
export PATH="${GOROOT}/bin:${PATH}"
go version

echo "==> [2/5] 拉取 Gopeed ${GOPEED_TAG} 源码"
if [ ! -d "${WORKDIR}/gopeed/.git" ]; then
  git clone --depth 1 --branch "${GOPEED_TAG}" https://gitcode.com/GitHub_Trending/go/gopeed.git "${WORKDIR}/gopeed"
fi
cd "${WORKDIR}/gopeed"

echo "==> [3/5] 准备前端占位（正式发布请用 flutter build web 的产物替换 cmd/web/dist）"
mkdir -p cmd/web/dist
if [ ! -f cmd/web/dist/index.html ]; then
  printf '%s' '<!doctype html><html><head><meta charset="utf-8"><title>Gopeed</title></head><body>Gopeed Web</body></html>' > cmd/web/dist/index.html
fi

echo "==> [4/5] 交叉编译 Windows/amd64 静态二进制"
export GOPROXY="${GOPROXY_VAL}" GOSUMDB=off GOTOOLCHAIN=local
export CGO_ENABLED=0 GOOS=windows GOARCH=amd64
go build -tags web -ldflags="-s -w" -o "${OUT}" ./cmd/web

echo "==> [5/5] 校验产物 PE 头（OperatingSystemVersion 应为 6.1 = Win7）"
python3 - "${OUT}" <<'PY'
import struct, sys
d = open(sys.argv[1], 'rb').read()
pe = struct.unpack_from('<I', d, 0x3c)[0]
opt = pe + 4 + 20
maj, minr = struct.unpack_from('<HH', d, opt + 40)
print(f"OperatingSystemVersion = {maj}.{minr}  (6.1 = Windows 7 兼容)")
assert (maj, minr) == (6, 1), "版本标记异常，请检查 Go 版本是否为 1.20"
PY

echo "==> 完成：${OUT}"
echo "    用法：把 exe 放到目录，双击运行后浏览器访问 http://127.0.0.1:6688"
