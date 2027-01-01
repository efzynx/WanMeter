# Arsitektur WanMeter

## Alur proses

Satu proses Go (`cmd/wanmeter`) menjalankan:

1. Collector goroutine yang melakukan polling UPnP setiap `WANMETER_POLL_INTERVAL` dan langsung melakukan polling pertama saat start.
2. HTTP server untuk API JSON, frontend ter-embed, dan endpoint CSV.
3. Goroutine retensi ringan yang berjalan saat start lalu setiap 24 jam.

Saat menerima SIGTERM/SIGINT, konteks dibatalkan, HTTP server dihentikan dengan graceful shutdown, collector berhenti setelah polling aktif selesai, dan database ditutup.

## Model data SQLite

Migrasi berversi disimpan di tabel `schema_migrations`. Migrasi berjalan dalam transaksi dan idempoten (membuka database berulang tidak menghapus data).

### `collector_state` (satu baris, id=1)

- `opening_recorded_at`, `opening_received`, `opening_sent`: saldo awal dari sampel pertama.
- `first_recorded_at`, `last_sample_at`, `last_success_at`.
- `last_received`, `last_sent`: counter router terakhir.
- `accumulated_received`, `accumulated_sent`: baseline periode counter sebelumnya (hasil reset, atau satu siklus penuh saat wrap 32-bit).
- `last_delta_received`, `last_delta_sent`, `last_interval_ms`: untuk kecepatan interval terakhir.
- `last_error`, `last_error_at`, `consecutive_errors`: status error collector.
- `reset_count`, `wrap_count`.

Total terakumulasi:

```text
total_received = accumulated_received + last_received
total_sent     = accumulated_sent     + last_sent
```

Saldo awal tersimpan terpisah untuk ditampilkan sebagai komponen rentang/bulan, tetapi tidak ditambahkan dua kali ke total karena total sudah merepresentasikan counter router pada periode berjalan ditambah baseline periode sebelumnya.

### `daily_usage`

Primary key tanggal lokal `YYYY-MM-DD`, kolom `received`, `sent`, `sample_count`, `updated_at`. Hanya berisi delta (bukan saldo awal). Hari tanpa baris berarti belum ada data.

### `hourly_usage`

Primary key `(date, hour)` waktu lokal, berisi delta per jam dan `sample_count`.

### `collector_events`

Event `opening`, `reset`, `wrap`, `error`, `recovery` dengan timestamp dan nilai sebelumnya/baru/delta. Event `error` hanya dicatat saat transisi sehat ke error untuk menghindari spam; pemulihan dicatat saat sampel sukses berikutnya.

### `settings`

Satu baris pengaturan kuota: `quota_enabled`, `quota_target_bytes`, `reset_day` (1-28), `mode` (`download` atau `total`).

## Perhitungan sampel (`internal/collector`)

`ComputeSample` adalah fungsi murni yang menerima state sebelumnya, pembacaan counter, waktu, dan lokasi zona waktu.

1. Bila belum ada data: simpan saldo awal, set `first_recorded_at`, delta harian 0; bucket harian/per jam tetap dibuat dengan `sample_count=1` agar tanggal tersebut tercatat.
2. Untuk masing-masing arah (download dan upload terpisah):
   - Naik: delta = baru - lama.
   - Turun dengan pola wrap 32-bit: delta = `(2^32 - 1 - lama) + 1 + baru`; tambahkan `2^32` ke baseline akumulasi; counter terakhir menjadi nilai baru.
   - Turun lainnya (reset): tambahkan counter lama ke baseline akumulasi; delta = counter baru; catat event reset.
3. Total historis tidak dapat berkurang karena delta selalu non-negatif dan baseline hanya bertambah.
4. `storage.ApplySample` menjalankan `ComputeSample` di dalam transaksi yang sama dengan update state, upsert bucket harian, upsert bucket per jam, dan insert event.

## UPnP read-only (`internal/upnp`)

