-- Gambar yang lebih panjang dari 255 karakter dikosongkan agar bisa kembali ke VARCHAR(255).
UPDATE questions SET image_url = NULL WHERE length(image_url) > 255;
ALTER TABLE questions ALTER COLUMN image_url TYPE VARCHAR(255);
