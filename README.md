# WanMeter

WanMeter adalah aplikasi self-hosted ringan untuk mencatat pemakaian internet rumah dari counter WAN router melalui UPnP, menyimpannya secara persisten di SQLite lokal, lalu menampilkannya lewat dashboard web berbahasa Indonesia.

Target utama: STB Armbian/Debian aarch64 di LAN rumah (misalnya HG680P dengan IP `192.168.1.11`) yang membaca counter router ZTE F663NV3A di `192.168.1.1` melalui UPnP `WANCommonInterfaceConfig`:

- `GetTotalBytesReceived` untuk download.
- `GetTotalBytesSent` untuk upload.

WanMeter hanya membaca dua counter tersebut. Aplikasi tidak membuat atau menghapus port mapping, tidak mengubah DHCP/DNS/firewall/router, dan tidak membutuhkan Docker, Node.js, Python, atau database server eksternal saat runtime.

## Fitur

- Satu binary Go dengan frontend dashboard ter-embed, tanpa aset CDN, font eksternal, analytics, atau telemetry.
- SQLite pure Go (`modernc.org/sqlite`) sehingga build `CGO_ENABLED=0` untuk `linux/arm64` dan `linux/amd64`.
- Sampel pertama langsung menjadi saldo awal dari counter router (contoh counter 3,904 GB + 1,700 GB langsung tampil sebagai total 5,604 GB, bukan mulai dari 0).
- Delta harian, agregasi per jam, agregasi bulanan, reset counter router, dan wrap 32-bit dengan akumulasi historis yang tidak pernah berkurang.
- Saldo awal disimpan terpisah dari delta harian dan ditampilkan sebagai komponen tersendiri.
- Membedakan "belum ada data" dari pemakaian `0 B`.
- Rata-rata harian dihitung dari hari yang benar-benar tercatat.
- Dashboard responsif: total terakumulasi, hari ini, bulan ini, rentang bebas, preset Hari ini/7 hari/30 hari/Bulan ini/Bulan lalu, grafik harian, grafik per jam, ringkasan bulanan, status collector, kecepatan interval terakhir, error terakhir, dan estimasi kuota/FUP manual.
- Bahasa dashboard Indonesia dan English dengan pemilih bahasa (tersimpan di browser).
- Mode tema terang, gelap, dan otomatis mengikuti sistem.
- Pilihan interval collector 10 detik, 30 detik, atau 1 menit (default 1 menit); mengubah interval polling UPnP ke router secara langsung dan disimpan di database. Dashboard memperbarui tampilan otomatis mengikuti data terbaru.
- Sidebar navigasi desktop; di mobile menjadi pill bar horizontal mengikuti palet tema berisi ikon navigasi saja (tanpa teks, dengan aria-label dan tooltip) serta scrollspy aktif mengikuti posisi scroll.
- Kartu status collector dapat di-expand/collapse di mobile; badge status tetap terlihat di header kartu. Pill status duplikat di topbar dihapus. Preferensi mobile dibuka lewat tombol pengaturan di topbar.
- Tombol bantuan `?` berisi penjelasan rinci; teks penjelasan di kartu dibuat singkat dan profesional.
- Format byte adaptif desimal (1000) dengan koma desimal Indonesia: `500 B`, `11 MB`, `16,5 MB`, `5,6 GB`, `1,25 TB`.
- API JSON dan ekspor CSV harian.
- Unit systemd dengan user khusus `wanmeter`, hardening, restart otomatis, dan graceful shutdown.
- Autentikasi opsional berbasis token/Basic Auth untuk akses di luar kebiasaan LAN.
- CLI praktis `./run.sh` untuk build, menjalankan lokal, mock UPnP, test, kontrol service, install/update/uninstall, dan `./run.sh --help`.
- Installer `deploy/install.sh` dan uninstaller `deploy/uninstall.sh` berbasis flag CLI, idempoten, dan bisa dijalankan langsung via `curl` dari GitHub.
- Workflow rilis GitHub (`.github/workflows/release.yml`) untuk membangun dan mempublikasikan binary `wanmeter-linux-amd64`/`wanmeter-linux-arm64` saat tag `v*` didorong.

## Arsitektur ringkas

