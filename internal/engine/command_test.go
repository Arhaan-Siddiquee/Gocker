package engine

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestPlan(t *testing.T) {
	c := Config{Registry: "docker.io"}
	q := Request{Action: "run", Image: "nginx:alpine", Command: []string{"sh", "-c", "echo $HOME"}, Ports: []string{"8080:80"}, Env: []string{"A=x y"}, Mounts: []Mount{{Source: "data", Target: "/srv", ReadOnly: true}}}
	a, err := q.plan(c)
	if err != nil || !strings.Contains(strings.Join(a, "|"), "127.0.0.1:8080:80|--mount|type=volume,source=data,destination=/srv,ro|--env|A=x y|docker.io/nginx:alpine|sh|-c|echo $HOME") {
		t.Fatal(a, err)
	}
	for _, bad := range []Request{
		{Action: "rm", Name: "--all"}, {Action: "pull", Image: "--help"}, {Action: "tag", Name: "-a", Image: "ok"}, {Action: "run", Image: "app", Network: "host"},
		{Action: "run", Image: "x", Env: []string{"SSH_AUTH_SOCK"}}, {Action: "create", Image: "x", Ports: []string{"0.0.0.0:80:80"}},
		{Action: "create", Image: "x", Ports: []string{"70000:80"}}, {Action: "create", Image: "x", Memory: -1},
		{Action: "run", Image: "x", Mounts: []Mount{{Source: "/etc", Target: "/data"}}}, {Action: "exec", Name: "--privileged"},
	} {
		if a, err := bad.plan(c); err == nil {
			t.Errorf("accepted %v", a)
		}
	}
}
func TestContextBoundary(t *testing.T) {
	dir := t.TempDir()
	outer := filepath.Join(t.TempDir(), "Dockerfile")
	os.WriteFile(outer, []byte("FROM scratch"), 0600)
	if err := os.Symlink(outer, filepath.Join(dir, "Dockerfile")); err != nil {
		t.Skip(err)
	}
	if _, err := (Request{Action: "build", Directory: dir, Image: "demo"}).plan(Config{}); err == nil {
		t.Fatal("followed external Dockerfile")
	}
}
func TestAtomicState(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e := &Engine{dir: dir}
			if err := e.record(Request{Action: "build", Args: []string{"KEY=secret"}}, "ok"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	h, err := (&Engine{dir: dir}).History()
	if err != nil || len(h) != 12 {
		t.Fatal(len(h), err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "activity.json"))
	if strings.Contains(string(b), "secret") {
		t.Fatal("sensitive args persisted")
	}
}
