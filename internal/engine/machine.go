package engine

import (
	"context"
	"errors"
	"fmt"
	"github.com/gofrs/flock"
	"io"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type machine struct {
	Name, VMType               string
	Running, Starting, Rootful bool
}

func machineActions(machines []machine, platform string) ([]string, error) {
	for _, m := range machines {
		if m.Name != "gocker" {
			continue
		}
		if platform == "windows" && m.VMType != "" && !strings.EqualFold(m.VMType, "wsl") {
			return nil, errors.New("the existing gocker machine is not a WSL machine. No changes were made")
		}
		if m.Rootful {
			return nil, errors.New("the gocker machine is configured as rootful. Use a rootless connection")
		}
		if m.Running || m.Starting {
			return nil, nil
		}
		return []string{"start-vm"}, nil
	}
	return []string{"init", "start-vm"}, nil
}

func (e *Engine) connect(ctx context.Context, c Config, out io.Writer) error {
	if runtime.GOOS == "linux" {
		return errors.New("Linux uses native rootless Podman")
	}
	lock := flock.New(filepath.Join(e.dir, "machine.lock"))
	ok, err := lock.TryLock()
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("runtime setup is already in progress")
	}
	defer lock.Unlock()
	if err = prepareRuntime(ctx, out); err != nil {
		return err
	}
	var machines []machine
	if err = fetch(ctx, c, &machines, "machine", "list", "--format", "json"); err != nil {
		return fmt.Errorf("list local machines: %w", err)
	}
	actions, err := machineActions(machines, runtime.GOOS)
	if err != nil {
		return err
	}
	for _, a := range actions {
		if a == "init" {
			fmt.Fprintln(out, "Creating a rootless gocker machine…")
		} else {
			fmt.Fprintln(out, "Starting gocker…")
		}
		if err = e.Setup(ctx, a, out); err != nil {
			return fmt.Errorf("%s failed: %w. Check virtualization support and the runtime output above", a, err)
		}
	}
	fmt.Fprintln(out, "Checking the rootless runtime…")
	wait, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	for {
		info, err := probe(wait, c)
		if err == nil {
			fmt.Fprintf(out, "Connected to rootless Podman %s (%s/%s).\n", info.Version.Version, info.Host.OS, info.Host.Arch)
			return nil
		}
		select {
		case <-wait.Done():
			return fmt.Errorf("runtime not ready: %w", err)
		case <-time.After(1500 * time.Millisecond):
		}
	}
}
