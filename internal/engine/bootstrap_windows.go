package engine

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"golang.org/x/sys/windows"
)

const podVersion = "6.2.1"
const podURL = "https://github.com/podman-container-tools/podman/releases/download/v" + podVersion + "/podman-remote-release-windows_amd64.zip"
const podDigest = "a42468966997bade4e161b8a5aac96f757f4f88e5d5aa8a4ccaa4e3c089bd55d"

func privateDir() (string, error) {
	root, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "Gocker", "runtime", "podman-"+podVersion), nil
}

func installClient(ctx context.Context, out io.Writer) error {
	if _, err := binary(); err == nil {
		return nil
	}
	if runtime.GOARCH != "amd64" {
		return errors.New("automatic Podman installation requires Windows x64")
	}
	dest, err := privateDir()
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Downloading Podman "+podVersion+" from GitHub (32 MB)…")
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, podURL, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("download Podman: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download Podman: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 40<<20))
	if err != nil {
		return err
	}
	if err = unpackClient(data, dest); err != nil {
		return fmt.Errorf("install Podman: %w", err)
	}
	fmt.Fprintln(out, "Podman verified and installed for Gocker.")
	return nil
}

func unpackClient(data []byte, dest string) error {
	if fmt.Sprintf("%x", sha256.Sum256(data)) != podDigest {
		return errors.New("Podman download failed SHA-256 verification, retry setup")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	parent := filepath.Dir(dest)
	if err = os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for _, name := range []string{"podman.exe", "gvproxy.exe", "win-sshproxy.exe"} {
		src, err := z.Open("podman-" + podVersion + "/usr/bin/" + name)
		if err != nil {
			return err
		}
		defer src.Close()
		f, err := os.OpenFile(filepath.Join(stage, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
		if err != nil {
			return err
		}
		_, err = io.Copy(f, src)
		if err = errors.Join(err, f.Close()); err != nil {
			return err
		}
	}
	return os.Rename(stage, dest)
}