```text
cmd/wanmeter/main.go        Entrypoint, logging, graceful shutdown, retensi
cmd/mockupnp/main.go        Mock router UPnP untuk pengembangan lokal
internal/config/            Flag, environment, file konfigurasi KEY=VALUE
internal/upnp/              SSDP discovery, parser device description, SOAP read-only
internal/collector/         Loop polling, delta, opening balance, reset, wrap, status
internal/storage/           SQLite pure Go, migrasi berversi, agregasi, settings, event
internal/usage/             Format byte Indonesia, ringkasan rentang, periode & estimasi kuota
internal/httpapi/           Route API, validasi, autentikasi, static frontend
web/                        Frontend vanilla HTML/CSS/JS yang di-embed ke binary
deploy/                     Unit systemd, contoh konfigurasi, install.sh, uninstall.sh
run.sh                      CLI praktis build/run/dev/mock/test/install/update/service
.github/workflows/          Workflow CI rilis binary amd64/arm64
docs/                       Catatan arsitektur dan API
```

Keputusan teknis singkat:

- Frontend memakai HTML/CSS/JavaScript biasa tanpa build step dan di-embed dengan `go:embed`. Ini menghilangkan kebutuhan Node.js saat build instalasi STB, menjaga bundle kecil, dan memudahkan audit aset eksternal (tidak ada).
- SQLite memakai `modernc.org/sqlite` (pure Go) agar binary dapat di-cross-compile ke `linux/arm64` dengan `CGO_ENABLED=0`.
- Grafik digambar di `<canvas>` lokal tanpa library eksternal.
- Sampel dan agregasi ditulis dalam satu transaksi; database menjadi penanda dan backup akumulasi.

## Prasyarat UPnP dan trade-off keamanan

1. UPnP harus aktif di router dan router mengekspos service `urn:schemas-upnp-org:service:WANCommonInterfaceConfig:1` dengan `GetTotalBytesReceived` dan `GetTotalBytesSent`.
2. Aktifkan UPnP hanya di LAN tepercaya. UPnP memungkinkan aplikasi/perangkat di LAN meminta port forwarding otomatis; WanMeter sendiri tidak pernah memanggil action yang mengubah router, tetapi fitur UPnP di router tetap merupakan risiko bila perangkat tidak tepercaya ada di jaringan.
3. STB dan router harus berada di subnet LAN yang sama agar SSDP multicast dan HTTP UPnP bekerja.
4. Bila SSDP router tidak konsisten, gunakan fallback `WANMETER_UPNP_DESCRIPTION_URL` (URL device description UPnP router) atau `WANMETER_UPNP_CONTROL_URL` (control URL service WANCommonInterfaceConfig). Isi sesuai URL yang benar-benar diekspos router Anda; jangan menebak path dari dokumentasi ini.
5. Jangan melakukan port forwarding langsung ke dashboard. Untuk akses dari luar rumah, gunakan VPN, Tailscale, atau Cloudflare Tunnel + Access, dan aktifkan autentikasi WanMeter.

## Instalasi di STB Armbian

Langkah ini belum dijalankan di STB Anda; jalankan dan periksa output verifikasinya sendiri.

Ada dua cara: instalasi CLI langsung via `curl` dari GitHub, atau dari repo lokal.

### Opsi A: instalasi langsung via curl (paling mudah di STB)

Installer standalone mengunduh binary dari aset GitHub Release terbaru (`wanmeter-linux-arm64` untuk STB aarch64). STB Armbian **tidak perlu build Go**; build hanya dilakukan bila Anda eksplisit memakai `--from-source` (Go harus tersedia) atau menyediakan binary lokal/URL via `--binary`.

```bash
# lihat bantuan opsi
curl -fsSL https://raw.githubusercontent.com/efzynx/WanMeter/main/deploy/install.sh | bash -s -- --help

# instal/update terbaru (default aset release latest)
curl -fsSL https://raw.githubusercontent.com/efzynx/WanMeter/main/deploy/install.sh | sudo bash

# atau tentukan tag release dan konfigurasi sekaligus lewat CLI
curl -fsSL https://raw.githubusercontent.com/efzynx/WanMeter/main/deploy/install.sh | sudo bash -s -- \
  --version v0.1.0 \
  --bind 192.168.1.11:8091 \
  --timezone Asia/Jakarta \
  --poll-interval 60s

# atau pakai binary lokal/URL tertentu
curl -fsSL https://raw.githubusercontent.com/efzynx/WanMeter/main/deploy/install.sh | sudo bash -s -- \
  --binary /tmp/wanmeter-linux-arm64
```

