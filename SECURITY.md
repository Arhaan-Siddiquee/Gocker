# Security

Please use GitHub private vulnerability reporting when enabled. If unavailable, ask the maintainer for a private channel without publishing sensitive details. Do not attach credentials, full container inspection data or home directories.

Gocker is preview software. It requires a non-elevated desktop and rootless Podman 4.9 or newer. Install security updates for the runtime, guest OS and webview. Run only trusted images and build contexts. CPU and memory defaults are not a security boundary. Bind mounts expose host data and the workload can communicate over its network.

The registry token goes to Podman over standard input and to the OS credential store. A temporary private auth file is removed on return. Forced termination can leave a temporary file behind. Avoid passing secrets through process arguments, environment entries or image layers. Gocker activity stores operation, target, time and outcome, never the command payload.

The website serves static resources. No cloud service controls containers. Only GitHub release checks and explicitly requested network operations need external connectivity.

On Windows, explicit setup can request elevation for the system WSL installer only. Gocker runs under the current user. When Podman is absent, setup checks the official Windows client ZIP against the SHA-256 digest pinned in the application before extracting three named executables into a private, versioned directory. Keep Gocker updated to receive new pins. A system Podman installation on PATH takes precedence and needs its own updates.
