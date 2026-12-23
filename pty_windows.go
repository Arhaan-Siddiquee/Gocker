package main

import (
	"context"
	"github.com/UserExistsError/conpty"
	"golang.org/x/sys/windows"
	"os/exec"
)

func elevated() bool { return windows.GetCurrentProcessToken().IsElevated() }

type winPTY struct{ *conpty.ConPty }

func spawn(cmd *exec.Cmd, c, r int) (terminal, error) {
	t, err := conpty.Start(windows.ComposeCommandLine(cmd.Args), conpty.ConPtyDimensions(c, r), conpty.ConPtyEnv(cmd.Environ()))
	if err != nil {
		return nil, err
	}
	return &winPTY{t}, nil
}
func (t *winPTY) Wait() error { _, err := t.ConPty.Wait(context.Background()); return err }
