-- Galeri dan Tim TELISIK di landing page (sebelumnya ditulis di
-- web/src/constants/data.json). Hanya membuat tabel; data awal diisi lewat SQL.
CREATE TABLE IF NOT EXISTS gallery_items (
    gallery_id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Judul kegiatan, tampil di foto dan sebagai teks alternatif gambar.
    title        VARCHAR(150) NOT NULL,
    -- URL foto di bucket (folder gallery/).
    image_url    TEXT         NOT NULL DEFAULT '',
    sort_order   INTEGER      NOT NULL DEFAULT 0,
    is_published BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS gallery_items_order_idx ON gallery_items (is_published, sort_order);

CREATE TABLE IF NOT EXISTS team_members (
    member_id    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         VARCHAR(100) NOT NULL,
    -- Peran, mis. "Founder, Mentor Lead" atau "Mentor".
    job          VARCHAR(100) NOT NULL DEFAULT '',
    university   VARCHAR(150) NOT NULL DEFAULT '',
    -- URL foto di bucket (folder team/). Kosong = foto default.
    photo_url    TEXT         NOT NULL DEFAULT '',
    sort_order   INTEGER      NOT NULL DEFAULT 0,
    is_published BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS team_members_order_idx ON team_members (is_published, sort_order);
