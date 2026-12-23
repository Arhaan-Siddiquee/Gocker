package engine

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/zalando/go-keyring"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type Info struct {
	Version struct{ Version string }
	Host    struct {
		Security                struct{ Rootless bool }
		CPUs                    int
		MemTotal, MemFree       uint64
		Arch, OS, CgroupVersion string
	}
	Store struct {
		GraphRoot                         string
		GraphRootAllocated, GraphRootUsed uint64
	}
}

func binary() (string, error) {
	p, err := exec.LookPath("podman")
	if err == nil && filepath.IsAbs(p) {
		return p, nil
	}
	if runtime.GOOS == "darwin" {
		for _, s := range []string{"/opt/podman/bin/podman", "/opt/homebrew/bin/podman", "/usr/local/bin/podman"} {
			if _, err := os.Stat(s); err == nil {
				return s, nil
			}
		}
	}
	return "", errors.New("install Podman 4.9+ and restart Gocker to refresh PATH")
}
func invocation(ctx context.Context, c Config, args ...string) (*exec.Cmd, error) {
	if os.Geteuid() == 0 {
		return nil, errors.New("run Gocker as a regular user")
	}
	p, err := binary()
	if err != nil {
		return nil, err
	}
	if args[0] != "machine" {
		if runtime.GOOS == "linux" {
			if c.Storage != "" {
				args = append([]string{"--root", c.Storage, "--runroot", filepath.Join(c.Storage, "run")}, args...)
			}
			args = append([]string{"--remote=false"}, args...)
		} else {
			args = append([]string{"--connection", "gocker"}, args...)
		}
	}
	cmd := exec.CommandContext(ctx, p, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.WaitDelay = 3 * time.Second
	return cmd, nil
}

type tail struct{ b []byte }

func (w *tail) Write(p []byte) (int, error) {
	w.b = append(w.b, p...)
	if len(w.b) > 4096 {
		w.b = w.b[len(w.b)-4096:]
	}
	return len(p), nil
}
func run(cmd *exec.Cmd, out, diagnostics io.Writer) error {
	var last tail
	cmd.Stderr = io.MultiWriter(diagnostics, &last)
	cmd.Stdout = out
	if err := cmd.Run(); err != nil {
		if len(last.b) > 0 {
			return errors.New(strings.TrimSpace(string(last.b)))
		}
		return err
	}
	return nil
}
func fetch(ctx context.Context, c Config, dest any, args ...string) error {
	cmd, err := invocation(ctx, c, args...)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err = run(cmd, &buf, io.Discard); err != nil {
		return err
	}
	if s, ok := dest.(*string); ok {
		*s = buf.String()
		return nil
	}
	if err = json.Unmarshal(buf.Bytes(), dest); err != nil {
		return fmt.Errorf("%s response: %w", args[0], err)
	}
	return nil
}
func probe(ctx context.Context, c Config) (info Info, err error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	err = fetch(ctx, c, &info, "info", "--format", "json")
	if err != nil {
		return
	}
	if !info.Host.Security.Rootless {
		return info, errors.New("rootful runtime refused. Switch the gocker connection to rootless mode")
	}
	var major, minor int
	if _, err = fmt.Sscanf(info.Version.Version, "%d.%d", &major, &minor); err != nil || major < 4 || major == 4 && minor < 9 {
		return info, errors.New("Podman 4.9 or later required")
	}
	return info, nil
}
func (e *Engine) Setup(ctx context.Context, action string, out io.Writer) error {
	if runtime.GOOS == "linux" {
		return errors.New("Linux uses native rootless Podman")
	}
	var a []string
	switch action {
	case "init":
		a = []string{"machine", "init", "--rootful=false", "gocker"}
	case "start-vm":
		a = []string{"machine", "start", "gocker"}
	case "stop-vm":
		a = []string{"machine", "stop", "gocker"}
	default:
		return errors.New("unsupported machine operation")
	}
	cmd, err := invocation(ctx, Config{}, a...)
	if err != nil {
		return err
	}
	cmd.Stdout = out
	cmd.Stderr = out
	return cmd.Run()
}
func (e *Engine) Authenticate(ctx context.Context, host, user, token string, forget bool) error {
	if !registry.MatchString(host) {
		return errors.New("invalid registry hostname")
	}
	if forget {
		return keyring.Delete("Gocker", host)
	}
	if user == "" || token == "" || strings.ContainsAny(user, ":\n\r") || strings.ContainsAny(token, "\n\r") {
		return errors.New("enter username and token")
	}
	c, err := e.Config()
	if err != nil {
		return err
	}
	if _, err = probe(ctx, c); err != nil {
		return err
	}
	d, err := os.MkdirTemp("", "gocker-auth-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(d)
	cmd, err := invocation(ctx, c, "login", "--authfile", filepath.Join(d, "auth.json"), "--username", user, "--password-stdin", host)
	if err != nil {
		return err
	}
	cmd.Stdin = strings.NewReader(token + "\n")
	if err = run(cmd, io.Discard, io.Discard); err != nil {
		return err
	}
	return keyring.Set("Gocker", host, base64.StdEncoding.EncodeToString([]byte(user+":"+token)))
}
func credentials(a []string, c Config) ([]string, func(), error) {
	noop := func() {}
	if a[0] != "push" && a[0] != "pull" && a[0] != "build" {
		return a, noop, nil
	}
	host := c.Registry
	if a[0] != "build" {
		host, _, _ = strings.Cut(a[1], "/")
	}
	auth, err := keyring.Get("Gocker", host)
	if err != nil {
		return a, noop, nil
	}
	d, err := os.MkdirTemp("", "gocker-auth-")
	if err != nil {
		return nil, noop, err
	}
	cleanup := func() { os.RemoveAll(d) }
	file := filepath.Join(d, "auth.json")
	data, _ := json.Marshal(map[string]any{"auths": map[string]any{host: map[string]string{"auth": auth}}})
	if err = os.WriteFile(file, data, 0600); err != nil {
		cleanup()
		return nil, noop, err
	}
	return append([]string{a[0], "--authfile", file}, a[1:]...), cleanup, nil
}
func (e *Engine) Terminal(ctx context.Context, name string) (*exec.Cmd, error) {
	c, err := e.Config()
	if err != nil {
		return nil, err
	}
	a, err := (Request{Action: "exec", Name: name}).plan(c)
	if err != nil {
		return nil, err
	}
	if _, err = probe(ctx, c); err != nil {
		return nil, err
	}
	return invocation(ctx, c, a...)
}
func (e *Engine) Execute(ctx context.Context, q Request, out, stderr io.Writer) (err error) {
	c, err := e.Config()
	if err != nil {
		return err
	}
	if q.Action == "init" || q.Action == "start-vm" || q.Action == "stop-vm" {
		return e.Setup(ctx, q.Action, out)
	}
	a, err := q.plan(c)
	if err != nil {
		return err
	}
	if _, err = probe(ctx, c); err != nil {
		return err
	}
	switch q.Action {
	case "list", "images", "networks", "volumes", "stats", "disk", "inspect", "inspect-image", "inspect-volume", "inspect-network", "logs", "exec":
	default:
		defer func() {
			result := "Succeeded"
			if err != nil {
				result = "Failed"
			}
			if ctx.Err() != nil {
				result = "Cancelled"
			}
			if e2 := e.record(q, result); e2 != nil {
				fmt.Fprintln(stderr, "Activity log:", e2)
			}
		}()
	}
	a, cleanup, err := credentials(a, c)
	if err != nil {
		return err
	}
	defer cleanup()
	cmd, err := invocation(ctx, c, a...)
	if err != nil {
		return err
	}
	if q.Action == "exec" {
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	if q.Action == "pull" || q.Action == "push" || q.Action == "build" {
		cmd.Cancel = func() error {
			if runtime.GOOS == "windows" {
				return cmd.Process.Kill()
			}
			return cmd.Process.Signal(os.Interrupt)
		}
	}
	err = run(cmd, out, stderr)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

type Row map[string]any
type Snapshot struct {
	Version, Platform, Problem                         string
	Config                                             Config
	Info                                               Info
	Containers, Images, Networks, Volumes, Stats, Disk []Row
	History                                            []Record
	Warnings                                           []string
}

func (e *Engine) Snapshot(ctx context.Context) Snapshot {
	var err error
	s := Snapshot{Version: Version, Platform: runtime.GOOS}
	s.Config, err = e.Config()
	if err != nil {
		s.Problem = err.Error()
		return s
	}
	s.History, err = e.History()
	if err != nil {
		s.Warnings = append(s.Warnings, err.Error())
	}
	ctx, cancel := context.WithTimeout(ctx, 22*time.Second)
	defer cancel()
	s.Info, err = probe(ctx, s.Config)
	if err != nil {
		s.Problem = err.Error()
		return s
	}
	type result struct {
		action string
		err    error
	}
	done := make(chan result, 6)
	tasks := map[string]*[]Row{"list": &s.Containers, "images": &s.Images, "networks": &s.Networks, "volumes": &s.Volumes, "stats": &s.Stats, "disk": &s.Disk}
	for action, rows := range tasks {
		go func() {
			a, _ := (Request{Action: action}).plan(s.Config)
			err := fetch(ctx, s.Config, rows, a...)
			if err == nil && *rows == nil {
				*rows = []Row{}
			}
			done <- result{action, err}
		}()
	}
	for range tasks {
		r := <-done
		if r.err != nil {
			s.Warnings = append(s.Warnings, r.action+": "+r.err.Error())
		}
	}
	if len(s.Containers) > 0 {
		if err = details(ctx, s.Config, s.Containers); err != nil {
			s.Warnings = append(s.Warnings, "Container details: "+err.Error())
		}
	}
	if len(s.Volumes) > 0 {
		var usage string
		if err = fetch(ctx, s.Config, &usage, "system", "df", "--verbose"); err == nil {
			sizes := volumeUsage(usage)
			for _, v := range s.Volumes {
				v["Usage"] = sizes[fmt.Sprint(v["Name"])]
			}
		} else {
			s.Warnings = append(s.Warnings, "Volume usage: "+err.Error())
		}
	}
	return s
}
func volumeUsage(text string) map[string]string {
	sizes := map[string]string{}
	in := false
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, "VOLUME NAME") {
			in = true
			continue
		}
		fields := strings.Fields(l)
		if !in || len(fields) < 3 {
			continue
		}
		if _, err := strconv.Atoi(fields[1]); err == nil {
			sizes[fields[0]] = fields[2]
		}
	}
	return sizes
}

func details(ctx context.Context, c Config, rows []Row) error {
	for start := 0; start < len(rows); start += 64 {
		batch := rows[start:min(start+64, len(rows))]
		args := []string{"container", "inspect"}
		byID := map[string]Row{}
		for _, row := range batch {
			id, _ := row["Id"].(string)
			if id == "" {
				id, _ = row["ID"].(string)
			}
			if ident.MatchString(id) {
				args = append(args, id)
				byID[id] = row
			}
		}
		if len(byID) == 0 {
			continue
		}
		var data []struct {
			ID              string
			NetworkSettings struct {
				Networks map[string]struct{ IPAddress, GlobalIPv6Address string }
			}
			Mounts []struct {
				Name, Source, Destination string
				RW                        bool
			}
		}
		if err := fetch(ctx, c, &data, args...); err != nil {
			return err
		}
		for _, item := range data {
			row := byID[item.ID]
			if row == nil {
				continue
			}
			ips := map[string]string{}
			for key, v := range item.NetworkSettings.Networks {
				ips[key] = v.IPAddress
				if ips[key] == "" {
					ips[key] = v.GlobalIPv6Address
				}
			}
			row["Addresses"] = ips
			var names []string
			for _, m := range item.Mounts {
				if m.Name != "" {
					names = append(names, m.Name)
				}
			}
			row["Mounts"] = names
		}
	}
	return nil
}