Versioning rilis memakai semantic versioning `vMAJOR.MINOR.PATCH` (contoh `v0.1.0`); workflow memvalidasi format tag, menyuntikkan versi tag ke binary (`-X main.version=...`), memverifikasi `wanmeter -version`, membangun `wanmeter-linux-amd64` dan `wanmeter-linux-arm64`, membuat `checksums.txt`, lalu mempublikasikan GitHub Release. Dorong tag rilis dari repo:

```bash
git tag -a v0.1.0 -m "WanMeter v0.1.0"
git push origin v0.1.0
```

Tanpa release, installer `curl` akan gagal dengan pesan jelas; gunakan `--binary URL`/`--binary PATH`, atau `--from-source` bila memang ingin build lokal dan Go tersedia.

Opsi installer CLI penting:

- `--binary PATH|URL`, `--version TAG`, `--from-source`, `--update`, `--no-start`, `--dry-run` (tampilkan rencana tanpa mengubah sistem).
- `--bind`, `--db`, `--timezone`, `--poll-interval`, `--ssdp-timeout`, `--http-timeout`, `--description-url`, `--control-url`, `--auth-token`, `--auth-basic-user`, `--auth-basic-pass`, `--log-level`, `--retention-days`.
- Flag konfigurasi hanya memperbarui key terkait di `/etc/wanmeter/wanmeter.env`; baris lain dipertahankan.
- Hindari memberi token/password lewat argumen shell bila memungkinkan karena bisa tersimpan di shell history; lebih aman edit `/etc/wanmeter/wanmeter.env` dengan permission ketat.

### Opsi B: dari repo lokal

#### 1. Build binary arm64 (di mesin pengembang atau STB)

Di mesin dengan Go terpasang:

```bash
make test
make build-linux-arm64
# hasil: bin/wanmeter-linux-arm64
```

Atau lewat CLI:

```bash
./run.sh build arm64
```

Script instalasi juga bisa menerima binary yang dibangun dengan perintah:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o bin/wanmeter-linux-arm64 ./cmd/wanmeter
```

#### 2. Salin file ke STB

Dari mesin pengembang (contoh IP STB `192.168.1.11`):

```bash
scp -r deploy bin/wanmeter-linux-arm64 user@192.168.1.11:/tmp/wanmeter/
```

Atau salin seluruh repositori ke STB lalu build di sana bila Go tersedia.

#### 3. Jalankan installer

Di STB:

```bash
cd /tmp/wanmeter
chmod +x deploy/install.sh deploy/uninstall.sh
sudo ./deploy/install.sh ./bin/wanmeter-linux-arm64
# atau dengan opsi CLI:
sudo ./deploy/install.sh --binary ./bin/wanmeter-linux-arm64 \
  --bind 192.168.1.11:8091 --timezone Asia/Jakarta --poll-interval 60s
