# IKEv2 protocol notes

The service accepts IKEv2 version 2 messages on UDP 18335 (production deployments normally bind UDP 500) and NAT-T packets with the four-byte non-ESP marker on UDP 4500. The decoder validates the 28-byte header, datagram length, exchange, SPIs, payload chaining, critical payloads and internal lengths.

The simulator performs a real `IKE_SA_INIT`, receives and returns a `COOKIE` challenge, negotiates P-256/AES-GCM/PRF-SHA256, sends PSK `IKE_AUTH`, creates a Child SA with narrowed traffic selectors, repeats a message ID to test cached retransmission, creates another Child SA with `REKEY_SA`, and sends an empty INFORMATIONAL DPD.

Half-open SAs are quota limited. Duplicate responses are bounded by TTL. Concurrent rekey coordination is per-SPI. The simulated ESP path validates framing, installed SPI and a 64-packet sliding replay window. The kernel installer is an explicit replaceable interface and intentionally reports unavailable in this user-space build.

