# Gocker

A native Wails workspace and standalone CLI for rootless Podman. Both use the same Go package, runtime store and local user state. No Docker daemon or hosted management API.

[Website](https://gocker-desktop.vercel.app) · [Documentation](https://gocker-desktop.vercel.app/docs) · [Project status](PROJECT_STATUS.md) · [Downloads](https://github.com/Arhaan-Siddiquee/Gocker/releases) · [Security](SECURITY.md)

![Gocker Desktop on Ubuntu with two running containers](site/public/overview.webp)

## Run a workload

On Windows x64, [install Gocker](https://gocker-desktop.vercel.app/download) and choose **Set up Gocker** or run `gocker setup` with the CLI on PATH. Alpha.3 reuses Podman or downloads a SHA-256 verified private copy. Windows may request approval to enable WSL and a restart. [Windows setup guide](https://gocker-desktop.vercel.app/docs#windows).

On Linux and macOS install the matching preview package or put the CLI on PATH with Podman 4.9+ installed. On macOS run `gocker init` once and `gocker start-vm`. Linux uses the current user's rootless runtime.

```sh
gocker doctor
gocker pull docker.io/library/alpine:3.21
gocker run --name demo docker.io/library/alpine:3.21 sleep 3600
gocker list
gocker exec demo
```

Type `exit`, then `gocker stop demo` and `gocker rm demo`. Run `gocker help` for syntax. The desktop shows the same resources in Containers.

## Build from source

Use Go 1.25.5+, Node 24 and a native Wails build environment. Ubuntu requires build-essential, pkg-config and libwebkit2gtk-4.1-dev. Windows uses WebView2. macOS uses Xcode Command Line Tools.

```sh
npm ci --prefix web
npm run build --prefix web
go test -race ./internal/... ./cmd/...
bash packaging/build.sh
npm ci --prefix site
npm run build --prefix site
```

Find binaries in `out/` and packages in `dist/`. Keep the CLI alongside the desktop binary for integrated CLI sessions. The static Astro output is in `site/dist/`. Only that directory goes to Vercel.

## Architecture

- `internal/engine` validates typed requests, invokes the runtime with explicit arguments and coordinates configuration and activity writes with per-user file locks. Linux selects local Podman. Windows and macOS select the named gocker machine.
- `cmd/gocker` provides the CLI. The root Go package binds the same engine to Wails with cancellable jobs, streaming output and PTY or ConPTY sessions.
- `web/` contains React, xterm.js and Tailwind. `shared/` holds branding and tokens used by the application and Astro documentation.
- `tests/` runs real workloads in disposable CI accounts. Use a fresh test account. Test resources have fixed names and ports.

No project-wide license has been selected. Dependencies retain their respective licenses.
