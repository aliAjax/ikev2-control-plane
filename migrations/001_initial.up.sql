CREATE TABLE peer_versions (id BIGSERIAL PRIMARY KEY, peer_id TEXT NOT NULL, auth_method TEXT NOT NULL, enabled BOOLEAN NOT NULL, max_sas INTEGER NOT NULL, version BIGINT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE UNIQUE INDEX peer_versions_latest ON peer_versions(peer_id, version);
CREATE TABLE selector_versions (version BIGSERIAL PRIMARY KEY, name TEXT NOT NULL, local_selectors JSONB NOT NULL, remote_selectors JSONB NOT NULL, enabled BOOLEAN NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE address_leases (identity TEXT PRIMARY KEY, address INET NOT NULL UNIQUE, issued_at TIMESTAMPTZ NOT NULL, expires_at TIMESTAMPTZ NOT NULL, generation BIGINT NOT NULL);
CREATE TABLE security_audit (id BIGSERIAL PRIMARY KEY, actor TEXT NOT NULL, action TEXT NOT NULL, peer_id TEXT, detail JSONB NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE INDEX security_audit_peer_created ON security_audit(peer_id, created_at DESC);

