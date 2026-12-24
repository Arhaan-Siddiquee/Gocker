# Gocker status

**24 December 2026 · [Windows alpha.2](https://github.com/Arhaan-Siddiquee/Gocker/releases/tag/v0.1.0-alpha.2) · [Ubuntu alpha.1](https://github.com/Arhaan-Siddiquee/Gocker/releases/tag/v0.1.0-alpha.1)** · [Site](https://gocker-desktop.vercel.app) · [Guides](https://gocker-desktop.vercel.app/docs)

- Shared Go engine, CLI and native Wails app use local rootless Podman. No Docker daemon. Race tests, vet, production web builds and responsive layout checks passed.
- [Windows x64 CI](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51516327567) passed per-user install, desktop launch, CLI and uninstall on Windows Server 2025. Rootless Podman 6.2.1 on WSL2 passed repeated setup, BusyBox pull, network, volume, HTTP port forwarding, stats, inspect, cleanup and VM stop. Windows 11 hardware remains untested.
- [Windows alpha.2 release](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51517296107) includes provenance and SHA-256 checksums. The public installer, ZIP and CLI matched the checksums. The packaged CLI matches the standalone binary.
- [Ubuntu x64 GUI](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51410784892) passed pull, network and volume creation, run, metrics, live logs, interactive shell, build, restart persistence, CLI inspection and cleanup.
- [Native packages](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51410785131) passed Ubuntu 24.04 x64 and ARM64 install, runtime and launch checks.
- [Ubuntu and portable alpha.1 release](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51411666744) publishes SHA-256 checksums and GitHub attestations. All six public downloads matched their checksums.
- [Private registry CI](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51412361795) rejected anonymous push and passed keychain sign-in, authenticated push and pull, and logout against a disposable TLS registry.
- macOS downloads are withheld. The Intel link fix awaits a hosted runner, and Apple silicon has not completed a native build. Mac VM integration and notarization remain unverified. The Windows preview is unsigned.
- Landing page compares Ubuntu x64 package downloads, VM requirements and published port defaults with Docker Desktop 4.103.0. No RAM or speed benchmark claimed.
- Windows alpha.3 in validation. Setup requests WSL through Windows and fetches a checksum-pinned private Podman client when missing.
