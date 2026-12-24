//go:build !windows

package engine

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
)

func platformCommand(cmd *exec.Cmd)                   {}
func prerequisites(context.Context) error             { return nil }
func prepareRuntime(context.Context, io.Writer) error { return nil }

func installedPodman() (string, error) {
	if runtime.GOOS == "darwin" {
		for _, s := range []string{"/opt/podman/bin/podman", "/opt/homebrew/bin/podman", "/usr/local/bin/podman"} {
			if _, err := os.Stat(s); err == nil {
				return s, nil
			}
		}
	}
	return "", errors.New("install Podman 4.9+ and restart Gocker to refresh PATH")
}
