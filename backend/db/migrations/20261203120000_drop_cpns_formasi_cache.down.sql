CREATE TABLE IF NOT EXISTS cpns_formasi_cache (
    cache_key   VARCHAR(50)  PRIMARY KEY,
    version     VARCHAR(32)  NOT NULL,
    row_count   INTEGER      NOT NULL DEFAULT 0,
    fetched_at  TIMESTAMPTZ  NOT NULL,
    payload     BYTEA        NOT NULL,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);
