# Gocker status

**24 December 2026 · Pre-release.** Public repository. Installer verification in progress.

- Implemented shared rootless engine, CLI and ten desktop sections. Native Linux build, Windows cross-build, vet and local race tests passed.
- Linux CI passed real pulls, loopback HTTP, IPs, stats, volume protection, restart, logs, interactive PTY, build and cleanup.
- Native Ubuntu x64 window and resource discovery passed. Site deployed to https://gocker-desktop.vercel.app. [Native workflow](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51409387583) passed pull, create, stats, logs, xterm, build and CLI inspection. [Reopen test](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51410146308) passed.
- Live site, docs and native screenshots verified. [Package run](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51410785131) pending. WSL2 and macOS VM workflows still need host testing.
