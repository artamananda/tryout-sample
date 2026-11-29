-- Gambar soal figural TIU disimpan langsung sebagai SVG (data URI), lebih
-- panjang dari 255 karakter. bank_soals.image_url sudah TEXT.
ALTER TABLE questions ALTER COLUMN image_url TYPE TEXT;
