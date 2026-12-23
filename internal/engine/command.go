package engine

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Request struct {
	Action, Name, Image, Network, Directory, File string
	Ports, Env, Args, Command                     []string
	Mounts                                        []Mount
	CPUs                                          float64
	Memory                                        int
}
type Mount struct {
	Source, Target string
	ReadOnly, Bind bool
}

var (
	ident    = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,254}$`)
	registry = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]*(:[0-9]{1,5})?$`)
	image    = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_./:-]*(@sha256:[a-f0-9]{64})?$`)
	variable = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
)

func imageName(s string, c Config) (string, error) {
	if !image.MatchString(s) || strings.Contains(s, "..") || strings.Contains(s, "://") {
		return "", errors.New("invalid image reference")
	}
	host, _, hasPath := strings.Cut(s, "/")
	if !hasPath || (!strings.ContainsAny(host, ".:") && host != "localhost") {
		s = c.Registry + "/" + s
	}
	return s, nil
}
func validNetwork(s string) bool {
	if !ident.MatchString(s) {
		return false
	}
	switch s {
	case "host", "bridge", "private", "default", "ns", "container", "slirp4netns", "pasta":
		return false
	}
	return true
}
func port(value string) (string, error) {
	p := strings.Split(value, ":")
	if len(p) != 2 {
		return "", errors.New("use HOST:CONTAINER, for example 8080:80")
	}
	for _, s := range p {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != s {
			return "", errors.New("port must be 1–65535")
		}
	}
	return net.JoinHostPort("127.0.0.1", p[0]) + ":" + p[1], nil
}
func (m Mount) arg() (string, error) {
	if !strings.HasPrefix(m.Target, "/") || strings.ContainsAny(m.Source+m.Target, ",\x00\n\r\"") || strings.Contains(m.Target, "..") {
		return "", errors.New("use an absolute container path without commas or parent components")
	}
	kind := "volume"
	if m.Bind {
		kind = "bind"
		if !filepath.IsAbs(m.Source) {
			return "", errors.New("bind source must be absolute")
		}
		if _, err := os.Stat(m.Source); err != nil {
			return "", err
		}
	} else if !ident.MatchString(m.Source) {
		return "", errors.New("invalid named volume")
	}
	v := "type=" + kind + ",source=" + m.Source + ",destination=" + m.Target
	if m.ReadOnly {
		v += ",ro"
	}
	return v, nil
}
func (q Request) plan(c Config) ([]string, error) {
	name := q.Name
	if name != "" && !ident.MatchString(name) && q.Action != "remove-image" && q.Action != "tag" && q.Action != "inspect-image" {
		return nil, errors.New("invalid name or ID")
	}
	switch q.Action {
	case "list":
		return []string{"ps", "-a", "--format", "json"}, nil
	case "images":
		return []string{"images", "--format", "json"}, nil
	case "networks":
		return []string{"network", "ls", "--format", "json"}, nil
	case "volumes":
		return []string{"volume", "ls", "--format", "json"}, nil
	case "stats":
		return []string{"stats", "--no-stream", "--format", "json"}, nil
	case "disk":
		return []string{"system", "df", "--format", "json"}, nil
	case "run", "create":
		img, err := imageName(q.Image, c)
		if err != nil {
			return nil, err
		}
		a := []string{q.Action, "--pull=never", "--security-opt=no-new-privileges"}
		if q.Action == "run" {
			a = append(a, "--detach")
		}
		if name != "" {
			a = append(a, "--name", name)
		}
		if q.Network != "" {
			if !validNetwork(q.Network) {
				return nil, errors.New("choose a named network or none")
			}
			a = append(a, "--network", q.Network)
		}
		if err := limits(q.CPUs, q.Memory); err != nil {
			return nil, err
		}
		cpu, mem := q.CPUs, q.Memory
		if cpu == 0 {
			cpu = c.CPUs
		}
		if mem == 0 {
			mem = c.Memory
		}
		if cpu > 0 {
			a = append(a, "--cpus", strconv.FormatFloat(cpu, 'f', -1, 64))
		}
		if mem > 0 {
			a = append(a, "--memory", strconv.Itoa(mem)+"m")
		}
		for _, p := range q.Ports {
			v, err := port(p)
			if err != nil {
				return nil, err
			}
			a = append(a, "--publish", v)
		}
		for _, m := range q.Mounts {
			v, err := m.arg()
			if err != nil {
				return nil, err
			}
			a = append(a, "--mount", v)
		}
		for _, kv := range q.Env {
			if !variable.MatchString(kv) {
				return nil, errors.New("environment requires KEY=value")
			}
			a = append(a, "--env", kv)
		}
		return append(append(a, img), q.Command...), nil
	case "pull", "push", "tag", "build":
		img, err := imageName(q.Image, c)
		if err != nil {
			return nil, err
		}
		switch q.Action {
		case "tag":
			if !image.MatchString(name) {
				return nil, errors.New("invalid source image")
			}
			return []string{"tag", name, img}, nil
		case "build":
			dir, err := filepath.Abs(q.Directory)
			if err != nil || q.Directory == "" {
				return nil, errors.New("select a build context")
			}
			dir, err = filepath.EvalSymlinks(dir)
			if err != nil {
				return nil, err
			}
			f := q.File
			if f == "" {
				f = "Dockerfile"
			}
			if !filepath.IsAbs(f) {
				f = filepath.Join(dir, f)
			}
			f, err = filepath.EvalSymlinks(f)
			if err != nil {
				return nil, err
			}
			rel, err := filepath.Rel(dir, f)
			if err != nil || !filepath.IsLocal(rel) {
				return nil, errors.New("Dockerfile must be inside the build context")
			}
			if st, err := os.Stat(f); err != nil || !st.Mode().IsRegular() {
				return nil, errors.New("select a regular Dockerfile")
			}
			a := []string{"build", "--tag", img, "--file", f}
			for _, arg := range q.Args {
				if !variable.MatchString(arg) {
					return nil, errors.New("build arguments require KEY=value")
				}
				a = append(a, "--build-arg", arg)
			}
			return append(a, dir), nil
		default:
			return []string{q.Action, img}, nil
		}
	}
	if name == "" {
		return nil, errors.New("a target is required")
	}
	switch q.Action {
	case "start", "stop", "restart", "kill", "rm":
		return []string{q.Action, name}, nil
	case "logs":
		return []string{"logs", "--tail=250", "--follow", name}, nil
	case "inspect":
		return []string{"container", "inspect", name}, nil
	case "inspect-image", "remove-image":
		if !image.MatchString(name) {
			return nil, errors.New("invalid image")
		}
		if q.Action == "remove-image" {
			return []string{"rmi", name}, nil
		}
		return []string{"image", "inspect", name}, nil
	case "inspect-network":
		return []string{"network", "inspect", name}, nil
	case "inspect-volume":
		return []string{"volume", "inspect", name}, nil
	case "create-volume":
		return []string{"volume", "create", name}, nil
	case "remove-volume":
		return []string{"volume", "rm", name}, nil
	case "create-network", "remove-network":
		if !validNetwork(name) || name == "none" {
			return nil, errors.New("reserved network name")
		}
		return []string{"network", map[bool]string{true: "create", false: "rm"}[q.Action == "create-network"], name}, nil
	case "connect", "disconnect":
		if !validNetwork(q.Network) || q.Network == "none" {
			return nil, errors.New("select a network")
		}
		return []string{"network", q.Action, q.Network, name}, nil
	case "exec":
		return []string{"exec", "-it", name, c.Shell}, nil
	}
	return nil, fmt.Errorf("unsupported operation %q", q.Action)
}
