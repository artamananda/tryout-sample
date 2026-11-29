-- Alamat halaman informasi yang mudah dibaca, mis. /informasi/rincian-formasi-cpns-2026,
-- menggantikan id (UUID) di link. Informasi yang sudah ada diberi slug dari judulnya.
ALTER TABLE information_posts ADD COLUMN IF NOT EXISTS slug VARCHAR(100);

WITH base AS (
    SELECT information_id, created_at,
           COALESCE(NULLIF(trim(BOTH '-' FROM left(regexp_replace(lower(title), '[^a-z0-9]+', '-', 'g'), 80)), ''), 'informasi') AS s
    FROM information_posts
    WHERE slug IS NULL OR slug = ''
), numbered AS (
    SELECT information_id, s,
           row_number() OVER (PARTITION BY s ORDER BY created_at, information_id) AS n
    FROM base
)
UPDATE information_posts p
SET slug = CASE WHEN numbered.n = 1 THEN numbered.s ELSE numbered.s || '-' || numbered.n END
FROM numbered
WHERE p.information_id = numbered.information_id;

ALTER TABLE information_posts ALTER COLUMN slug SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS information_posts_slug_key ON information_posts (slug);
