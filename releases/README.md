# Releases 成品说明

## 为什么成品不放在 git 仓库里

- 编译后的 `Gopeed.exe` 约 45MB，二进制不适合纳入 git 版本管理。
- 规范做法是用 **GitHub Releases** 发布成品（本目录的 `Gopeed-Win7-x64.exe` 即待发布文件）。

## 发布步骤

1. 在 GitHub 仓库页面右侧点击 **Releases** → **Create a new release**
2. 填写版本号，例如 `v1.0.0-win7`
3. 上传本目录下的 `Gopeed-Win7-x64.exe`（可再打个 zip）
4. 发布说明可复制 [README.md](../README.md) 的"使用方法"部分

## 校验

发布前建议校验产物（确认 Win7 兼容 + GUI 子系统）：

```bash
python3 - <<'PY'
import struct
d = open('Gopeed-Win7-x64.exe', 'rb').read()
pe = struct.unpack_from('<I', d, 0x3c)[0]
opt = pe + 4 + 20
maj, minr = struct.unpack_from('<HH', d, opt + 40)
subsys = struct.unpack_from('<H', d, opt + 68)[0]
print(f"OSVersion={maj}.{minr} (期望 6.1=Win7)  Subsystem={subsys} (期望 2=GUI)")
PY
```

期望输出：`OSVersion=6.1  Subsystem=2`。
