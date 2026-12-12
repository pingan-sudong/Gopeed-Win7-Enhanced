//go:build windows

package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/GopeedLab/gopeed/cmd"
	"github.com/GopeedLab/gopeed/pkg/rest"
	"github.com/GopeedLab/gopeed/pkg/rest/model"
	"github.com/getlantern/systray"
)

//go:embed dist/*
var dist embed.FS

//go:embed icon.ico
var iconData []byte

//go:embed bundled_extensions
var bundledExtensions embed.FS

const (
	address = "127.0.0.1"
	port    = 6688
	appURL  = "http://127.0.0.1:6688"
)

func main() {
	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetIcon(iconData)
	systray.SetTitle("Gopeed")
	systray.SetTooltip("Gopeed 下载器 - Windows 7 桌面版")

	mOpen := systray.AddMenuItem("打开主窗口", "打开 Gopeed 下载管理界面")
	mAbout := systray.AddMenuItem("关于", "版本信息")
	mQuit := systray.AddMenuItem("退出", "退出 Gopeed")

	// 启动内嵌 Web 服务（含内置扩展自动安装）
	go startServer()

	// 等待服务就绪后打开应用窗口
	go func() {
		time.Sleep(2500 * time.Millisecond)
		openWindow()
	}()

	go func() {
		for {
			select {
			case <-mOpen.ClickedCh:
				openWindow()
			case <-mAbout.ClickedCh:
				systray.SetTooltip("Gopeed Win7 桌面版 - 已内置百度/夸克网盘扩展")
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func onExit() {
	// Web 服务随进程结束
}

func startServer() {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}

	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	dir := filepath.Dir(exe)
	storageDir := filepath.Join(dir, "storage")

	cfg := &model.StartConfig{
		Network:        "tcp",
		Address:        fmt.Sprintf("%s:%d", address, port),
		Storage:        model.StorageBolt,
		StorageDir:     storageDir,
		ProductionMode: true,
		WebEnable:      true,
		WebFS:          sub,
	}

	// cmd.Start 内部会初始化 rest.Downloader；异步等待其就绪后安装内置扩展
	go installBundledExtensions(storageDir)

	cmd.Start(cfg)
}

// installBundledExtensions 把内置的百度/夸克网盘扩展安装到 Gopeed。
// 用标记文件避免每次启动重复安装。
func installBundledExtensions(storageDir string) {
	// 等待 rest.Downloader 初始化完成
	for i := 0; i < 40; i++ {
		if rest.Downloader != nil {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if rest.Downloader == nil {
		return
	}

	marker := filepath.Join(storageDir, ".bundled_extensions_installed")
	if _, err := os.Stat(marker); err == nil {
		return // 已安装过，跳过
	}

	tmpRoot := filepath.Join(storageDir, ".bundled_tmp")
	if err := extractBundledExtensions(tmpRoot); err != nil {
		return
	}

	for _, name := range []string{"baidu", "quark"} {
		extDir := filepath.Join(tmpRoot, name)
		if _, err := os.Stat(filepath.Join(extDir, "manifest.json")); err != nil {
			continue
		}
		rest.Downloader.InstallExtensionByFolder(extDir, false)
	}

	os.MkdirAll(storageDir, 0755)
	os.WriteFile(marker, []byte("ok"), 0644)
	os.RemoveAll(tmpRoot)
}

// extractBundledExtensions 把 go:embed 内嵌的扩展释放到磁盘目录
func extractBundledExtensions(targetDir string) error {
	return fs.WalkDir(bundledExtensions, "bundled_extensions", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel("bundled_extensions", path)
		if err != nil {
			return err
		}
		dst := filepath.Join(targetDir, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(dst, 0755)
		}
		data, err := bundledExtensions.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0644)
	})
}

// openWindow 用系统浏览器的应用模式打开独立窗口（无地址栏，类似原生桌面程序）
func openWindow() {
	browsers := []struct {
		path string
		args []string
	}{
		{`C:\Program Files\Google\Chrome\Application\chrome.exe`, []string{"--app=" + appURL, "--window-size=1200,800"}},
		{`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`, []string{"--app=" + appURL, "--window-size=1200,800"}},
		{`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`, []string{"--app=" + appURL, "--window-size=1200,800"}},
		{`C:\Program Files\Microsoft\Edge\Application\msedge.exe`, []string{"--app=" + appURL, "--window-size=1200,800"}},
		{`C:\Program Files\Mozilla Firefox\firefox.exe`, []string{"--app=" + appURL}},
		{`C:\Program Files (x86)\Mozilla Firefox\firefox.exe`, []string{"--app=" + appURL}},
	}

	for _, b := range browsers {
		if _, err := os.Stat(b.path); err == nil {
			exec.Command(b.path, b.args...).Start()
			return
		}
	}

	// 未找到支持应用模式的浏览器，回退到系统默认浏览器
	exec.Command("rundll32", "url.dll,FileProtocolHandler", appURL).Start()
}
