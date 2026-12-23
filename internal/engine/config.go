package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/gofrs/flock"
)

var Version = "0.1.0-dev"

type Config struct {
	Storage, Registry, Appearance, Shell string
	CPUs                                 float64
	Memory, Font, Refresh                int
	Updates                              bool
}
type Record struct {
	At                     time.Time
	Action, Target, Result string
}
type Engine struct {
	dir string
	mu  sync.Mutex
}

func New() (*Engine, error) {
	path, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	path = filepath.Join(path, "gocker")
	if err = os.MkdirAll(path, 0700); err != nil {
		return nil, err
	}
	return &Engine{dir: path}, nil
}
func (e *Engine) locked(fn func() error) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	l := flock.New(filepath.Join(e.dir, "state.lock"))
	if err := l.Lock(); err != nil {
		return err
	}
	defer l.Unlock()
	return fn()
}
func (e *Engine) read(file string, out any) error {
	b, err := os.ReadFile(filepath.Join(e.dir, file))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}
func (e *Engine) save(file string, v any) error {
	f, err := os.CreateTemp(e.dir, ".writing-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(v)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(e.dir, file))
}
func (e *Engine) Config() (Config, error) {
	c := Config{Registry: "docker.io", Appearance: "Ocean", Shell: "/bin/sh", Font: 14, Refresh: 5}
	err := e.locked(func() error { return e.read("config.json", &c) })
	if err != nil {
		return c, fmt.Errorf("configuration: %w", err)
	}
	return c, c.Validate()
}
func limits(cpu float64, mem int) error {
	if cpu < 0 || cpu > 1024 || mem < 0 || mem > 1048576 || mem > 0 && mem < 6 {
		return errors.New("choose 0–1024 CPUs and 6–1048576 MiB memory, or 0 for no limit")
	}
	return nil
}
func (c Config) Validate() error {
	if !registry.MatchString(c.Registry) {
		return errors.New("use a registry hostname, optionally with a port")
	}
	if c.Storage != "" && (runtime.GOOS != "linux" || !filepath.IsAbs(c.Storage) || filepath.Clean(c.Storage) == "/") {
		return errors.New("select a dedicated absolute Linux storage path")
	}
	if c.Shell != "/bin/sh" && c.Shell != "/bin/bash" && c.Shell != "/bin/ash" {
		return errors.New("unsupported shell")
	}
	if c.Appearance != "Ocean" && c.Appearance != "Graphite" || c.Refresh < 2 || c.Refresh > 60 || c.Font < 10 || c.Font > 26 {
		return errors.New("invalid appearance, font or refresh interval")
	}
	return limits(c.CPUs, c.Memory)
}
func (e *Engine) Configure(c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	return e.locked(func() error { return e.save("config.json", c) })
}
func (e *Engine) History() (r []Record, err error) {
	err = e.locked(func() error { return e.read("activity.json", &r) })
	return
}
func (e *Engine) record(q Request, result string) error {
	target := q.Name
	if target == "" {
		target = q.Image
	}
	return e.locked(func() error {
		var a []Record
		if err := e.read("activity.json", &a); err != nil {
			return err
		}
		a = append([]Record{{time.Now().UTC(), q.Action, target, result}}, a...)
		return e.save("activity.json", a[:min(300, len(a))])
	})
}
