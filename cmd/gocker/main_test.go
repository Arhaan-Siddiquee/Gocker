package main

import (
	"reflect"
	"testing"

	"github.com/Arhaan-Siddiquee/Gocker/internal/engine"
)

func TestRunArguments(t *testing.T) {
	q, err := parse([]string{"run", "--name", "demo", "--port", "8090:80", "--env", "X=hello world", "--volume", "data:/srv:ro", "--bind", "C:\\project:/source", "alpine", "sh", "-c", "echo $X"})
	if err != nil {
		t.Fatal(err)
	}
	want := engine.Request{Action: "run", Name: "demo", Image: "alpine", Ports: []string{"8090:80"}, Env: []string{"X=hello world"}, Mounts: []engine.Mount{{Source: "data", Target: "/srv", ReadOnly: true}, {Source: "C:\\project", Target: "/source", Bind: true}}, Command: []string{"sh", "-c", "echo $X"}}
	if !reflect.DeepEqual(q, want) {
		t.Fatalf("unexpected run request: %+v", q)
	}
}
func TestArity(t *testing.T) {
	for _, args := range [][]string{{"rm"}, {"images", "extra"}, {"tag", "one"}, {"disconnect", "network"}, {"build", "-t", "app", "foo", "bar"}, {"run", "--volume", "invalid", "alpine"}} {
		if _, err := parse(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}
