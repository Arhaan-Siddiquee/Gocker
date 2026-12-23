//go:build !windows

package main

import (
	"github.com/creack/pty"
	"os"
	"os/exec"
)

func elevated() bool { return os.Geteuid() == 0 }

type unixPTY struct {
	*os.File
	cmd *exec.Cmd
}

func spawn(cmd *exec.Cmd, c, r int) (terminal, error) {
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(c), Rows: uint16(r)})
	if err != nil {
		return nil, err
	}
	return &unixPTY{f, cmd}, nil
}
func (t *unixPTY) Resize(c, r int) error {
	return pty.Setsize(t.File, &pty.Winsize{Cols: uint16(c), Rows: uint16(r)})
}
func (t *unixPTY) Wait() error  { return t.cmd.Wait() }
func (t *unixPTY) Close() error { t.cmd.Process.Kill(); return t.File.Close() }
