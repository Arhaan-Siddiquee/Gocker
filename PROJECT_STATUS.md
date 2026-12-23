# Gocker status

**24 December 2026 · [v0.1.0-alpha.1](https://github.com/Arhaan-Siddiquee/Gocker/releases/tag/v0.1.0-alpha.1)** · [Site](https://gocker-desktop.vercel.app) · [Guides](https://gocker-desktop.vercel.app/docs)

- Shared Go engine, CLI and native Wails app use local rootless Podman. No Docker daemon. Race tests, vet, production web builds and responsive layout checks passed.
- [Ubuntu x64 GUI](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51410784892) passed pull, network and volume creation, run, metrics, live logs, interactive shell, build, restart persistence, CLI inspection and cleanup.
- [Native packages](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51410785131) passed Ubuntu 24.04 x64 and ARM64 install, runtime and launch checks. Windows x64 portable preview built and rejected elevated launch. Standard-user WebView2 and WSL2 remain unverified.
- [Release](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51411666744) publishes SHA-256 checksums and GitHub attestations. All six public downloads matched their checksums.
- [Private registry CI](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51412361795) rejected anonymous push and passed keychain sign-in, authenticated push and pull, and logout against a disposable TLS registry.
- macOS downloads are withheld. The Intel link fix awaits a hosted runner, and Apple silicon has not completed a native build. Mac VM integration and notarization remain unverified. The Windows preview is unsigned.
- Landing page compares Ubuntu x64 package downloads, VM requirements and published port defaults with Docker Desktop 4.103.0. No RAM or speed benchmark claimed.
- Windows alpha.2 in progress. Added per-user setup and uninstall, WSL checks, Podman discovery and a reusable desktop/CLI setup action. Native validation pending.
