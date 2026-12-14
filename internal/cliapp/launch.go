package cliapp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func desktopPath() (string, error) {
	path := strings.TrimSpace(os.Getenv("OPSBOX_APP"))
	if path == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		raw, err := os.ReadFile(filepath.Join(base, "opsbox", "desktop.path"))
		if err != nil {
			return "", errors.New("未记录桌面应用路径，请先运行一次新版 opsbox，或将 OPSBOX_APP 设为其可执行文件的绝对路径")
		}
		path = strings.TrimSpace(string(raw))
	}
	if !filepath.IsAbs(path) {
		return "", errors.New("opsbox 启动路径必须是绝对路径")
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("找不到 opsbox 程序 %q，请运行一次新位置的应用或更新 OPSBOX_APP", path)
	}
	return path, nil
}

func discoverOrStart(ctx context.Context) (string, error) {
	if base, err := discover(ctx); err == nil {
		return base, nil
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	path, err := desktopPath()
	if err != nil {
		return "", err
	}
	return startDesktop(ctx, path)
}

func startDesktop(ctx context.Context, path string) (string, error) {
	app := exec.Command(path, "--from-cli")
	app.Dir = filepath.Dir(path)
	if err := app.Start(); err != nil {
		return "", fmt.Errorf("启动 opsbox 失败: %w", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- app.Wait() }()
	ready, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	for ready.Err() == nil {
		if base := probePort(ready, readDiscoveryPort()); base != "" {
			return base, nil
		}
		select {
		case err := <-exited:
			if err != nil {
				return "", fmt.Errorf("opsbox 启动后异常退出: %w", err)
			}
		case <-ready.Done():
		case <-time.After(150 * time.Millisecond):
		}
		if base, err := discover(ready); err == nil {
			return base, nil
		}
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return "", errors.New("启动 opsbox 后 20 秒内本地服务未就绪，请查看 opsbox 日志")
}
