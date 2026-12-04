package cloudmount

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"testing"

	"github.com/pengstem/baidunetgo/internal/baidu"
	"github.com/pengstem/baidunetgo/internal/fakepan"
)

func TestWebDAVReadsAndWritesTheNetdisk(t *testing.T) {
	fake := fakepan.New()
	t.Cleanup(fake.Close)
	src := baidu.OpenAt(baidu.Credentials{BDUSS: "fake", UID: 1}, fake.URL)
	server, err := Start(src, 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Close() })

	body := `<?xml version="1.0" encoding="utf-8"?>
<propfind xmlns="DAV:"><prop><displayname/><resourcetype/><getcontentlength/><getlastmodified/></prop></propfind>`
	resp := davRequest(t, server.URL(), "PROPFIND", "", strings.NewReader(body), map[string]string{"Depth": "1"})
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusMultiStatus {
		t.Fatalf("PROPFIND status %s: %s", resp.Status, data)
	}
	for _, want := range []string{"照片", "文档", "README.md"} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("PROPFIND lacks %q: %s", want, data)
		}
	}

	resp = davRequest(t, server.URL(), "GET", "文档/读我.txt", nil, map[string]string{"Range": "bytes=0-15"})
	data, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent || !bytes.HasPrefix(data, []byte("BaiduNetGo")) {
		t.Fatalf("GET status %s, body %q", resp.Status, data)
	}

	resp = davRequest(t, server.URL(), "PUT", "挂载上传.txt", strings.NewReader("hello from the mounted drive"), nil)
	data, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		t.Fatalf("PUT status %s: %s", resp.Status, data)
	}
	if got := string(fake.Data("/挂载上传.txt")); got != "hello from the mounted drive" {
		t.Fatalf("uploaded content %q", got)
	}

	resp = davRequest(t, server.URL(), "MKCOL", "挂载目录", nil, nil)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || !fake.Exists("/挂载目录") {
		t.Fatalf("MKCOL status %s", resp.Status)
	}

	destination := davURL(server.URL(), "挂载目录/改名后.txt")
	resp = davRequest(t, server.URL(), "MOVE", "挂载上传.txt", nil, map[string]string{"Destination": destination})
	data, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		t.Fatalf("MOVE status %s: %s", resp.Status, data)
	}
	if fake.Exists("/挂载上传.txt") || !fake.Exists("/挂载目录/改名后.txt") {
		t.Fatal("MOVE did not move the file")
	}

	resp = davRequest(t, server.URL(), "DELETE", "挂载目录/改名后.txt", nil, nil)
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || fake.Exists("/挂载目录/改名后.txt") {
		t.Fatalf("DELETE status %s", resp.Status)
	}
}

func TestWebDAVKeepsTheRootTokenPrivate(t *testing.T) {
	fake := fakepan.New()
	t.Cleanup(fake.Close)
	server, err := Start(baidu.OpenAt(baidu.Credentials{BDUSS: "fake", UID: 1}, fake.URL), 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Close() })

	resp, err := http.Get(strings.TrimSuffix(server.URL(), "/") + "/../")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusMultiStatus {
		t.Fatal("the netdisk is reachable without its token")
	}
}

func davRequest(t *testing.T, base, method, name string, body io.Reader, headers map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, davURL(base, name), body)
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func davURL(base, name string) string {
	if name == "" {
		return base
	}
	u, err := url.Parse(base)
	if err != nil {
		panic(err)
	}
	u.Path = path.Join(u.Path, name)
	return u.String()
}
