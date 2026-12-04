//go:build darwin

package cloudmount

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const targetName = "访达"

func attach(ctx context.Context, remoteURL string) (Local, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Local{URL: remoteURL}, err
	}
	mountPoint := filepath.Join(home, "BaiduNetGo")
	if err := os.MkdirAll(mountPoint, 0o755); err != nil {
		return Local{URL: remoteURL}, err
	}
	out, err := exec.CommandContext(ctx, "mount_webdav", remoteURL, mountPoint).CombinedOutput()
	if err != nil {
		return Local{Display: "BaiduNetGo", Path: mountPoint, URL: remoteURL},
			fmt.Errorf("挂载云盘失败：%s", commandError(out, err))
	}
	return Local{Display: "BaiduNetGo", Path: mountPoint, URL: remoteURL}, nil
}

func detach(ctx context.Context, local Local) error {
	if local.Path == "" {
		return nil
	}
	out, err := exec.CommandContext(ctx, "diskutil", "unmount", local.Path).CombinedOutput()
	if err != nil {
		out, err = exec.CommandContext(ctx, "umount", local.Path).CombinedOutput()
	}
	if err != nil {
		return fmt.Errorf("断开云盘失败：%s", commandError(out, err))
	}
	return nil
}

func open(ctx context.Context, local Local) error {
	target := local.Path
	if target == "" {
		target = local.URL
	}
	return exec.CommandContext(ctx, "open", target).Run()
}

func commandError(out []byte, err error) string {
	if text := strings.TrimSpace(string(out)); text != "" {
		return text
	}
	return err.Error()
}
