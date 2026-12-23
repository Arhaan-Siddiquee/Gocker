#!/usr/bin/env bash
set -euo pipefail
[[ "${GITHUB_ACTIONS:-}" == true && "${RUNNER_ENVIRONMENT:-}" == github-hosted ]] || { echo "Requires a disposable GitHub runner"; exit 1; }
dir=$(mktemp -d)
host=localhost:15135
mkdir -p "$dir/certs" "$dir/auth" "$HOME/.config/containers/certs.d/$host"
trap 'test -z "${cid:-}" || podman rm -f "$cid" >/dev/null 2>&1 || true; rm -f "$HOME/.config/containers/certs.d/$host/ci.crt"; rm -rf "$dir"' EXIT
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -keyout "$dir/certs/key.pem" -out "$dir/certs/cert.pem" -subj '/CN=localhost' -addext 'subjectAltName=DNS:localhost,IP:127.0.0.1' 2>/dev/null
cp "$dir/certs/cert.pem" "$HOME/.config/containers/certs.d/$host/ci.crt"
openssl rand -hex 20 >"$dir/token"
htpasswd -iBc "$dir/auth/htpasswd" local-test <"$dir/token"
cid=$(podman run -d --name gocker-ci-registry -p 127.0.0.1:15135:5000 \
  --volume "$dir/certs:/certs:ro" --volume "$dir/auth:/auth:ro" \
  -e REGISTRY_HTTP_TLS_CERTIFICATE=/certs/cert.pem -e REGISTRY_HTTP_TLS_KEY=/certs/key.pem \
  -e REGISTRY_AUTH=htpasswd -e REGISTRY_AUTH_HTPASSWD_REALM=local -e REGISTRY_AUTH_HTPASSWD_PATH=/auth/htpasswd \
  docker.io/library/registry:2.8.3)
test "$(curl -sS --retry 8 --retry-delay 1 --retry-connrefused --cacert "$dir/certs/cert.pem" -o /dev/null -w '%{http_code}' https://localhost:15135/v2/)" = 401
go build -o out/gocker ./cmd/gocker
out/gocker pull docker.io/library/alpine:3.21
out/gocker tag docker.io/library/alpine:3.21 "$host/gocker:test"
if out/gocker push "$host/gocker:test"; then echo 'Anonymous push unexpectedly accepted'; exit 1; fi
export GOCKER_TEST_TOKEN_FILE="$dir/token"
dbus-run-session -- bash -ec '
  printf "%s" "$(openssl rand -hex 18)" | gnome-keyring-daemon --unlock --components=secrets
  go test -count=1 -run ^TestPrivateRegistry$ ./internal/engine
'