```

Installer akan:

- memasang binary ke `/usr/local/bin/wanmeter`;
- membuat user sistem `wanmeter` (bukan root) dan direktori data `/var/lib/wanmeter`;
- membuat `/etc/wanmeter/wanmeter.env` dari contoh bila belum ada (tidak menimpa konfigurasi lama);
- memperbarui key env yang diberikan lewat flag CLI;
- memasang `/etc/systemd/system/wanmeter.service`;
- menjalankan `daemon-reload`, `enable`, dan `restart` (kecuali `--no-start`).

Installer tidak mengubah DHCP, DNS, firewall, port forwarding, atau konfigurasi router.

### 4. Sesuaikan konfigurasi

```bash
sudo nano /etc/wanmeter/wanmeter.env
sudo systemctl restart wanmeter.service
```

Atau lewat CLI installer:

```bash
sudo ./deploy/install.sh --bind 192.168.1.11:8091 --timezone Asia/Jakarta --no-start
sudo systemctl restart wanmeter.service
```

Contoh isi penting:

```text
WANMETER_BIND=192.168.1.11:8091
WANMETER_DB=/var/lib/wanmeter/wanmeter.db
WANMETER_TIMEZONE=Asia/Jakarta
WANMETER_POLL_INTERVAL=60s
WANMETER_UPNP_DESCRIPTION_URL=
WANMETER_UPNP_CONTROL_URL=
WANMETER_AUTH_TOKEN=
```

Jika STB memakai IP lain, ubah `WANMETER_BIND` ke `<IP-Stb>:8091`.

## CLI `run.sh`

Dari root repo:

```bash
./run.sh --help
./run.sh                 # build lalu jalankan lokal di 127.0.0.1:8091, DB ./data/wanmeter.db
./run.sh -bind 127.0.0.1:9000 -db ./data/uji.db
./run.sh dev             # mock UPnP + WanMeter lokal sekaligus
./run.sh mock --help
./run.sh build host      # atau: amd64, arm64, all
./run.sh test
./run.sh vet
./run.sh check
./run.sh install --dry-run
./run.sh update --version v0.1.0
./run.sh status
./run.sh logs
./run.sh restart
./run.sh version
./run.sh uninstall --dry-run
```

Perintah service (`start`, `stop`, `restart`, `status`, `logs`, `install`, `update`, `uninstall`) berinteraksi dengan service systemd terpasang di perangkat tersebut.

## Konfigurasi

Prioritas konfigurasi dari tertinggi ke terendah:

1. Flag command line (`-bind`, `-db`, `-timezone`, `-poll-interval`, `-ssdp-timeout`, `-http-timeout`, `-upnp-description-url`, `-upnp-control-url`, `-auth-token`, `-auth-basic-user`, `-auth-basic-pass`, `-log-level`, `-retention-days`, `-config`, `-version`).
2. Environment variable `WANMETER_*`.
3. File konfigurasi `KEY=VALUE` (default dibaca bila ada: `/etc/wanmeter/wanmeter.conf`; atau lewat `-config` / `WANMETER_CONFIG`).
4. Default aplikasi.

Default aplikasi:

| Konfigurasi | Default | Keterangan |
| --- | --- | --- |
| `WANMETER_BIND` | `0.0.0.0:8091` | Installer STB mengisi `192.168.1.11:8091` |
| `WANMETER_DB` | `/var/lib/wanmeter/wanmeter.db` | SQLite lokal |
| `WANMETER_TIMEZONE` | `Asia/Jakarta` | Zona waktu agregasi harian |
| `WANMETER_POLL_INTERVAL` | `60s` | Minimum `10s` |
| `WANMETER_SSDP_TIMEOUT` | `3s` | Timeout discovery SSDP |
| `WANMETER_HTTP_TIMEOUT` | `5s` | Timeout HTTP/SOAP UPnP |
| `WANMETER_UPNP_DESCRIPTION_URL` | kosong | Fallback description URL, wajib `http`/`https` |
| `WANMETER_UPNP_CONTROL_URL` | kosong | Fallback control URL, wajib `http`/`https` |
| `WANMETER_AUTH_TOKEN` | kosong | Token opsional; jangan commit nilai asli |
| `WANMETER_AUTH_BASIC_USER` / `WANMETER_AUTH_BASIC_PASS` | kosong | Basic Auth opsional |
| `WANMETER_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `WANMETER_RETENTION_DAYS` | `90` | Retensi bucket per jam dan event; minimum 7 |

Contoh file konfigurasi (`/etc/wanmeter/wanmeter.conf`):

```text
WANMETER_BIND=192.168.1.11:8091
WANMETER_DB=/var/lib/wanmeter/wanmeter.db
WANMETER_TIMEZONE=Asia/Jakarta
WANMETER_POLL_INTERVAL=60s
WANMETER_UPNP_DESCRIPTION_URL=
WANMETER_UPNP_CONTROL_URL=
```

Unit systemd memakai `/etc/wanmeter/wanmeter.env`; file `.conf` berguna bila menjalankan binary langsung dengan `-config`.

### Autentikasi opsional

Default autentikasi nonaktif karena dashboard ditujukan untuk LAN. Bila bind ke alamat non-loopback tanpa autentikasi, log akan menampilkan peringatan keamanan.

Aktifkan salah satu:

