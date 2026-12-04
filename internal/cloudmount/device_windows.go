//go:build windows

package cloudmount

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const targetName = "Windows 资源管理器"

func attach(ctx context.Context, remoteURL string) (Local, error) {
	drive, err := freeDrive()
	if err != nil {
		return Local{URL: remoteURL}, err
	}
	out, err := exec.CommandContext(ctx, "net.exe", "use", drive+":", remoteURL, "/persistent:no").CombinedOutput()
	if err != nil {
		return Local{URL: remoteURL}, fmt.Errorf("映射盘符失败：%s", commandError(out, err))
	}
	return Local{Display: drive + ":", Path: drive + `:\`, URL: remoteURL}, nil
}

func freeDrive() (string, error) {
	for letter := 'Z'; letter >= 'D'; letter-- {
		root := string(letter) + `:\`
		if _, err := os.Stat(root); os.IsNotExist(err) {
			return string(letter), nil
		}
	}
	return "", fmt.Errorf("没有可用的盘符")
}

func detach(ctx context.Context, local Local) error {
	if local.Display == "" {
		return nil
	}
	out, err := exec.CommandContext(ctx, "net.exe", "use", local.Display, "/delete", "/y").CombinedOutput()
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
	return exec.CommandContext(ctx, "explorer.exe", target).Start()
}

func commandError(out []byte, err error) string {
	if text := strings.TrimSpace(string(out)); text != "" {
		return text
	}
	return err.Error()
}
