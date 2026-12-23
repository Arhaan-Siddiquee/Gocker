package engine

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
)

func TestPrivateRegistry(t *testing.T) {
	file := os.Getenv("GOCKER_TEST_TOKEN_FILE")
	if file == "" {
		t.Skip("use tests/registry.sh on an isolated runner")
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	e := &Engine{dir: t.TempDir()}
	const host = "localhost:15135"
	if err = e.Authenticate(ctx, host, "local-test", strings.TrimSpace(string(b)), false); err != nil {
		t.Fatal(err)
	}
	defer keyring.Delete("Gocker", host)
	for _, action := range []string{"push", "pull"} {
		if err = e.Execute(ctx, Request{Action: action, Image: host + "/gocker:test"}, io.Discard, io.Discard); err != nil {
			t.Fatal(action, err)
		}
	}
	if err = e.Authenticate(ctx, host, "", "", true); err != nil {
		t.Fatal(err)
	}
	if _, err = keyring.Get("Gocker", host); err == nil {
		t.Fatal("logout did not remove token")
	}
}
