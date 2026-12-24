package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRejectUnverifiedClient(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "client")
	if err := unpackClient([]byte("corrupt"), dir); err == nil {
		t.Fatal("accepted corrupt download")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("published unverified client")
	}
}
