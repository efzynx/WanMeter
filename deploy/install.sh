#!/usr/bin/env bash
# Install, update, atau konfigurasi WanMeter di Armbian/Debian lewat CLI.
# Bisa dijalankan dari repo lokal maupun langsung via curl:
#   curl -fsSL https://raw.githubusercontent.com/efzynx/WanMeter/main/deploy/install.sh | sudo bash
set -euo pipefail

REPO_URL="${WANMETER_REPO_URL:-https://github.com/efzynx/WanMeter.git}"
RAW_BASE="${WANMETER_REPO_RAW:-https://raw.githubusercontent.com/efzynx/WanMeter/main}"
RELEASE_BASE="${WANMETER_RELEASE_BASE:-https://github.com/efzynx/WanMeter/releases/latest/download}"
RELEASE_DOWNLOAD_BASE="https://github.com/efzynx/WanMeter/releases/download"
SOURCE_ARCHIVE="${WANMETER_SOURCE_ARCHIVE:-https://github.com/efzynx/WanMeter/archive/refs/heads/main.tar.gz}"
SOURCE_TAG_BASE="https://github.com/efzynx/WanMeter/archive/refs/tags"

BIN_SRC=""
RELEASE_VERSION=""
NO_START=0
UPDATE=0
DRY_RUN=0
FROM_SOURCE=0
declare -A ENV_UPDATES=()

usage() {
  cat <<'EOF'
WanMeter installer CLI

Pemakaian:
  deploy/install.sh [path-ke-binary] [opsi]
  deploy/install.sh --binary /path/atau/url [opsi]
  curl -fsSL https://raw.githubusercontent.com/efzynx/WanMeter/main/deploy/install.sh | sudo bash -s -- [opsi]

Opsi:
  --binary PATH|URL        Binary lokal atau URL binary Linux (mis. URL release).
  --version TAG            Unduh release GitHub untuk tag tertentu (mis. v0.1.0).
  --from-source            Bangun dari source archive GitHub (butuh Go; bukan default).
  --update                 Alias mode update (mempertahankan database dan env).
  --no-start               Pasang file dan service tanpa enable/start/restart.
  --dry-run                Tampilkan rencana tanpa mengubah sistem.
  --bind ADDR              Set WANMETER_BIND (mis. 192.168.1.11:8091).
  --db PATH                Set WANMETER_DB.
  --timezone TZ            Set WANMETER_TIMEZONE (mis. Asia/Jakarta).
  --poll-interval DUR      Set WANMETER_POLL_INTERVAL (mis. 60s, minimum 10s).
  --ssdp-timeout DUR       Set WANMETER_SSDP_TIMEOUT.
  --http-timeout DUR       Set WANMETER_HTTP_TIMEOUT.
  --description-url URL    Set WANMETER_UPNP_DESCRIPTION_URL.
  --control-url URL        Set WANMETER_UPNP_CONTROL_URL.
  --auth-token TOKEN       Set WANMETER_AUTH_TOKEN (secret; hindari shell history).
  --auth-basic-user USER   Set WANMETER_AUTH_BASIC_USER.
  --auth-basic-pass PASS   Set WANMETER_AUTH_BASIC_PASS (secret).
  --log-level LEVEL        Set WANMETER_LOG_LEVEL (debug/info/warn/error).
  --retention-days N       Set WANMETER_RETENTION_DAYS.
  -h, --help               Tampilkan bantuan ini.

Opsi konfigurasi hanya memperbarui key terkait di /etc/wanmeter/wanmeter.env;
baris lain dan nilai yang sudah ada dipertahankan. Installer tidak menimpa
database atau konfigurasi lama, dan tidak mengubah router/DHCP/DNS/firewall.

Bila tidak ada binary lokal, installer mengunduh aset release GitHub
(wanmeter-linux-amd64 atau wanmeter-linux-arm64) secara default sehingga
perangkat seperti STB Armbian tidak perlu build Go. Gunakan --from-source
hanya bila memang ingin membangun dari source archive (Go harus terpasang).
EOF
}

die() {
  echo "Error: $*" >&2
  exit 1
}

log() {
  echo "$*"
}

