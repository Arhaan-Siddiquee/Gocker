#!/usr/bin/env bash
set -euo pipefail
mkdir -p out/context out/screens
printf 'FROM docker.io/library/alpine:3.21\nARG FLAVOR\nLABEL flavor=$FLAVOR\n' >out/context/Dockerfile
sed "s|__CONTEXT__|$PWD/out/context|" tests/journey.js >web/dist/journey.js
sed -i 's|</body>|<script type="module" src="/journey.js"></script></body>|' web/dist/index.html
go build -tags desktop,production,webkit2_41 -o out/journey .
export WEBKIT_DISABLE_DMABUF_RENDERER=1
./out/journey &
pid=$!
trap 'kill "$pid" || true' EXIT
win=$(timeout 30 xdotool search --sync --onlyvisible --name "Gocker" | head -1)
for i in $(seq 1 150); do
  state=$(xdotool getwindowname "$win")
  if [[ "$state" != "${before:-}" ]]; then echo "$state"; fi
  before="$state"
  if [[ "$state" == 'Gocker Test type-shell' && -z "${typed:-}" ]]; then
    xdotool windowfocus "$win"
    xdotool type --delay 25 'echo term_verified | tr -d _'
    xdotool key Return
    typed=1
  fi
  if [[ "$state" == 'Gocker Test verified' ]]; then
    curl -fsS http://127.0.0.1:17893 | grep ui-ready
    ./out/gocker inspect ui-check | jq -e '.[0].NetworkSettings.Networks["ui-network"].IPAddress | length>0'
    ./out/gocker inspect-image localhost/ui-test:dev | jq -e '.[0].Labels.flavor == "gui" or .[0].Config.Labels.flavor == "gui"'
    kill "$pid"
    wait "$pid" || true
    ./out/gocker-desktop &
    pid=$!
    reopened=$(timeout 30 xdotool search --sync --onlyvisible --name 'Gocker Desktop' | head -1)
    sleep 7
    xdotool mousemove --window "$reopened" 105 164 click 1
    sleep 2
    import -window "$reopened" out/screens/reopened.png
    tesseract out/screens/reopened.png out/screens/reopened 2>/dev/null
    grep -Eiq 'ui.check|17893' out/screens/reopened.txt
    ./out/gocker stop ui-check
    ./out/gocker rm ui-check
    ./out/gocker remove-volume ui-storage
    ./out/gocker remove-network ui-network
    exit 0
  fi
  if [[ "$state" == *failed-* ]];then break;fi
  sleep 1
done
import -window "$win" out/screens/failure.png
tesseract out/screens/failure.png stdout 2>/dev/null
exit 1
