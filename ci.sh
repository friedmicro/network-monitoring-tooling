#!/usr/bin/env bash
set -euo pipefail

clone_args=(--depth 1)
if [[ -n "${BRANCH:-}" ]]; then
  clone_args+=(--branch "$BRANCH")
fi
git clone "${clone_args[@]}" http://git.friedmicro-lab.org/Homelab_Infra_Prod/network-monitoring-tooling.git src

# networkstatus poller.
./tools/build-dispatch add networkstatus 'cd src/network-status && CGO_ENABLED=0 go build -o /poller .'
./tools/build-dispatch add networkstatus '/tools/garage-upload.sh networkstatus service /poller >/dev/null'

# vmwatchdog.
./tools/build-dispatch add vmwatchdog 'cd src/vm-watchdog && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /vm-watchdog .'
./tools/build-dispatch add vmwatchdog '/tools/garage-upload.sh vmwatchdog service /vm-watchdog >/dev/null'

./tools/build-dispatch start networkstatus
./tools/build-dispatch start vmwatchdog
./tools/build-dispatch wait networkstatus
./tools/build-dispatch wait vmwatchdog

./docker.sh networkstatus service "${BRANCH:-}" "${NAMESPACE:-}"
./docker.sh vmwatchdog service "${BRANCH:-}" "${NAMESPACE:-}"

if [[ -z "${BRANCH:-}" ]]; then
  ./tools/pkgbuild --url http://192.168.1.75:9001 network-monitoring-tooling
  ./tools/pkgbuild --url http://192.168.1.75:9001 kuma-add-monitor
fi