config_key_for_flag() {
  case "$1" in
    --bind) echo WANMETER_BIND ;;
    --db) echo WANMETER_DB ;;
    --timezone) echo WANMETER_TIMEZONE ;;
    --poll-interval) echo WANMETER_POLL_INTERVAL ;;
    --ssdp-timeout) echo WANMETER_SSDP_TIMEOUT ;;
    --http-timeout) echo WANMETER_HTTP_TIMEOUT ;;
    --description-url) echo WANMETER_UPNP_DESCRIPTION_URL ;;
    --control-url) echo WANMETER_UPNP_CONTROL_URL ;;
    --auth-token) echo WANMETER_AUTH_TOKEN ;;
    --auth-basic-user) echo WANMETER_AUTH_BASIC_USER ;;
    --auth-basic-pass) echo WANMETER_AUTH_BASIC_PASS ;;
    --log-level) echo WANMETER_LOG_LEVEL ;;
    --retention-days) echo WANMETER_RETENTION_DAYS ;;
    *) return 1 ;;
  esac
}

set_config_flag() {
  local flag="$1" value="$2" key
  key="$(config_key_for_flag "${flag}")" || die "Opsi tidak dikenal: ${flag}"
  ENV_UPDATES["${key}"]="${value}"
}

is_secret_key() {
  case "$1" in
    WANMETER_AUTH_TOKEN|WANMETER_AUTH_BASIC_PASS) return 0 ;;
    *) return 1 ;;
  esac
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help)
      usage
      exit 0
      ;;
    --binary)
      [[ $# -ge 2 ]] || die "--binary butuh path atau URL"
      BIN_SRC="$2"
      shift 2
      ;;
    --binary=*)
      BIN_SRC="${1#*=}"
      shift
      ;;
    --version)
      [[ $# -ge 2 ]] || die "--version butuh tag release, mis. v0.1.0"
      RELEASE_VERSION="$2"
      shift 2
      ;;
    --version=*)
      RELEASE_VERSION="${1#*=}"
      shift
      ;;
    --no-start)
      NO_START=1
      shift
      ;;
    --update)
      UPDATE=1
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    --from-source)
      FROM_SOURCE=1
      shift
      ;;
    --bind|--db|--timezone|--poll-interval|--ssdp-timeout|--http-timeout|--description-url|--control-url|--auth-token|--auth-basic-user|--auth-basic-pass|--log-level|--retention-days)
      [[ $# -ge 2 ]] || die "$1 butuh nilai"
      set_config_flag "$1" "$2"
      shift 2
      ;;
    --bind=*|--db=*|--timezone=*|--poll-interval=*|--ssdp-timeout=*|--http-timeout=*|--description-url=*|--control-url=*|--auth-token=*|--auth-basic-user=*|--auth-basic-pass=*|--log-level=*|--retention-days=*)
      set_config_flag "${1%%=*}" "${1#*=}"
      shift
      ;;
    -*)
      echo "Opsi tidak dikenal: $1" >&2
      usage >&2
      exit 2
      ;;
    *)
      if [[ -z "${BIN_SRC}" ]]; then
        BIN_SRC="$1"
        shift
      else
        die "Argumen tidak dikenal: $1"
      fi
      ;;
  esac
done

if [[ "${DRY_RUN}" -eq 0 && "${EUID:-$(id -u)}" -ne 0 ]]; then
  die "Jalankan sebagai root: sudo $0 [opsi] (atau curl ... | sudo bash)"
fi

SCRIPT_PATH="${BASH_SOURCE[0]:-}"
SCRIPT_DIR=""
REPO_ROOT=""
if [[ -n "${SCRIPT_PATH}" && -f "${SCRIPT_PATH}" ]]; then
  SCRIPT_DIR="$(cd "$(dirname "${SCRIPT_PATH}")" && pwd)"
  REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
fi

detect_arch() {
  local arch
  arch="$(uname -m)"
  case "${arch}" in
    aarch64|arm64) echo "arm64" ;;
    x86_64|amd64) echo "amd64" ;;
    *) die "Arsitektur tidak didukung: ${arch} (yang didukung: aarch64/arm64 dan x86_64/amd64)" ;;
  esac
}