```text
WANMETER_AUTH_TOKEN=<token-panjang-acak>
# atau
WANMETER_AUTH_BASIC_USER=admin
WANMETER_AUTH_BASIC_PASS=<password-kuat>
```

Saat autentikasi aktif, seluruh halaman dan endpoint API dilindungi.

- Token dapat dikirim sebagai `Authorization: Bearer <token>`.
- Browser dapat memakai HTTP Basic: username `wanmeter` (atau username apa pun) dan password `<token>`, atau kredensial Basic yang dikonfigurasi.
- Contoh curl: `curl -H "Authorization: Bearer $WANMETER_AUTH_TOKEN" http://192.168.1.11:8091/api/status`.

Jangan menyimpan token asli di repo, contoh konfigurasi, log, atau dokumentasi. Aplikasi tidak mencatat header Authorization atau nilai token/password.

## Semantik data dan perhitungan

- **Saldo awal**: sampel pertama menyimpan counter router saat itu sebagai `opening_received`/`opening_sent` dan `opening_recorded_at`. Total terakumulasi langsung mencerminkannya, misalnya 3,904 GB + 1,700 GB = 5,604 GB.
- **Total terakumulasi** = akumulasi periode counter sebelumnya + counter router saat ini. Saldo awal ikut di dalam total tersebut, tetapi disimpan terpisah dari delta harian.
- **Delta normal**: kenaikan counter ditambahkan ke bucket tanggal lokal saat sampel diterima.
- **Reset counter**: bila counter turun bukan karena wrap, counter terakhir yang diketahui dipindahkan ke `accumulated_before_current_epoch`, lalu counter baru dipakai. Total historis tidak berkurang dan laporan bulanan melanjutkan catatan lama. Nilai counter baru pada sampel reset dicatat sebagai delta pada tanggal tersebut.
- **Wrap 32-bit**: bila counter sebelumnya berada di ujung atas rentang 32-bit (di atas `0xFE000000`) lalu turun, selisih dihitung melewati `2^32` dan satu siklus penuh `2^32` ditambahkan ke baseline akumulasi agar total tetap konsisten.
- **Rentang tanggal**: saldo awal hanya dimasukkan bila tanggal pencatatannya berada di dalam rentang. Rentang setelah tanggal saldo awal hanya menampilkan delta sehingga saldo awal tidak tergandakan.
- **Bulan berjalan**: menampilkan delta bulan itu ditambah komponen saldo awal bila saldo awal dicatat pada bulan tersebut; dashboard memberi label terpisah.
- **Hari tercatat**: hari yang memiliki minimal satu sampel berhasil. Hari sebelum `first_recorded_at` atau hari tanpa sampel ditampilkan sebagai "belum ada data", bukan `0 B`.
- **Rata-rata harian**: total rentang dibagi jumlah hari tercatat, bukan jumlah hari kalender sebelum aplikasi dipasang.
- **Per jam**: disimpan dalam bucket tanggal + jam lokal zona waktu konfigurasi.
- **Retensi**: agregasi harian dan bulanan (diturunkan dari harian) disimpan permanen. Bucket per jam dan event collector dipangkas sesuai `WANMETER_RETENTION_DAYS` (default 90 hari).
- **Byte internal**: integer 64-bit; API mengembalikan byte mentah sebagai integer. Formatting B/KB/MB/GB/TB hanya di frontend.
- **Waktu API**: RFC 3339 dengan offset zona waktu konfigurasi.

## Menjalankan lokal

Cara tercepat dengan CLI:

```bash
./run.sh dev
```

Perintah itu membangun binary lokal, menjalankan mock router UPnP di `127.0.0.1:19000` dengan counter awal 3,904 GB / 1,700 GB, lalu menjalankan WanMeter di `127.0.0.1:8091` dengan database `./data/wanmeter-dev.db`.

Atau terpisah secara manual (mock UPnP tidak ikut ter-embed di binary produksi):

