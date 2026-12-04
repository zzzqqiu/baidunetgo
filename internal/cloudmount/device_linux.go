//go:build linux

package cloudmount

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

const targetName = "文件管理器"

func attach(ctx context.Context, remoteURL string) (Local, error) {
	if _, err := exec.LookPath("gio"); err != nil {
		return Local{URL: remoteURL}, fmt.Errorf("未找到 gio，无法自动挂载；可手动连接 %s", remoteURL)
	}
	uri := davURI(remoteURL)
	out, err := exec.CommandContext(ctx, "gio", "mount", uri).CombinedOutput()
	if err != nil {
		return Local{Display: "BaiduNetGo", URL: remoteURL},
			fmt.Errorf("挂载云盘失败：%s", commandError(out, err))
	}
	return Local{Display: "BaiduNetGo", URL: uri}, nil
}

func detach(ctx context.Context, local Local) error {
	uri := local.URL
	if strings.HasPrefix(uri, "http://") {
		uri = davURI(uri)
	}
	if uri == "" {
		return nil
	}
	out, err := exec.CommandContext(ctx, "gio", "mount", "-u", uri).CombinedOutput()
	if err != nil {
		return fmt.Errorf("断开云盘失败：%s", commandError(out, err))
	}
	return nil
}

func open(ctx context.Context, local Local) error {
	uri := local.URL
	if strings.HasPrefix(uri, "http://") {
		uri = davURI(uri)
	}
	return exec.CommandContext(ctx, "gio", "open", uri).Run()
}

func davURI(remoteURL string) string {
	return "dav://" + strings.TrimPrefix(remoteURL, "http://")
}

func commandError(out []byte, err error) string {
	if text := strings.TrimSpace(string(out)); text != "" {
		return text
	}
	return err.Error()
}
