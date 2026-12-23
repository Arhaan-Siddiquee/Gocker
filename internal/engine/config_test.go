package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPreferencesAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	e := &Engine{dir: dir}
	c, err := e.Config()
	if err != nil {
		t.Fatal(err)
	}
	c.Shell = "/bin/ash"
	c.Refresh = 8
	c.Registry = "quay.io"
	c.Memory = 256
	c.Appearance = "Graphite"
	if err := e.Configure(c); err != nil {
		t.Fatal(err)
	}
	other := &Engine{dir: dir}
	if actual, err := other.Config(); err != nil || actual != c {
		t.Fatal(actual, err)
	}
	invalid := c
	invalid.Registry = "--insecure"
	if err := other.Configure(invalid); err == nil {
		t.Fatal("accepted invalid hostname")
	}
	if actual, err := e.Config(); err != nil || actual != c {
		t.Fatal("previous configuration lost", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Config(); err == nil {
		t.Fatal("silently reset corrupt configuration")
	}
}
func TestVolumeUsage(t *testing.T) {
	result := volumeUsage("Local Volumes space usage:\n\nVOLUME NAME   LINKS   SIZE\napp-data      1       256kB\n")
	if result["app-data"] != "256kB" {
		t.Fatal(result)
	}
}