ARCH="$(detect_arch)"
TMP_DIR=""
cleanup() {
  if [[ -n "${TMP_DIR}" ]]; then
    rm -rf "${TMP_DIR}"
  fi
}
trap cleanup EXIT

ensure_tmp() {
  if [[ -z "${TMP_DIR}" ]]; then
    TMP_DIR="$(mktemp -d)"
  fi
}

# Bila dijalankan dari repo lokal dan binary belum disebut, cari hasil build lokal.
if [[ -z "${BIN_SRC}" && -n "${REPO_ROOT}" ]]; then
  for candidate in \
    "${REPO_ROOT}/bin/wanmeter-linux-${ARCH}" \
    "${REPO_ROOT}/bin/wanmeter" \
    "${REPO_ROOT}/wanmeter"; do
    if [[ -f "${candidate}" ]]; then
      BIN_SRC="${candidate}"
      break
    fi
  done
fi

local_env_example=""
local_service=""
if [[ -n "${SCRIPT_DIR}" && -f "${SCRIPT_DIR}/wanmeter.env.example" ]]; then
  local_env_example="${SCRIPT_DIR}/wanmeter.env.example"
fi
if [[ -n "${SCRIPT_DIR}" && -f "${SCRIPT_DIR}/systemd/wanmeter.service" ]]; then
  local_service="${SCRIPT_DIR}/systemd/wanmeter.service"
fi

resolve_release_url() {
  if [[ -n "${RELEASE_VERSION}" ]]; then
    echo "${RELEASE_DOWNLOAD_BASE}/${RELEASE_VERSION}/wanmeter-linux-${ARCH}"
  else
    echo "${RELEASE_BASE}/wanmeter-linux-${ARCH}"
  fi
}

