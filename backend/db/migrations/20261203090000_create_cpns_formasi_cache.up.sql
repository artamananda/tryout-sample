-- Cache data formasi CPNS dari API SSCASN BKN (sumbernya ±55 MB). Backend mengolahnya
-- menjadi data ringkas dan menyimpannya di sini, supaya restart server atau BKN yang
-- sedang down tidak membuat halaman formasi kosong.
CREATE TABLE IF NOT EXISTS cpns_formasi_cache (
    cache_key   VARCHAR(50)  PRIMARY KEY,
    -- Sidik data: berubah hanya bila isi formasi berubah.
    version     VARCHAR(32)  NOT NULL,
    row_count   INTEGER      NOT NULL DEFAULT 0,
    fetched_at  TIMESTAMPTZ  NOT NULL,
    -- Snapshot hasil olahan (JSON, gzip).
    payload     BYTEA        NOT NULL,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);
