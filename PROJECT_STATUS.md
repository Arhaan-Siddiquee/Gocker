# Gocker status

**24 December 2026** · [v0.1.0-alpha.5](https://github.com/Arhaan-Siddiquee/Gocker/releases/tag/v0.1.0-alpha.5) · [Website](https://gocker-desktop.vercel.app) · [Guides](https://gocker-desktop.vercel.app/docs)

- Desktop and CLI share a local rootless Podman engine. Windows has an integrated title bar and acrylic on supported systems. Both desktop platforms have edge-to-edge layouts, Ctrl+K navigation, a collapsible inspector and reduced-motion support.
- [Ubuntu GUI](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51558075200) covers keyboard navigation, pull, network, volume, run, metrics, logs, terminal, build, restart and cleanup. [Package tests](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51558075258) exercise Ubuntu 24.04 x64 and ARM64.
- [Windows Server 2025](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51558075220) covers per-user install, launch, uninstall, verified Podman download, repeated setup, BusyBox, localhost HTTP and cleanup. The installer is unsigned. Windows 11 acrylic rendering, native window gestures and enabling WSL through UAC and reboot remain unverified.
- Both macOS jobs passed build and launch checks. Downloads await VM testing and notarization.
- The website includes a browser simulation, Ubuntu CI screenshots, platform filters and a versioned Ubuntu x64 comparison. Tested from 320 to 1440 px. Package sizes exclude dependencies.
- [Release verification](https://github.com/Arhaan-Siddiquee/Gocker/actions/runs/51558908542) passed. All seven public files matched their checksums. The portable CLI matched the standalone binary.
