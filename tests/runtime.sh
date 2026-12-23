#!/usr/bin/env bash
set -euo pipefail
mkdir -p out
test -x out/gocker || go build -o out/gocker ./cmd/gocker
g="$PWD/out/gocker"
"$g" doctor
"$g" pull docker.io/library/alpine:3.21
"$g" pull docker.io/library/busybox:1.37
trap 'podman ps -a; podman logs gocker-check || true' ERR
"$g" create-volume demo-data
"$g" create-network demo-net
"$g" run --name gocker-check --volume demo-data:/data --network demo-net --port 17891:8080 --env MESSAGE=ready --memory 128 --cpus 1 docker.io/library/busybox:1.37 sh -c 'echo "$MESSAGE" | tee /data/index.html; exec httpd -f -p 8080 -h /data'
curl -fsS --retry 6 --retry-delay 1 --retry-connrefused http://127.0.0.1:17891/ | grep ready
"$g" stats
"$g" inspect gocker-check | jq -e '.[0].NetworkSettings.Networks["demo-net"].IPAddress | length > 0'
"$g" doctor | tee out/health.json | jq -e '.Containers | length > 0'
jq '{Containers,Stats,Volumes,Warnings}' out/health.json
if "$g" remove-volume demo-data; then exit 1; fi
"$g" restart gocker-check
timeout 4 "$g" logs gocker-check >out/logs || test "$?" = 124
grep ready out/logs
printf 'echo GOC_KER | tr -d _\nexit\n' | timeout 15 script -qec "$g exec gocker-check" /dev/null >out/tty
grep GOCKER out/tty
mkdir -p out/context
printf 'FROM docker.io/library/alpine:3.21\nARG FLAVOR\nLABEL flavor=$FLAVOR\n' >out/context/Dockerfile
"$g" build -t localhost/check:dev --arg FLAVOR=local out/context
"$g" inspect-image localhost/check:dev | jq -e '.[0].Labels.flavor == "local" or .[0].Config.Labels.flavor == "local"'
"$g" stop gocker-check
"$g" rm gocker-check
"$g" remove-network demo-net
"$g" remove-volume demo-data
"$g" remove-image localhost/check:dev