```bash
# Terminal 1: mock router dengan counter awal 3,904 GB / 1,700 GB
go run ./cmd/mockupnp -listen 127.0.0.1:19000 \
  -rx 3904000000 -tx 1700000000 -rate-rx 800000 -rate-tx 120000

# Terminal 2: WanMeter dengan fallback description URL ke mock
go run ./cmd/wanmeter \
  -bind 127.0.0.1:8091 \
  -db /tmp/opencode/wanmeter-local.db \
  -timezone Asia/Jakarta \
  -upnp-description-url http://127.0.0.1:19000/rootDesc.xml \
  -poll-interval 10s
```

Atau lewat `run.sh` tanpa mock:

```bash
./run.sh -bind 127.0.0.1:8091 -db ./data/wanmeter.db
```

Buka `http://127.0.0.1:8091/`. Counter mock bisa diubah dengan:

```bash
curl 'http://127.0.0.1:19000/bump?rx=50000000&tx=10000000'
curl 'http://127.0.0.1:19000/set?rx=1000000&tx=200000'   # simulasi reset counter
curl 'http://127.0.0.1:19000/status'
```

Atau pakai binary hasil build:

```bash
make build
./bin/wanmeter -bind 127.0.0.1:8091 -db ./data/wanmeter.db
```

Untuk menguji keadaan collector error, arahkan fallback ke port yang tidak menjawab, misalnya `-upnp-control-url http://127.0.0.1:1/control`. Web server dan API tetap hidup serta menampilkan data terakhir.

## Verifikasi service, API, dan dashboard

Di STB:

```bash
systemctl is-active wanmeter.service
systemctl status wanmeter.service --no-pager
journalctl -u wanmeter.service -n 100 --no-pager
```

API:

```bash
curl -s http://192.168.1.11:8091/api/health
curl -s http://192.168.1.11:8091/api/ready
curl -s http://192.168.1.11:8091/api/status
curl -s 'http://192.168.1.11:8091/api/usage?start=2026-12-01&end=2026-12-31'
curl -s 'http://192.168.1.11:8091/api/usage/daily?start=2026-12-01&end=2026-12-31'
curl -s 'http://192.168.1.11:8091/api/usage/hourly?date=2026-12-30'
curl -s http://192.168.1.11:8091/api/usage/monthly
curl -s http://192.168.1.11:8091/api/settings
curl -s http://192.168.1.11:8091/api/quota
curl -s 'http://192.168.1.11:8091/api/export.csv?start=2026-12-01&end=2026-12-31' -o pemakaian.csv
```

Jika autentikasi aktif, tambahkan header `Authorization: Bearer <token>` atau gunakan `curl -u wanmeter:<token>`.

Dashboard: buka `http://192.168.1.11:8091/` dari laptop/HP di LAN. Verifikasi minimal:

- status collector tampil jelas (sehat/error/basi/menunggu sampel);
- kartu total, rentang, hari ini, dan bulan ini menampilkan total/download/upload;
- saldo awal tampil terpisah beserta catatan awal periode counter tidak diketahui;
- grafik harian, per jam, dan bulanan muncul; rentang tanpa data menampilkan "Belum ada data", bukan `0 B`;
- estimasi kuota menampilkan periode berjalan, sisa, persentase, rata-rata, proyeksi, dan peringatan 80%/90%/100%;
- tidak ada overflow horizontal di HP.

## Referensi API

Semua error memakai struktur JSON konsisten:

```json
{"error":{"code":"invalid_date_range","message":"..."}}
```

Endpoint:

| Method | Path | Keterangan |
| --- | --- | --- |
| GET | `/api/health` | Proses web hidup |
| GET | `/api/ready` | Database dapat dibaca; error collector tidak membuat tidak ready |
| GET | `/api/status` | Status collector, counter, saldo awal, akumulasi, total, kecepatan, reset/wrap, event terakhir, estimasi kuota |
| GET | `/api/usage?start=YYYY-MM-DD&end=YYYY-MM-DD` | Ringkasan rentang, saldo awal, hari ini, bulan ini, total terakumulasi, hari tercatat, rata-rata |
| GET | `/api/usage/daily?start=YYYY-MM-DD&end=YYYY-MM-DD` | Deret harian termasuk penanda `recorded` dan komponen saldo awal |
| GET | `/api/usage/hourly?date=YYYY-MM-DD` | 24 bucket jam lokal untuk tanggal tertentu |
| GET | `/api/usage/monthly` | Ringkasan bulanan (opsional `start` dan `end`, maksimum 5 tahun) |
| GET | `/api/settings` | Pengaturan kuota saat ini |
| PUT | `/api/settings` | Ubah pengaturan kuota (body maksimum 16 KiB) |
| GET | `/api/quota` | Estimasi kuota periode berjalan; label lokal bukan kuota resmi |
| GET | `/api/export.csv?start=YYYY-MM-DD&end=YYYY-MM-DD` | CSV harian dengan byte mentah, `recorded`, dan kolom saldo awal |

