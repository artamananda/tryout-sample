-- Halaman Informasi di web: dokumen terbaru (mis. formasi CPNS, informasi umum)
-- yang disimpan di Google Drive, dikelola dari CMS.
CREATE TABLE IF NOT EXISTS information_posts (
    information_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title          VARCHAR(150) NOT NULL,
    -- Kategori bebas, mis. "Formasi" atau "Informasi Umum".
    category       VARCHAR(60)  NOT NULL DEFAULT '',
    description    TEXT         NOT NULL DEFAULT '',
    -- Link dokumen (Google Drive atau URL https lain).
    link_url       TEXT         NOT NULL,
    link_label     VARCHAR(60)  NOT NULL DEFAULT '',
    -- Disematkan = selalu tampil paling atas.
    is_pinned      BOOLEAN      NOT NULL DEFAULT FALSE,
    is_published   BOOLEAN      NOT NULL DEFAULT TRUE,
    -- Tanggal yang ditampilkan ke peserta; urutan terbaru dulu.
    published_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS information_posts_list_idx ON information_posts (is_published, is_pinned DESC, published_at DESC);
