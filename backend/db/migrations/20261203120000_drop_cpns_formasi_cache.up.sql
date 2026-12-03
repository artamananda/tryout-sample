-- Data formasi CPNS 2026 dipindah ke aplikasi terpisah (cpns-sync) di server lain.
-- Backend TELISIK tidak lagi mengambil/mengolah data BKN, jadi tabel cache-nya dihapus.
DROP TABLE IF EXISTS cpns_formasi_cache;