if [[ -n "${BIN_SRC}" ]]; then
  if [[ "${BIN_SRC}" == http://* || "${BIN_SRC}" == https://* ]]; then
    binary_source_desc="URL ${BIN_SRC}"
  else
    binary_source_desc="file lokal ${BIN_SRC}"
  fi
elif [[ "${FROM_SOURCE}" -eq 1 ]]; then
  if [[ -n "${RELEASE_VERSION}" ]]; then
    binary_source_desc="build dari source tag ${RELEASE_VERSION} (butuh Go)"
  else
    binary_source_desc="build dari source main (butuh Go)"
  fi
else
  binary_source_desc="release GitHub $(resolve_release_url)"
fi

if [[ "${DRY_RUN}" -eq 1 ]]; then
  echo "Mode dry-run: tidak ada perubahan pada sistem."
  echo "Target binary : ${binary_source_desc}"
  if [[ -n "${local_service}" ]]; then
    echo "Unit systemd  : ${local_service}"
  else
    echo "Unit systemd  : ${RAW_BASE}/deploy/systemd/wanmeter.service"
  fi
  if [[ -n "${local_env_example}" ]]; then
    echo "Contoh env    : ${local_env_example}"
  else
    echo "Contoh env    : ${RAW_BASE}/deploy/wanmeter.env.example"
  fi
  echo "Env file      : /etc/wanmeter/wanmeter.env"
  if [[ "${#ENV_UPDATES[@]}" -gt 0 ]]; then
    echo "Konfigurasi yang diperbarui:"
    for key in "${!ENV_UPDATES[@]}"; do
      if is_secret_key "${key}"; then
        echo "  ${key}=<disembunyikan>"
      else
        echo "  ${key}=${ENV_UPDATES[$key]}"
      fi
    done
  fi
  if [[ "${NO_START}" -eq 1 ]]; then
    echo "Service       : tidak dijalankan (--no-start)"
  else
    echo "Service       : enable dan restart wanmeter.service"
  fi
  exit 0
fi

validate_elf() {
  local file="$1" magic
  [[ -s "${file}" ]] || die "File binary kosong: ${file}"
  magic="$(head -c 4 "${file}" | od -An -tx1 | tr -d ' \t\n')"
  [[ "${magic}" == "7f454c46" ]] || die "File bukan binary ELF Linux yang valid: ${file}"
}

download_file() {
  local url="$1" dest="$2"
  command -v curl >/dev/null 2>&1 || die "curl tidak ditemukan; diperlukan untuk mengunduh ${url}"
  curl -fsSL --retry 2 --connect-timeout 10 -o "${dest}" "${url}"
}

download_binary() {
  local url="$1" dest="$2"
  ensure_tmp
  if download_file "${url}" "${dest}"; then
    validate_elf "${dest}"
    chmod 0755 "${dest}"
    return 0
  fi
  return 1
}

build_from_source() {
  command -v go >/dev/null 2>&1 || return 1
  command -v tar >/dev/null 2>&1 || return 1
  ensure_tmp
  local archive="${TMP_DIR}/source.tar.gz"
  local srcdir="${TMP_DIR}/source"
  local archive_url version_label
  if [[ -n "${RELEASE_VERSION}" ]]; then
    archive_url="${SOURCE_TAG_BASE}/${RELEASE_VERSION}.tar.gz"
    version_label="${RELEASE_VERSION}"
  else
    archive_url="${SOURCE_ARCHIVE}"
    version_label="dev"
  fi
  log "Binary release tidak tersedia; membangun dari source archive (${version_label})..."
  download_file "${archive_url}" "${archive}" || return 1
  mkdir -p "${srcdir}"
  tar -xzf "${archive}" -C "${srcdir}" --strip-components=1 || return 1
  (cd "${srcdir}" && CGO_ENABLED=0 GOOS=linux GOARCH="${ARCH}" go build -trimpath -ldflags "-s -w -X main.version=${version_label}" -o "${TMP_DIR}/wanmeter" ./cmd/wanmeter) || return 1
  validate_elf "${TMP_DIR}/wanmeter"
  return 0
}

if [[ -n "${BIN_SRC}" && ( "${BIN_SRC}" == http://* || "${BIN_SRC}" == https://* ) ]]; then
  log "[1/5] Mengunduh binary dari ${BIN_SRC}"
  ensure_tmp
  download_binary "${BIN_SRC}" "${TMP_DIR}/wanmeter" || die "Gagal mengunduh binary dari ${BIN_SRC}"
  BIN_SRC="${TMP_DIR}/wanmeter"
elif [[ -n "${BIN_SRC}" ]]; then
  [[ -f "${BIN_SRC}" ]] || die "Binary tidak ditemukan: ${BIN_SRC}"
  validate_elf "${BIN_SRC}"
  log "[1/5] Memakai binary lokal ${BIN_SRC}"
elif [[ "${FROM_SOURCE}" -eq 1 ]]; then
  log "[1/5] Membangun binary dari source (--from-source)..."
  build_from_source || die "Gagal membangun dari source. Pastikan Go dan tar tersedia, atau gunakan binary release/--binary."
  BIN_SRC="${TMP_DIR}/wanmeter"
else
  url="$(resolve_release_url)"
  log "[1/5] Mengunduh binary release GitHub: ${url}"
  ensure_tmp
  if download_binary "${url}" "${TMP_DIR}/wanmeter"; then
    BIN_SRC="${TMP_DIR}/wanmeter"
  else
    die "Aset release tidak dapat diunduh dari ${url}. Pastikan release dengan asset wanmeter-linux-${ARCH} sudah dipublikasikan, gunakan --version TAG yang benar, atau sediakan --binary /path/ke/wanmeter-linux-${ARCH}. Installer tidak membangun Go secara otomatis; gunakan --from-source bila memang ingin build lokal."
  fi
fi

if [[ -z "${local_env_example}" ]]; then
  ensure_tmp
  local_env_example="${TMP_DIR}/wanmeter.env.example"
  log "Mengunduh contoh konfigurasi..."
  download_file "${RAW_BASE}/deploy/wanmeter.env.example" "${local_env_example}" || die "Gagal mengunduh contoh konfigurasi"
fi
if [[ -z "${local_service}" ]]; then
  ensure_tmp
  local_service="${TMP_DIR}/wanmeter.service"
  log "Mengunduh unit systemd..."
  download_file "${RAW_BASE}/deploy/systemd/wanmeter.service" "${local_service}" || die "Gagal mengunduh unit systemd"
fi

log "[2/5] Memasang binary ke /usr/local/bin/wanmeter"
install -m 0755 -o root -g root "${BIN_SRC}" /usr/local/bin/wanmeter

log "[3/5] Menyiapkan user, direktori, dan konfigurasi"
if ! getent group wanmeter >/dev/null 2>&1; then
  groupadd --system wanmeter
fi
if ! id -u wanmeter >/dev/null 2>&1; then
  nologin_shell="/usr/sbin/nologin"
  if [[ ! -x "${nologin_shell}" ]]; then
    nologin_shell="/bin/false"
  fi
  useradd --system --gid wanmeter --home-dir /var/lib/wanmeter --no-create-home --shell "${nologin_shell}" wanmeter
fi
install -d -m 0750 -o wanmeter -g wanmeter /var/lib/wanmeter
install -d -m 0755 -o root -g root /etc/wanmeter

if [[ ! -f /etc/wanmeter/wanmeter.env ]]; then
  install -m 0640 -o root -g wanmeter "${local_env_example}" /etc/wanmeter/wanmeter.env
  log "  /etc/wanmeter/wanmeter.env dibuat dari contoh."
else
  log "  /etc/wanmeter/wanmeter.env dipertahankan."
  chown root:wanmeter /etc/wanmeter/wanmeter.env
  chmod 0640 /etc/wanmeter/wanmeter.env
fi

set_env_value() {
  local file="$1" key="$2" val="$3" tmp
  tmp="$(mktemp "${file}.XXXXXX")"
  ENV_VAL="${val}" awk -v k="${key}" '
    BEGIN { done = 0 }
    $0 ~ "^[[:space:]]*" k "=" {
      if (!done) {
        print k "=" ENVIRON["ENV_VAL"]
        done = 1
      }
      next
    }
    { print }
    END {
      if (!done) {
        print k "=" ENVIRON["ENV_VAL"]
      }
    }
  ' "${file}" > "${tmp}"
  cat "${tmp}" > "${file}"
  rm -f "${tmp}"
}

if [[ "${#ENV_UPDATES[@]}" -gt 0 ]]; then
  log "  Memperbarui konfigurasi:"
  for key in "${!ENV_UPDATES[@]}"; do
    set_env_value /etc/wanmeter/wanmeter.env "${key}" "${ENV_UPDATES[$key]}"
    log "    ${key}"
  done
  chown root:wanmeter /etc/wanmeter/wanmeter.env
  chmod 0640 /etc/wanmeter/wanmeter.env
fi

log "[4/5] Memasang unit systemd"
install -m 0644 -o root -g root "${local_service}" /etc/systemd/system/wanmeter.service
systemctl daemon-reload

if [[ "${NO_START}" -eq 1 ]]; then
  log "[5/5] Service tidak dijalankan (--no-start)"
  log "Jalankan manual bila siap: sudo systemctl enable --now wanmeter.service"
else
  log "[5/5] Mengaktifkan dan menjalankan service"
  systemctl enable wanmeter.service >/dev/null
  systemctl restart wanmeter.service
  sleep 1
  if systemctl is-active --quiet wanmeter.service; then
    log "WanMeter aktif."
  else
    echo "WanMeter belum aktif. Periksa: journalctl -u wanmeter.service -n 50 --no-pager" >&2
    exit 1
  fi
fi

if [[ "${UPDATE}" -eq 1 ]]; then
  log "Update selesai. Database dan konfigurasi lama dipertahankan."
fi

echo
echo "Verifikasi:"
echo "  systemctl is-active wanmeter.service"
echo "  curl http://192.168.1.11:8091/api/health"
echo "  curl http://192.168.1.11:8091/api/status"
echo "  journalctl -u wanmeter.service -f"
echo
echo "Edit /etc/wanmeter/wanmeter.env bila perlu, lalu jalankan:"
echo "  sudo systemctl restart wanmeter.service"
echo
echo "WanMeter tidak mengubah konfigurasi router, DHCP, DNS, firewall, atau port forwarding UPnP."