- SSDP M-SEARCH ke `239.255.255.250:1900` untuk `InternetGatewayDevice:2` lalu `:1` dalam satu batas timeout.
- Device description diparse untuk mencari service `WANCommonInterfaceConfig`, menghormati `URLBase` opsional dan me-resolve `controlURL` relatif.
- Client menyimpan cache control URL. Bila pembacaan gagal, cache dibersihkan dan discovery/description dicoba lagi pada percobaan tersebut.
- Fallback eksplisit `DescriptionURL` dan `ControlURL` didukung. Bila fallback dikonfigurasi, SSDP tidak dipakai.
- Hanya dua action SOAP yang dapat dibangun: `GetTotalBytesReceived` dan `GetTotalBytesSent`; action lain ditolak oleh builder.
- Timeout, batas ukuran body, validasi skema URL, dan batas redirect diterapkan.

## API dan frontend

`internal/httpapi` memvalidasi input, memanggil storage/usage, dan mengembalikan JSON dengan byte mentah integer. Semua tanggal divalidasi ketat; rentang harian maksimum 366 hari dan bulanan 5 tahun. Frontend di `web/static` di-embed lewat `go:embed`, tidak memuat aset eksternal, dan menggambar grafik di canvas lokal.

Frontend mendukung dua bahasa (Indonesia/English), tema terang/gelap/otomatis (`data-theme` + `prefers-color-scheme`), pilihan interval collector UPnP 10/30/60 detik (default 60), sidebar navigasi responsif, serta dialog bantuan yang dibuka tombol `?`. Di layar mobile (≤1040px) sidebar berubah menjadi pill bar navigasi horizontal dengan palet warna yang sama dengan tema web berisi ikon saja (tanpa teks, dengan aria-label/tooltip) dan scrollspy; preferensi dibuka lewat tombol di topbar. Kartu status collector dapat di-expand/collapse di mobile, sedangkan badge status tetap terlihat di header kartu. Pilihan interval collector dikirim ke `PUT /api/settings` (`poll_interval_seconds`), divalidasi backend (10–3600 detik), disimpan di `settings.poll_interval_seconds` (migrasi skema v2), dan langsung diterapkan ke loop collector lewat `SetInterval`; setelah restart nilai persisten menggantikan default konfigurasi. Dashboard tetap memperbarui tampilan otomatis secara berkala. Preferensi bahasa, tema, dan pilihan tampilan disimpan di `localStorage`; palette canvas membaca CSS variable agar ikut berubah saat tema berganti. Teks penjelasan di kartu dibuat singkat dan detail dipindahkan ke dialog bantuan.

Perhitungan kuota dilakukan di `internal/usage` dan dipakai endpoint `/api/quota` serta `/api/status`, sehingga logika periode reset, mode hitung, proyeksi, dan ambang peringatan tidak berada di handler atau frontend saja.

## CLI operasional dan distribusi

- `run.sh` adalah CLI praktis di root repo: tanpa argumen menjalankan WanMeter lokal; subcommand mencakup `run`, `dev` (mock UPnP + aplikasi), `mock`, `build`, `test`, `vet`, `fmt`, `check`, `install`, `update`, `uninstall`, `start`, `stop`, `restart`, `status`, `logs`, `version`, dan `help`/`--help`.
- `deploy/install.sh` adalah installer standalone berbasis flag. Jika dijalankan dari repo lokal, ia memakai binary/unit/contoh env lokal bila ada; jika dijalankan via `curl`, ia mengunduh aset release GitHub `wanmeter-linux-<arch>` sehingga perangkat target seperti STB Armbian tidak perlu build Go. Build dari source hanya lewat opsi eksplisit `--from-source`. Opsi mencakup `--binary`, `--version`, `--from-source`, `--update`, `--no-start`, `--dry-run`, dan flag konfigurasi yang memperbarui key terkait di `/etc/wanmeter/wanmeter.env` tanpa menimpa baris lain maupun database.
- `deploy/uninstall.sh` mendukung `--remove-data` dan `--dry-run`, serta bisa dijalankan via `curl`.
- `.github/workflows/release.yml` memvalidasi tag semantic versioning `vMAJOR.MINOR.PATCH`, menjalankan test/vet, membangun binary statis `linux/amd64` dan `linux/arm64` dengan versi tag tertanam, memverifikasi `wanmeter -version`, membuat `checksums.txt`, lalu mempublikasikan aset release pada tag `v*`.
- Konfigurasi runtime tetap memakai `/etc/wanmeter/wanmeter.env` format `KEY=VALUE` (bukan YAML), sesuai dukungan `EnvironmentFile=` systemd.