Validasi utama:

- tanggal harus `YYYY-MM-DD` yang valid;
- `start` tidak boleh setelah `end`;
- rentang harian maksimum 366 hari;
- rentang bulanan eksplisit maksimum 5 tahun;
- `reset_day` 1 sampai 28;
- `mode` adalah `download` atau `total` (download + upload);
- `quota_target_gb` atau `quota_target_bytes` tidak boleh negatif; target wajib > 0 saat kuota aktif;
- body settings dibatasi 16 KiB dan field tidak dikenal ditolak.

Nilai byte di JSON selalu integer. Estimasi kuota memuat field seperti `quota_target_bytes`, `used_bytes`, `remaining_bytes`, `percent`, `average_per_day`, `projected_bytes`, `warning_level` (`ok`, `warning80`, `warning90`, `exceeded`), dan `disclaimer`. Dashboard memberi label jelas bahwa angka tersebut estimasi lokal dari counter router, bukan sisa kuota resmi penyedia.

## Backup database

Database default: `/var/lib/wanmeter/wanmeter.db` (mode WAL, file pendamping `-wal` dan `-shm`).

Cara aman saat service berjalan (bila `sqlite3` CLI terpasang di STB):

```bash
sudo -u wanmeter sqlite3 /var/lib/wanmeter/wanmeter.db ".backup '/tmp/wanmeter-backup.db'"
```

Cara tanpa `sqlite3` CLI (service dihentikan sebentar):

```bash
sudo systemctl stop wanmeter.service
sudo cp -a /var/lib/wanmeter/wanmeter.db /var/lib/wanmeter/wanmeter.db-wal /var/lib/wanmeter/wanmeter.db-shm /path/backup/ 2>/dev/null || true
sudo systemctl start wanmeter.service
```

Jangan menyalin hanya `wanmeter.db` saat service aktif tanpa checkpoint karena transaksi terbaru mungkin masih di file WAL. Untuk restore: hentikan service, salin file backup ke `/var/lib/wanmeter/wanmeter.db`, pastikan kepemilikan `wanmeter:wanmeter` dan mode aman, lalu start service.

## Update

Installer idempoten dan tidak menimpa database maupun `/etc/wanmeter/wanmeter.env`.

Via CLI `run.sh` atau installer langsung:

```bash
# di repo lokal
./run.sh update --version v0.1.0

# atau langsung via curl (aset release latest/tag)
curl -fsSL https://raw.githubusercontent.com/efzynx/WanMeter/main/deploy/install.sh | sudo bash -s -- --update --version v0.1.0
```

Dari repo lokal dengan binary hasil build:

```bash
# di mesin pengembang
make build-linux-arm64
scp bin/wanmeter-linux-arm64 user@192.168.1.11:/tmp/wanmeter/
# di STB
sudo /tmp/wanmeter/deploy/install.sh --binary /tmp/wanmeter/wanmeter-linux-arm64
systemctl status wanmeter.service --no-pager
curl -s http://192.168.1.11:8091/api/health
```

Opsi `--version TAG` mengunduh aset release tag tersebut; tanpa `--version`, installer memakai aset release terbaru. Installer tidak membangun Go secara otomatis; gunakan `--from-source` hanya bila memang ingin build lokal.

Atau salin binary baru ke `/usr/local/bin/wanmeter` lalu `sudo systemctl restart wanmeter.service`.

## Uninstall

Hapus program dan service, tetapi **simpan data dan konfigurasi**:

```bash
sudo ./deploy/uninstall.sh
# atau via run.sh
./run.sh uninstall

# atau via curl
curl -fsSL https://raw.githubusercontent.com/efzynx/WanMeter/main/deploy/uninstall.sh | sudo bash
```

Hapus program, service, **serta data dan konfigurasi** (eksplisit, tidak bisa dibatalkan):

