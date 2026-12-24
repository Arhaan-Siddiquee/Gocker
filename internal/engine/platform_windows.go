package engine

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	winreg "golang.org/x/sys/windows/registry"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

func installedPodman() (string, error) {
	for _, root := range []winreg.Key{winreg.LOCAL_MACHINE, winreg.CURRENT_USER} {
		key, err := winreg.OpenKey(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\podman.exe`, winreg.QUERY_VALUE)
		if err == nil {
			path, _, err := key.GetStringValue("")
			key.Close()
			if err == nil && filepath.IsAbs(path) && filepath.Base(path) == "podman.exe" {
				if _, err = os.Stat(path); err == nil {
					return path, nil
				}
			}
		}
	}
	for _, base := range []string{os.Getenv("ProgramFiles"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs")} {
		if !filepath.IsAbs(base) {
			continue
		}
		for _, sub := range []string{`RedHat\Podman`, "Podman", `RedHat\Podman\bin`} {
			p := filepath.Join(base, sub, "podman.exe")
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, nil
			}
		}
	}
	if dir, err := privateDir(); err == nil {
		path := filepath.Join(dir, "podman.exe")
		if st, err := os.Stat(path); err == nil && st.Mode().IsRegular() {
			return path, nil
		}
	}
	return "", errors.New("Podman is missing. Run setup to install it for Gocker")
}

func platformCommand(cmd *exec.Cmd) {
	cmd.Env = append(cmd.Env, "CONTAINERS_MACHINE_PROVIDER=wsl")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

func prerequisites(ctx context.Context) error {
	if windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("open Gocker in a standard Windows session, without Run as administrator")
	}
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	p := filepath.Join(dir, "wsl.exe")
	if _, err = os.Stat(p); err != nil {
		return errors.New("WSL is missing. Install WSL2 and restart Windows")
	}
	check, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(check, p, "--status")

	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		if check.Err() != nil {
			return fmt.Errorf("WSL status check: %w. Retry setup or run wsl --update", check.Err())
		}
		return fmt.Errorf("WSL is unavailable (%w). Choose Set up Gocker to enable it", err)
	}
	return nil
}

func prepareRuntime(ctx context.Context, out io.Writer) error {
	if err := prerequisites(ctx); err != nil {
		var status *exec.ExitError
		if !errors.As(err, &status) || ctx.Err() != nil {
			return err
		}
		dir, err := windows.GetSystemDirectory()
		if err != nil {
			return err
		}
		p := filepath.Join(dir, "wsl.exe")
		fmt.Fprintln(out, "Requesting Windows approval to enable WSL without a default distribution…")
		ptr := windows.StringToUTF16Ptr
		if err = windows.ShellExecute(0, ptr("runas"), ptr(p), ptr("--install --no-distribution"), ptr(dir), windows.SW_SHOWNORMAL); err != nil {
			return fmt.Errorf("Windows could not start WSL installation: %w", err)
		}
		return errors.New("finish the Windows WSL installation, restart if prompted, then run setup again")
	}
	return installClient(ctx, out)
}
