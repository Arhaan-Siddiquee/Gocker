package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/Arhaan-Siddiquee/Gocker/internal/engine"
	"github.com/google/shlex"
	"golang.org/x/term"
	"os"
	"os/signal"
	"strings"
)

const help = `Gocker • local container management
  On Windows, setup may request WSL installation and download a verified Podman client.
  gocker doctor | version | shell | activity | setup | init | start-vm | stop-vm
  gocker list | images | networks | volumes | stats | disk
  gocker pull IMAGE | push IMAGE | tag SOURCE IMAGE | login HOST USER | logout HOST
  gocker create|run [--name NAME] [--network NAME] [--port 8080:80]
      [--env KEY=value] [--volume NAME:/path[:ro]] [--bind /dir:/path[:ro]]
      [--cpus 1] [--memory 256] IMAGE [COMMAND ...]
  gocker start|stop|restart|kill|rm|logs|exec|inspect CONTAINER
  gocker create-network|remove-network|inspect-network NAME
  gocker connect|disconnect NETWORK CONTAINER
  gocker create-volume|remove-volume|inspect-volume NAME
  gocker inspect-image|remove-image IMAGE
  gocker build [-f Dockerfile] [--arg KEY=value] -t IMAGE DIRECTORY
Memory in MiB. Ports bind to loopback. Pull before running. Use exit to close the console.`

func parse(args []string) (q engine.Request, err error) {
	if len(args) == 0 {
		return q, errors.New(help)
	}
	q.Action = args[0]
	args = args[1:]
	f := flag.NewFlagSet(q.Action, flag.ContinueOnError)
	many := func(p *[]string) func(string) error { return func(s string) error { *p = append(*p, s); return nil } }
	switch q.Action {
	case "create", "run":
		f.StringVar(&q.Name, "name", "", "container name")
		f.StringVar(&q.Network, "network", "", "network")
		f.Float64Var(&q.CPUs, "cpus", 0, "CPU limit")
		f.IntVar(&q.Memory, "memory", 0, "MiB")
		f.Func("port", "local:container", many(&q.Ports))
		f.Func("env", "key=value", many(&q.Env))
		for _, kind := range []string{"bind", "volume"} {
			f.Func(kind, "source:/target[:ro]", func(s string) error {
				v, ro := strings.CutSuffix(s, ":ro")
				i := strings.LastIndex(v, ":/")
				if i <= 0 {
					return errors.New("mount needs source:/target[:ro]")
				}
				q.Mounts = append(q.Mounts, engine.Mount{Bind: kind == "bind", Source: v[:i], Target: v[i+1:], ReadOnly: ro})
				return nil
			})
		}
		if err = f.Parse(args); err != nil {
			return
		}
		q.Image = f.Arg(0)
		if f.NArg() > 1 {
			q.Command = f.Args()[1:]
		}
		return
	case "build":
		f.StringVar(&q.File, "f", "Dockerfile", "Dockerfile relative to context")
		f.StringVar(&q.Image, "t", "", "target image")
		f.Func("arg", "key=value", many(&q.Args))
		if err = f.Parse(args); err != nil {
			return
		}
		if f.NArg() != 1 {
			return q, errors.New("build requires one context directory")
		}
		q.Directory = f.Arg(0)
		return
	case "connect", "disconnect", "tag":
		if len(args) != 2 {
			return q, errors.New("two arguments required")
		}
		if q.Action == "tag" {
			q.Name = args[0]
			q.Image = args[1]
		} else {
			q.Network = args[0]
			q.Name = args[1]
		}
		return
	case "list", "images", "networks", "volumes", "disk", "stats", "setup", "init", "start-vm", "stop-vm":
		if len(args) != 0 {
			err = errors.New("unexpected argument")
		}
		return
	}
	if len(args) != 1 {
		return q, errors.New("expected one target. Try gocker help")
	}
	if q.Action == "pull" || q.Action == "push" {
		q.Image = args[0]
	} else {
		q.Name = args[0]
	}
	return
}
func command(ctx context.Context, e *engine.Engine, a []string) error {
	if len(a) == 0 {
		a = []string{"help"}
	}
	switch a[0] {
	case "version", "--version":
		fmt.Println(engine.Version)
		return nil
	case "--help", "help", "-h":
		fmt.Println(help)
		return nil
	case "doctor":
		s := e.Snapshot(ctx)
		json.NewEncoder(os.Stdout).Encode(s)
		if s.Problem != "" {
			return errors.New(s.Problem)
		}
		return nil
	case "activity":
		h, err := e.History()
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(h)
	case "login":
		if len(a) != 3 {
			return errors.New("login HOST USER")
		}
		fmt.Print("Token: ")
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return err
		}
		return e.Authenticate(ctx, a[1], a[2], string(b), false)
	case "logout":
		if len(a) != 2 {
			return errors.New("logout HOST")
		}
		return e.Authenticate(ctx, a[1], "", "", true)
	}
	q, err := parse(a)
	if err != nil {
		return err
	}
	return e.Execute(ctx, q, os.Stdout, os.Stderr)
}
func main() {
	e, err := engine.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	a := os.Args[1:]
	if len(a) > 0 && a[0] == "shell" {
		fmt.Println("Gocker", engine.Version, "· Type help for commands or exit to close.")
		r := bufio.NewScanner(os.Stdin)
		for {
			fmt.Print("\033[36mgocker ›\033[0m ")
			if !r.Scan() {
				return
			}
			v, err := shlex.Split(r.Text())
			if err != nil {
				fmt.Println(err)
				continue
			}
			if len(v) > 0 && v[0] == "gocker" {
				v = v[1:]
			}
			if len(v) == 0 {
				continue
			}
			if v[0] == "exit" {
				return
			}
			ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
			err = command(ctx, e, v)
			cancel()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := command(ctx, e, a); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
