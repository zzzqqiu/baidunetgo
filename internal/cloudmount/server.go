// Package cloudmount exposes a signed-in Baidu Netdisk as a local WebDAV
// drive. The server stays on the loopback interface and every address holds
// a random token, so other computers cannot reach the mounted files.
package cloudmount

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path"
	"sort"
	"strings"
	"time"

	"golang.org/x/net/webdav"

	"github.com/pengstem/baidunetgo/internal/baidu"
	"github.com/pengstem/baidunetgo/internal/remote"
)

// Source is the part of a netdisk client the mounted filesystem uses.
type Source interface {
	remote.Source
	List(context.Context, string, baidu.Order) ([]baidu.File, error)
	Mkdir(context.Context, string) error
	Rename(context.Context, string, string) error
	MoveAs(context.Context, []string, []string, string) error
	Delete(context.Context, []string) error
	Upload(context.Context, string, string, int, func(int64, int64), *baidu.UploadState, func(baidu.UploadState)) error
}

// Server is a loopback WebDAV endpoint over one netdisk account.
type Server struct {
	ln  net.Listener
	srv *http.Server
	url string
}

// Start serves src on a random loopback port.
func Start(src Source, uploadParallel int) (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	tokenBytes := make([]byte, 24)
	if _, err := rand.Read(tokenBytes); err != nil {
		ln.Close()
		return nil, err
	}
	token := hex.EncodeToString(tokenBytes)
	prefix := "/dav/" + token + "/"
	handler := &webdav.Handler{
		Prefix:     prefix,
		FileSystem: &fileSystem{src: src, uploadParallel: max(1, uploadParallel)},
		LockSystem: webdav.NewMemLS(),
	}
	mux := http.NewServeMux()
	mux.Handle(prefix, handler)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodOptions {
			http.NotFound(w, r)
			return
		}
		setDAVHeaders(w)
		w.WriteHeader(http.StatusOK)
	})
	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	s := &Server{
		ln:  ln,
		srv: server,
		url: "http://" + ln.Addr().String() + prefix,
	}
	go server.Serve(ln)
	return s, nil
}

func setDAVHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Allow", "OPTIONS, GET, HEAD, POST, DELETE, PROPFIND, PROPPATCH, MKCOL, COPY, MOVE, LOCK, UNLOCK, PUT")
	h.Set("DAV", "1, 2")
	h.Set("MS-Author-Via", "DAV")
}

// URL returns the unguessable local WebDAV address.
func (s *Server) URL() string { return s.url }

// Close stops the endpoint.
func (s *Server) Close() error { return s.srv.Close() }

type fileSystem struct {
	src            Source
	uploadParallel int
}

func (f *fileSystem) Mkdir(ctx context.Context, name string, _ os.FileMode) error {
	p := clean(name)
	if p == "/" {
		return fs.ErrExist
	}
	return netdiskError(f.src.Mkdir(ctx, p))
}

