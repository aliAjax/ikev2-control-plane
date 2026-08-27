#!/bin/sh
set -eu
trap 'kill "$server_pid" 2>/dev/null || true' EXIT INT TERM
go run ./cmd/server -config configs/config.yaml >server.log 2>&1 & server_pid=$!
i=0
until curl -fsS http://127.0.0.1:19035/readyz >/dev/null 2>&1; do i=$((i+1)); [ "$i" -lt 50 ] || exit 1; sleep .1; done
go run ./cmd/peer-simulator -target 127.0.0.1:18335 >peer.json
curl -fsS -H 'Authorization: Bearer ike-dev-token' http://127.0.0.1:19035/v1/sas
echo "IKEv2 local workflow passed"
