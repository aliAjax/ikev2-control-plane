#!/bin/sh
set -eu
base="${ADMIN_URL:-http://127.0.0.1:19035}"
token="${ADMIN_TOKEN:-ike-dev-token}"
curl -fsS "$base/healthz"
curl -fsS "$base/readyz"
curl -fsS -H "Authorization: Bearer $token" "$base/v1/sas"
curl -fsS -H "Authorization: Bearer $token" "$base/v1/child-sas"
curl -fsS -H "Authorization: Bearer $token" "$base/v1/policies/current"
curl -fsS "$base/metrics" | grep ike_packets_total
echo "control-plane smoke passed"