```bash
sudo ./deploy/uninstall.sh --remove-data
# atau via curl
curl -fsSL https://raw.githubusercontent.com/efzynx/WanMeter/main/deploy/uninstall.sh | sudo bash -s -- --remove-data
```

Gunakan `--dry-run` untuk melihat rencana tanpa mengubah sistem. Data yang dimaksud: `/var/lib/wanmeter/wanmeter.db` beserta file WAL/SHM. Konfigurasi: `/etc/wanmeter/`. Backup terlebih dahulu bila ragu.

## Keamanan

- Default dashboard untuk LAN. Jangan port forward port 8091 langsung dari internet.
- Aktifkan `WANMETER_AUTH_TOKEN` atau Basic Auth sebelum mengekspos dashboard melalui reverse proxy/VPN.
- Collector hanya memanggil `GetTotalBytesReceived` dan `GetTotalBytesSent`. Tidak ada action UPnP pengubah router yang diimplementasikan.
- Semua request SSDP/HTTP/SOAP memakai timeout; ukuran XML device description dibatasi 1 MiB dan response SOAP 64 KiB; redirect dibatasi.
- URL fallback hanya menerima skema `http`/`https`.
- Body request settings dibatasi 16 KiB; server HTTP memiliki timeout header/read/write/idle.
- Log tidak mencantumkan header Authorization, token, atau password.
- Service systemd berjalan sebagai user sistem `wanmeter` dengan `NoNewPrivileges`, `PrivateTmp`, `PrivateDevices`, `ProtectSystem=strict`, `ProtectHome=yes`, `StateDirectory=wanmeter`, `RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX`, dan `UMask=0027`.
- Contoh konfigurasi di repo tidak memuat secret asli.

## Keterbatasan akurasi

- Angka WanMeter adalah estimasi lokal dari counter WAN router, bukan sisa kuota resmi penyedia.
- Counter router dapat berbeda dari accounting penyedia karena overhead PPPoE/Ethernet, retransmisi, dan metode pencatatan penyedia.
- Sebagian router mengekspos counter 32-bit, sebagian 64-bit, dan sebagian implementasi UPnP tidak akurat atau hanya memperbarui counter secara periodik.
- Atribusi delta mengikuti waktu sampel diterima, sehingga batas hari bisa meleset maksimum sekitar interval polling (default 60 detik).
- Bila STB mati sementara router tetap hidup, selisih counter saat STB hidup lagi tetap ditangkap sebagai delta pada sampel berikutnya.
- Bila STB dan router mati bersamaan, sebagian trafik di sekitar restart dapat hilang atau tercatat sebagai saldo awal/counter baru router.
- Reset dan wrap 32-bit dibedakan dengan heuristik: penurunan dari nilai di atas `0xFE000000` dianggap wrap 32-bit; penurunan lain dianggap reset. Kasus ekstrem dapat salah klasifikasi.
- Tidak ada data per perangkat; counter WAN hanya memberi total rumah dan tidak menghitung trafik lokal antar-perangkat.
- Import state JSON format lama tidak disertakan pada versi ini.
- Dashboard tanpa autentikasi hanya aman di LAN tepercaya.

## Pengembangan dan pengujian

```bash
./run.sh check          # go test, go vet, build linux/amd64 + linux/arm64
./run.sh fmt
./run.sh test
./run.sh vet
./run.sh build all
./run.sh dev
```

Atau perintah Go langsung:

```bash
gofmt -w .
go test ./...
go vet ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/wanmeter
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build ./cmd/wanmeter
```

Atau `make check`.

Test mencakup delta normal, saldo awal sampel pertama, reset yang mempertahankan akumulasi, reset satu arah, wrap 32-bit, pemulihan error collector, format byte Indonesia, agregasi harian/bulanan/per jam, rata-rata hari tercatat, periode kuota dengan tanggal reset bukan 1, parsing device description dengan/tanpa `URLBase`, parsing SOAP valid/invalid, mock server UPnP untuk fallback description/control URL dan cache invalidation, migrasi SQLite idempoten, settings, API usage/status/settings/export CSV, dan frontend ter-embed.

Lihat `docs/architecture.md` untuk detail model data dan alur collector.