func (f *fileSystem) OpenFile(ctx context.Context, name string, flag int, _ os.FileMode) (webdav.File, error) {
	p := clean(name)
	info, err := f.stat(ctx, p)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	writing := flag&(os.O_WRONLY|os.O_RDWR) != 0
	if writing {
		if p == "/" {
			return nil, fs.ErrPermission
		}
		if info != nil && info.IsDir() {
			return nil, fs.ErrExist
		}
		tmp, err := os.CreateTemp("", "baidunetgo-mount-*")
		if err != nil {
			return nil, err
		}
		return &davFile{
			fs:      f,
			ctx:     ctx,
			name:    p,
			info:    info,
			tmp:     tmp,
			tmpPath: tmp.Name(),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	file := &davFile{fs: f, ctx: ctx, name: p, info: info}
	if info.IsDir() {
		entries, err := f.readDir(ctx, p)
		if err != nil {
			return nil, err
		}
		file.entries = entries
	}
	return file, nil
}

func (f *fileSystem) RemoveAll(ctx context.Context, name string) error {
	p := clean(name)
	if p == "/" {
		return fs.ErrPermission
	}
	return netdiskError(f.src.Delete(ctx, []string{p}))
}

func (f *fileSystem) Rename(ctx context.Context, oldName, newName string) error {
	oldPath, newPath := clean(oldName), clean(newName)
	if oldPath == "/" || newPath == "/" {
		return fs.ErrPermission
	}
	if path.Dir(oldPath) == path.Dir(newPath) {
		return netdiskError(f.src.Rename(ctx, oldPath, path.Base(newPath)))
	}
	return netdiskError(f.src.MoveAs(ctx, []string{oldPath}, []string{path.Base(newPath)}, path.Dir(newPath)))
}

func (f *fileSystem) Stat(ctx context.Context, name string) (fs.FileInfo, error) {
	return f.stat(ctx, clean(name))
}

func (f *fileSystem) stat(ctx context.Context, name string) (fs.FileInfo, error) {
	if name == "/" {
		return nodeInfo{name: "BaiduNetGo", mode: fs.ModeDir | 0o755, modified: time.Unix(0, 0)}, nil
	}
	parent := path.Dir(name)
	files, err := f.src.List(ctx, parent, baidu.Order{By: "name"})
	if err != nil {
		return nil, netdiskError(err)
	}
	base := path.Base(name)
	for _, file := range files {
		if file.Name == base {
			return infoOf(file), nil
		}
	}
	return nil, fs.ErrNotExist
}

func (f *fileSystem) readDir(ctx context.Context, name string) ([]fs.FileInfo, error) {
	files, err := f.src.List(ctx, name, baidu.Order{By: "name"})
	if err != nil {
		return nil, netdiskError(err)
	}
	sort.SliceStable(files, func(i, j int) bool {
		if files[i].IsDir != files[j].IsDir {
			return files[i].IsDir
		}
		return files[i].Name < files[j].Name
	})
	out := make([]fs.FileInfo, len(files))
	for i, file := range files {
		out[i] = infoOf(file)
	}
	return out, nil
}

func infoOf(file baidu.File) fs.FileInfo {
	mode := fs.FileMode(0o644)
	if file.IsDir {
		mode = fs.ModeDir | 0o755
	}
	return nodeInfo{
		name:     file.Name,
		size:     file.Size,
		mode:     mode,
		modified: time.Unix(file.Mtime, 0),
	}
}

type nodeInfo struct {
	name     string
	size     int64
	mode     fs.FileMode
	modified time.Time
}

func (n nodeInfo) Name() string       { return n.name }
func (n nodeInfo) Size() int64        { return n.size }
func (n nodeInfo) Mode() fs.FileMode  { return n.mode }
func (n nodeInfo) ModTime() time.Time { return n.modified }
func (n nodeInfo) IsDir() bool        { return n.mode.IsDir() }
func (n nodeInfo) Sys() any           { return nil }

type davFile struct {
	fs   *fileSystem
	ctx  context.Context
	name string
	info fs.FileInfo

	entries []fs.FileInfo
	entry   int
	remote  *remote.File

	tmp     *os.File
	tmpPath string
	closed  bool
}

func (f *davFile) Read(p []byte) (int, error) {
	if f.info == nil || f.info.IsDir() {
		return 0, fs.ErrInvalid
	}
	if f.remote == nil {
		f.remote = remote.Open(f.ctx, f.fs.src, baidu.Expired, f.name, f.info.Size())
	}
	return f.remote.Read(p)
}

func (f *davFile) Seek(offset int64, whence int) (int64, error) {
	if f.info == nil || f.info.IsDir() {
		return 0, fs.ErrInvalid
	}
	if f.remote == nil {
		f.remote = remote.Open(f.ctx, f.fs.src, baidu.Expired, f.name, f.info.Size())
	}
	return f.remote.Seek(offset, whence)
}

func (f *davFile) Readdir(count int) ([]fs.FileInfo, error) {
	if f.info == nil || !f.info.IsDir() {
		return nil, fs.ErrInvalid
	}
	left := len(f.entries) - f.entry
	if left == 0 {
		if count <= 0 {
			return nil, nil
		}
		return nil, io.EOF
	}
	if count <= 0 || count > left {
		count = left
	}
	out := append([]fs.FileInfo(nil), f.entries[f.entry:f.entry+count]...)
	f.entry += count
	return out, nil
}

func (f *davFile) Stat() (fs.FileInfo, error) {
	if f.info != nil {
		return f.info, nil
	}
	return nodeInfo{name: path.Base(f.name), mode: 0o644, modified: time.Now()}, nil
}

func (f *davFile) Write(p []byte) (int, error) {
	if f.tmp == nil {
		return 0, fs.ErrPermission
	}
	return f.tmp.Write(p)
}

func (f *davFile) Close() error {
	if f.closed {
		return nil
	}
	f.closed = true
	if f.remote != nil {
		f.remote.Close()
	}
	if f.tmp == nil {
		return nil
	}
	closeErr := f.tmp.Close()
	remove := func() { os.Remove(f.tmpPath) }
	if closeErr != nil {
		remove()
		return closeErr
	}
	err := f.fs.src.Upload(f.ctx, f.tmpPath, f.name, f.fs.uploadParallel, nil, nil, nil)
	remove()
	return netdiskError(err)
}

func clean(name string) string {
	return path.Clean("/" + strings.TrimPrefix(name, "/"))
}

func netdiskError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, baidu.ErrExists) {
		return fs.ErrExist
	}
	var api *baidu.APIError
	if errors.As(err, &api) {
		switch api.Errno {
		case -8:
			return fs.ErrExist
		case -9, 31066:
			return fs.ErrNotExist
		}
	}
	return err
}
