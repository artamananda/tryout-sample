# cpns-sync

Layanan kecil terpisah yang menyiapkan data **Formasi CPNS 2026** untuk landing page TELISIK.

- Mengambil daftar formasi dari SSCASN BKN (±55 MB) setiap `REFRESH_INTERVAL` (bawaan 6 jam).
- Mengolahnya jadi data ringkas (±250 KB terkompresi) yang disimpan browser pengunjung di IndexedDB.
- Menyimpan salinan terakhir di Postgres, jadi kalau server restart atau BKN sedang down, data tetap tampil.

Proses berat ini sengaja dipisah dari backend TELISIK supaya tidak membebani server utama. Satu kali sinkronisasi memakai memori puncak ±130 MB dan selesai dalam beberapa detik.

## Build

Hasil build adalah satu binary tanpa dependensi. Jalankan dari folder ini:

```sh
make linux-amd64   # PC / mini PC Intel atau AMD  -> dist/cpns-sync-linux-amd64
make linux-arm64   # Raspberry Pi 4/5, board ARM64 -> dist/cpns-sync-linux-arm64
make build         # untuk mesin yang sedang dipakai -> dist/cpns-sync
make test
```

## Pasang di home server

1. Buat database di Postgres home server:

   ```sql
   CREATE USER cpns WITH PASSWORD 'ganti-password';
   CREATE DATABASE cpns_sync OWNER cpns;
   ```

2. Salin binary dan konfigurasinya:

   ```sh
   sudo useradd --system --no-create-home cpns
   sudo mkdir -p /opt/cpns-sync
   sudo cp dist/cpns-sync-linux-amd64 /opt/cpns-sync/cpns-sync
   sudo cp .env.example /opt/cpns-sync/.env   # lalu isi .env
   sudo chown -R cpns: /opt/cpns-sync && sudo chmod 600 /opt/cpns-sync/.env
   ```

   Isi `.env`:

   | Variabel | Isi |
   |---|---|
   | `DATABASE_URL` | koneksi ke database di atas |
   | `ALLOWED_ORIGINS` | domain web dan CMS TELISIK, dipisah koma |
   | `JWT_SECRET_KEY` | **sama persis** dengan backend TELISIK, supaya admin CMS bisa melihat status dan menekan "Perbarui sekarang" |
   | `ADDR` | port yang didengarkan, bawaan `:8090` |
   | `REFRESH_INTERVAL` | bawaan `6h`, minimal `10m` |

   Tabel `cpns_formasi_cache` dibuat otomatis saat aplikasi pertama kali jalan.

3. Jalankan sebagai service:

   ```sh
   sudo cp cpns-sync.service /etc/systemd/system/
   sudo systemctl daemon-reload
   sudo systemctl enable --now cpns-sync
   journalctl -u cpns-sync -f   # tunggu baris "refreshed: 21429 formasi ..."
   ```

4. Sambungkan domainnya, misalnya `cpns.domainkamu.id`, ke port 8090 lewat reverse proxy (Nginx/Caddy) atau Cloudflare Tunnel, dengan HTTPS. Cek dengan membuka `https://cpns.domainkamu.id/healthz`.

5. Di web dan CMS TELISIK, isi env lalu build ulang:

   ```
   VITE_CPNS_API_URL=https://cpns.domainkamu.id/v1/api
   ```

## Endpoint

| Method | Path | Keterangan |
|---|---|---|
| GET | `/healthz` | status aplikasi dan database |
| GET | `/v1/api/public/cpns-2026/meta` | versi data (dicek browser setiap kunjungan) |
| GET | `/v1/api/public/cpns-2026/summary` | ringkasan kecil |
| GET | `/v1/api/public/cpns-2026/data` | seluruh formasi, ringkas dan terkompresi; ETag = versi |
| GET | `/v1/api/public/cpns-2026/formasi/{index}?v=` | detail satu formasi; `409` kalau versi browser sudah lama |
| GET | `/v1/api/admin/cpns-2026/status` | status untuk CMS (token admin TELISIK) |
| POST | `/v1/api/admin/cpns-2026/refresh` | ambil ulang dari BKN sekarang (token admin TELISIK) |

## Catatan

- API SSCASN bukan API publik resmi. Kalau BKN mengubah atau menutupnya, data terakhir tetap tampil dan errornya terlihat di CMS. Setelah gagal, aplikasi menunggu 10 menit sebelum mencoba lagi.
- Untuk mengganti sumber data, isi `SOURCE_URL`.
