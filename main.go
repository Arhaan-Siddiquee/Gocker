package main

import (
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Arhaan-Siddiquee/Gocker/internal/engine"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/mod/semver"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed all:web/dist
var assets embed.FS

type Desktop struct {
	ctx      context.Context
	e        *engine.Engine
	mu       sync.Mutex
	jobs     map[string]context.CancelFunc
	sessions map[string]*session
}
type Problem struct{ Operation, Message string }

func (d *Desktop) Snapshot() engine.Snapshot       { return d.e.Snapshot(d.ctx) }
func (d *Desktop) Configure(c engine.Config) error { return d.e.Configure(c) }
func (d *Desktop) Registry(host, user, password string, forget bool) error {
	ctx, cancel := context.WithTimeout(d.ctx, time.Minute)
	defer cancel()
	return d.e.Authenticate(ctx, host, user, password, forget)
}
func (d *Desktop) Pick(file bool) (string, error) {
	if file {
		return wr.OpenFileDialog(d.ctx, wr.OpenDialogOptions{Title: "Select a build file"})
	}
	return wr.OpenDirectoryDialog(d.ctx, wr.OpenDialogOptions{Title: "Select a local directory"})
}
func (d *Desktop) Open(page string) error {
	const repo = "https://github.com/Arhaan-Siddiquee/Gocker"
	url := map[string]string{"podman": "https://podman.io/docs/installation", "releases": repo + "/releases", "github": repo, "wsl": "https://learn.microsoft.com/windows/wsl/install"}[page]
	if url == "" {
		return errors.New("unknown link")
	}
	wr.BrowserOpenURL(d.ctx, url)
	return nil
}
func (d *Desktop) Update() (string, error) {
	ctx, cancel := context.WithTimeout(d.ctx, 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/Arhaan-Siddiquee/Gocker/releases/latest", nil)
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	if r.StatusCode == 404 {
		return "No stable release published", nil
	}
	if r.StatusCode != 200 {
		return "", errors.New(r.Status)
	}
	var result struct {
		Tag string `json:"tag_name"`
	}
	if err = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&result); err != nil {
		return "", err
	}
	if !semver.IsValid(result.Tag) {
		return "", errors.New("unrecognized release version")
	}
	if semver.Compare(result.Tag, "v"+engine.Version) > 0 {
		return "Update available · " + result.Tag, nil
	}
	return "Up to date", nil
}

type stream func([]byte)

func (w stream) Write(b []byte) (int, error) { w(b); return len(b), nil }
func (d *Desktop) Execute(id string, q engine.Request) *Problem {
	if id == "" || q.Action == "exec" {
		return &Problem{q.Action, "invalid task"}
	}
	d.mu.Lock()
	if _, ok := d.jobs[id]; ok || len(d.jobs) >= 8 {
		d.mu.Unlock()
		return &Problem{q.Action, "task limit reached"}
	}
	ctx, cancel := context.WithCancel(d.ctx)
	d.jobs[id] = cancel
	d.mu.Unlock()
	defer func() { cancel(); d.mu.Lock(); delete(d.jobs, id); d.mu.Unlock() }()
	w := stream(func(b []byte) { wr.EventsEmit(d.ctx, "output:"+id, base64.StdEncoding.EncodeToString(b)) })
	if err := d.e.Execute(ctx, q, w, w); err != nil {
		return &Problem{q.Action, err.Error()}
	}
	return nil
}
func (d *Desktop) Cancel(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if cancel := d.jobs[id]; cancel != nil {
		cancel()
	}
}

type terminal interface {
	io.ReadWriteCloser
	Resize(int, int) error
	Wait() error
}
type session struct {
	terminal
	mu sync.Mutex
}

func (d *Desktop) StartTerminal(id, name string, cols, rows int) error {
	if !dimensions(cols, rows) {
		return errors.New("invalid terminal size")
	}
	var cmd *exec.Cmd
	if name == "" {
		p, err := os.Executable()
		if err != nil {
			return err
		}
		exe := "gocker"
		if runtime.GOOS == "windows" {
			exe += ".exe"
		}
		cmd = exec.Command(filepath.Join(filepath.Dir(p), exe), "shell")
	} else {
		var err error
		cmd, err = d.e.Terminal(d.ctx, name)
		if err != nil {
			return err
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.sessions[id] != nil || len(d.sessions) >= 12 {
		return errors.New("terminal limit reached")
	}
	t, err := spawn(cmd, cols, rows)
	if err != nil {
		return err
	}
	s := &session{terminal: t}
	d.sessions[id] = s
	go func() {
		done := make(chan struct{})
		go func() {
			defer close(done)
			io.Copy(stream(func(b []byte) { wr.EventsEmit(d.ctx, "pty:"+id, base64.StdEncoding.EncodeToString(b)) }), t)
		}()
		t.Wait()
		select {
		case <-done:
		case <-time.After(200 * time.Millisecond):
		}
		d.CloseTerminal(id)
		wr.EventsEmit(d.ctx, "exit:"+id)
	}()
	return nil
}
func (d *Desktop) get(id string) *session { d.mu.Lock(); defer d.mu.Unlock(); return d.sessions[id] }
func (d *Desktop) Input(id, text string) error {
	s := d.get(id)
	if s == nil {
		return errors.New("terminal closed")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := io.WriteString(s, text)
	return err
}
func dimensions(c, r int) bool { return c > 0 && r > 0 && c < 2000 && r < 2000 }
func (d *Desktop) Resize(id string, cols, rows int) error {
	if s := d.get(id); s != nil && dimensions(cols, rows) {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.Resize(cols, rows)
	}
	return nil
}
func (d *Desktop) CloseTerminal(id string) {
	d.mu.Lock()
	s := d.sessions[id]
	delete(d.sessions, id)
	d.mu.Unlock()
	if s != nil {
		s.Close()
	}
}
func (d *Desktop) shutdown(ctx context.Context) {
	d.mu.Lock()
	for _, cancel := range d.jobs {
		cancel()
	}
	all := d.sessions
	d.sessions = map[string]*session{}
	d.mu.Unlock()
	for _, s := range all {
		s.Close()
	}
}
func main() {
	if elevated() {
		fmt.Fprintln(os.Stderr, "Run Gocker Desktop without elevation")
		os.Exit(1)
	}
	e, err := engine.New()
	if err != nil {
		panic(err)
	}
	d := &Desktop{e: e, jobs: map[string]context.CancelFunc{}, sessions: map[string]*session{}}
	root, _ := fs.Sub(assets, "web/dist")
	bg := options.NewRGB(10, 13, 17)
	if runtime.GOOS == "windows" {
		bg = options.NewRGBA(0, 0, 0, 0)
	}
	err = wails.Run(&options.App{
		Title: "Gocker Desktop", Width: 1340, Height: 860, MinWidth: 930, MinHeight: 650, BackgroundColour: bg,
		Frameless:   runtime.GOOS == "windows",
		Windows:     &windows.Options{WebviewIsTransparent: true, WindowIsTranslucent: true, BackdropType: windows.Acrylic},
		AssetServer: &assetserver.Options{Assets: root}, OnStartup: func(ctx context.Context) { d.ctx = ctx }, OnShutdown: d.shutdown,
		Bind: []interface{}{d}, ErrorFormatter: func(err error) any { return strings.TrimSpace(err.Error()) },
	})
	if err != nil {
		panic(err)
	}
}
