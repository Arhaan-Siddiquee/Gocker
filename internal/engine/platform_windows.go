package engine

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	winreg "golang.org/x/sys/windows/registry"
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
	return "", errors.New("Podman for Windows is missing. Install it with the WSL provider, then test the connection again")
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
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, p, "--status")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("WSL status check failed (%v). Enable WSL2 and Virtual Machine Platform, restart, then run wsl --update", err)
	}
	return nil
}
