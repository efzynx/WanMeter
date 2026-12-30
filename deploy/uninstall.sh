#!/usr/bin/env bash
# Uninstall WanMeter.
# Default: hapus program dan service, tetapi SIMPAN database dan konfigurasi.
# Dengan --remove-data: hapus juga database dan konfigurasi secara eksplisit.
# Bisa dijalankan langsung via curl:
#   curl -fsSL https://raw.githubusercontent.com/efzynx/WanMeter/main/deploy/uninstall.sh | sudo bash
set -euo pipefail

REMOVE_DATA=0
DRY_RUN=0

usage() {
  cat <<'EOF'
WanMeter uninstaller CLI

Pemakaian:
  deploy/uninstall.sh [opsi]
  curl -fsSL https://raw.githubusercontent.com/efzynx/WanMeter/main/deploy/uninstall.sh | sudo bash -s -- [opsi]

Opsi:
  --remove-data    Hapus juga database (/var/lib/wanmeter), konfigurasi
                   (/etc/wanmeter), dan user/group sistem wanmeter.
  --dry-run        Tampilkan rencana tanpa mengubah sistem.
  -h, --help       Tampilkan bantuan ini.

Tanpa --remove-data, hanya service dan binary program yang dihapus.
Data dan konfigurasi tetap disimpan agar bisa diinstal ulang atau dibackup.
EOF
}

die() {
  echo "Error: $*" >&2
  exit 1
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --remove-data)
      REMOVE_DATA=1
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Argumen tidak dikenal: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

if [[ "${DRY_RUN}" -eq 0 && "${EUID:-$(id -u)}" -ne 0 ]]; then
  die "Jalankan sebagai root: sudo $0 [--remove-data]"
fi

if [[ "${DRY_RUN}" -eq 1 ]]; then
  echo "Mode dry-run: tidak ada perubahan pada sistem."
  echo "Akan menghentikan dan menonaktifkan wanmeter.service (bila ada)."
  echo "Akan menghapus /etc/systemd/system/wanmeter.service dan /usr/local/bin/wanmeter."
  if [[ "${REMOVE_DATA}" -eq 1 ]]; then
    echo "Akan menghapus /var/lib/wanmeter, /etc/wanmeter, dan user/group wanmeter."
  else
    echo "Database /var/lib/wanmeter dan konfigurasi /etc/wanmeter akan dipertahankan."
  fi
  exit 0
fi

echo "Menghentikan dan menonaktifkan wanmeter.service"
systemctl disable --now wanmeter.service >/dev/null 2>&1 || true

echo "Menghapus unit systemd dan binary program"
rm -f /etc/systemd/system/wanmeter.service
systemctl daemon-reload || true
systemctl reset-failed wanmeter.service >/dev/null 2>&1 || true
rm -f /usr/local/bin/wanmeter

if [[ "${REMOVE_DATA}" -eq 1 ]]; then
  echo "Menghapus data dan konfigurasi WanMeter (--remove-data)"
  rm -rf /var/lib/wanmeter /etc/wanmeter
  if id -u wanmeter >/dev/null 2>&1; then
    userdel wanmeter >/dev/null 2>&1 || true
  fi
  if getent group wanmeter >/dev/null 2>&1; then
    groupdel wanmeter >/dev/null 2>&1 || true
  fi
  echo "Program, service, data, dan konfigurasi WanMeter sudah dihapus."
else
  echo "Program dan service WanMeter sudah dihapus."
  echo "Data tetap disimpan di:"
  echo "  /var/lib/wanmeter/wanmeter.db"
  echo "Konfigurasi tetap disimpan di:"
  echo "  /etc/wanmeter/wanmeter.env"
  echo "Untuk menghapus data juga, jalankan: sudo $0 --remove-data"
fi
