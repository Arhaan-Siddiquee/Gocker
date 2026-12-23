# Gocker status

**24 December 2026 · [v0.1.0-alpha.1](https://github.com/Arhaan-Siddiquee/Gocker/releases/tag/v0.1.0-alpha.1)** · [Site](https://gocker-desktop.vercel.app) · [Guides](https://gocker-desktop.vercel.app/docs)

- Shared Go engine, CLI and native Wails app use local rootless Podman. No Docker daemon. Race tests, vet, production web builds and responsive layout checks passed.
- [Ubuntu x64 GUI](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51410784892) passed pull, network and volume creation, run, metrics, live logs, interactive shell, build, restart persistence, CLI inspection and cleanup.
- [Native packages](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51410785131) passed Ubuntu 24.04 x64 and ARM64 install, runtime and launch checks. Windows x64 portable preview built and rejected elevated launch. Standard-user WebView2 and WSL2 remain unverified.
- [Release](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51411666744) publishes SHA-256 checksums and GitHub attestations. All six public downloads matched their checksums. macOS packages pending. No Windows signing certificate, Apple notarization, macOS VM or authenticated registry push verified.
