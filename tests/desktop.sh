#!/usr/bin/env bash
set -euo pipefail
mkdir -p out/screens
g="$PWD/out/gocker"
"$g" create-network workspace
"$g" create-volume web-data
"$g" pull docker.io/library/alpine:3.21
"$g" pull docker.io/library/busybox:1.37
"$g" run --name web-server --port 17892:8080 --network workspace --volume web-data:/data docker.io/library/busybox:1.37 sh -c 'echo ready > /data/index.html; exec httpd -f -p 8080 -h /data'
"$g" run --name worker --network workspace docker.io/library/alpine:3.21 sh -c 'echo ready; sleep 900'
"$g" doctor | jq '{Containers,Stats,Volumes,Warnings}'
export WEBKIT_DISABLE_DMABUF_RENDERER=1
./out/gocker-desktop &
pid=$!
trap 'kill "$pid" || true' EXIT
win=$(timeout 35 xdotool search --sync --onlyvisible --name 'Gocker Desktop' | head -1)
capture(){
 sleep 6
 import -window "$win" "out/screens/$1.png"
 tesseract "out/screens/$1.png" "out/screens/$1" 2>/dev/null
 cat "out/screens/$1.txt"
}
capture overview
xdotool mousemove --window "$win" 105 195 click 1
capture containers
grep -iq 'Gocker' out/screens/overview.txt
grep -iq 'worker' out/screens/containers.txt
