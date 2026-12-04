package app

import (
	"testing"
	"time"
)

func TestCloudMountPageConnectsAndStops(t *testing.T) {
	a, tt, _ := signedIn(t)
	t.Cleanup(a.stopCloudMount)
	a.router.Push("/mount")
	waitFor(t, tt, "百度网盘 · 本机云盘")
	if err := tt.Click("连接到本机"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "测试盘")
	tt.Advance(300 * time.Millisecond)
	if a.cloud == nil || !a.settings.MountEnabled {
		t.Fatalf("cloud mount %v, enabled %v", a.cloud != nil, a.settings.MountEnabled)
	}
	if !tt.HasText("打开云盘") || !tt.HasText("WebDAV 地址") {
		t.Fatalf("connected controls missing; texts %q", tt.Texts())
	}
	save(t, tt, "cloud-mount")
	a.setCloudMount(false)
	if a.cloud != nil || a.settings.MountEnabled {
		t.Fatal("cloud mount did not stop")
	}
	tt.Advance(time.Second)
	if !tt.HasText("连接到本机") {
		t.Fatalf("disconnected controls missing; texts %q", tt.Texts())
	}
}
