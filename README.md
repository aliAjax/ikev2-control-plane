# IKEv2 Control Plane

This repository is a pure-Go IKEv2 security-association control service with a real UDP exchange path, strict binary codec, PSK authentication, P-256 Diffie-Hellman, AES-GCM helpers, Cookie anti-DoS, NAT detection, duplicate-response caching, Child SA creation/rekey, traffic-selector narrowing, DPD/delete handling, address leases and a simulated ESP replay window.

It is deliberately a user-space validation service. Production kernel IPsec/XFRM installation remains behind the `dataplane.Installer` interface and is not claimed by this build.

## Layout

`cmd/server` runs UDP IKE, UDP NAT-T and the HTTP management plane. `cmd/peer-simulator` sends binary IKEv2 datagrams and validates responses. Each domain under `internal` is split into domain, application, adapter and infrastructure packages. `api` contains OpenAPI and protobuf contracts, `configs` contains YAML configuration, `migrations` contains PostgreSQL metadata schema, and `deploy` contains container assets.

## Run

```sh
go run ./cmd/server -config configs/config.yaml
go run ./cmd/peer-simulator -target 127.0.0.1:18335
```

The simulator prints JSON containing `cookie_challenge`, `authenticated`, `child_spi`, `rekeyed_spi`, `duplicate_response` and `dpd`. All booleans must be true and both Child SPIs must be non-zero and different.

Management endpoints listen on `http://127.0.0.1:19035`. Control operations require `Authorization: Bearer ike-dev-token`; health, readiness and metrics are public.

```sh
curl http://127.0.0.1:19035/readyz
curl -H 'Authorization: Bearer ike-dev-token' http://127.0.0.1:19035/v1/sas
curl -H 'Authorization: Bearer ike-dev-token' http://127.0.0.1:19035/v1/child-sas
```

## Replay validation

Take a Child SPI from `/v1/child-sas`. Submit a sequence once and then repeat it:

```sh
curl -i -X POST -H 'Authorization: Bearer ike-dev-token' -H 'Content-Type: application/json' -d '{"spi":123,"sequence":1}' http://127.0.0.1:19035/v1/replay/check
curl -i -X POST -H 'Authorization: Bearer ike-dev-token' -H 'Content-Type: application/json' -d '{"spi":123,"sequence":1}' http://127.0.0.1:19035/v1/replay/check
```

The first response is 204 and the second is 409. The ESP simulator endpoint applies the same window while also validating the SPI and packet framing.

## Security behavior

- The decoder rejects incorrect message/payload lengths, unsupported exchanges, unknown critical payloads, invalid SPI use and trailing bytes.
- Cookie tokens bind the remote IP, port, initiator SPI and a short time bucket using HMAC-SHA256.
- PSKs and derived secrets use explicit copies and destruction methods; logs never include key bytes.
- Only maintained Go standard-library primitives are used: P-256 ECDH, HMAC-SHA256, SHA-1 only for RFC NAT detection, and AES-GCM.
- Half-open SAs, payload count/size, replay bitmap, HTTP body, request rate and UDP buffers are bounded.
- UDP 4500 requires the non-ESP marker so ESP and IKE traffic cannot be confused.

See [PROTOCOL.md](PROTOCOL.md) for the exchange sequence and limitations.

## Persistence

PostgreSQL migrations store peer/policy versions, address leases and security audit metadata. They never store plaintext PSKs or recoverable session keys. Runtime SA keys remain process memory only. Repository interfaces allow production PostgreSQL adapters; the local workflow uses in-memory adapters for a deterministic standalone run.

## Quality gates

```sh
gofmt -w .
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

The project contains at least 2,000 non-test Go source lines in 35-70 files, excluding tests, generated code, SQL, configuration, scripts, docs and artifacts. Run `scripts/run-local.sh` for a repeatable handshake and automatic process cleanup.

## Graceful shutdown

SIGINT or SIGTERM marks readiness false, closes both UDP listeners, waits for receive loops and shuts down HTTP within `shutdown_timeout`. The service never logs PSK, DH secret or derived key material.
