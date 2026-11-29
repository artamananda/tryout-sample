-- Testimoni landing page (sebelumnya ditulis di web/src/constants/data.json).
-- Hanya membuat tabel; data awal diisi terpisah lewat SQL.
CREATE TABLE IF NOT EXISTS testimonials (
    testimonial_id    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Akun peserta pemberi testimoni (opsional). Nama, foto, dan lencana
    -- diambil dari akun ini.
    user_id           UUID REFERENCES users (user_id) ON DELETE SET NULL,
    name              VARCHAR(100) NOT NULL,
    subtext           VARCHAR(150) NOT NULL DEFAULT '',
    message           TEXT         NOT NULL,
    -- URL foto. Kosong = pakai foto profil akun yang terhubung.
    photo_url         TEXT         NOT NULL DEFAULT '',
    sort_order        INTEGER      NOT NULL DEFAULT 0,
    is_published      BOOLEAN      NOT NULL DEFAULT TRUE,
    -- TRUE = ditulis sendiri oleh peserta dari web, bukan oleh admin.
    -- Testimoni peserta baru tampil setelah disetujui admin.
    submitted_by_user BOOLEAN      NOT NULL DEFAULT FALSE,
    -- Kapan admin terakhir meninjau. NULL pada testimoni peserta = menunggu persetujuan.
    reviewed_at       TIMESTAMPTZ,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Satu akun hanya punya satu testimoni.
CREATE UNIQUE INDEX IF NOT EXISTS testimonials_user_id_key ON testimonials (user_id) WHERE user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS testimonials_published_order_idx ON testimonials (is_published, sort_order);
