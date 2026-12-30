#!/usr/bin/env bash
# CLI praktis WanMeter untuk build, menjalankan lokal, mock UPnP, dan operasi service.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VERSION="$(git -C "${ROOT}" describe --tags --always --dirty 2>/dev/null || echo dev)"
BIN_DIR="${ROOT}/bin"

usage() {
  cat <<'EOF'
WanMeter CLI

Pemakaian:
  ./run.sh [perintah] [opsi]

Tanpa perintah: menjalankan WanMeter lokal di 127.0.0.1:8091 dengan database
./data/wanmeter.db. Opsi -bind/-db dan flag WanMeter lain bisa diteruskan
langsung, misalnya: ./run.sh -bind 127.0.0.1:9000 -db ./data/uji.db

Perintah:
  run [opsi]               Jalankan WanMeter lokal (default bila tanpa perintah).
  dev [opsi]               Jalankan mock UPnP + WanMeter lokal sekaligus.
  mock [opsi]              Jalankan mock router UPnP (lihat ./run.sh mock --help).
  build [host|amd64|arm64|all]  Build binary ke ./bin (default: host).
  test                     Jalankan go test ./...
  vet                      Jalankan go vet ./...
  fmt                      Jalankan gofmt -w .
  check                    test + vet + build linux/amd64 + linux/arm64.
  install [opsi]           Jalankan deploy/install.sh (lihat ./run.sh install --help).
  update [opsi]            Update binary/service via deploy/install.sh --update.
  uninstall [opsi]         Jalankan deploy/uninstall.sh.
  start|stop|restart       Kontrol service systemd wanmeter.service.
  status                   Tampilkan status service dan health API.
  logs                     Ikuti log journalctl wanmeter.service.
  version, --version, -V   Cetak versi WanMeter.
  help, --help, -h         Tampilkan bantuan ini.

Variabel lingkungan lokal:
  WANMETER_BIND            Override bind default run (default 127.0.0.1:8091).
  WANMETER_DB              Override database default run (default ./data/wanmeter.db).
  WANMETER_LOCAL_URL       Override URL health check untuk perintah status.
  WANMETER_MOCK_PORT       Port mock UPnP untuk perintah dev (default 19000).
EOF
}

die() {
  echo "Error: $*" >&2
  exit 1
}

require_go() {
  command -v go >/dev/null 2>&1 || die "Go tidak ditemukan di PATH."
}

build_binary() {
  require_go
  mkdir -p "${BIN_DIR}"
  (cd "${ROOT}" && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o "${BIN_DIR}/wanmeter" ./cmd/wanmeter)
}

build_mock() {
  require_go
  mkdir -p "${BIN_DIR}"
  (cd "${ROOT}" && CGO_ENABLED=0 go build -trimpath -o "${BIN_DIR}/mockupnp" ./cmd/mockupnp)
}

service_health_url() {
  if [[ -n "${WANMETER_LOCAL_URL:-}" ]]; then
    echo "${WANMETER_LOCAL_URL}"
    return
  fi
  local bind=""
  if [[ -r /etc/wanmeter/wanmeter.env ]]; then
    bind="$(grep -E '^WANMETER_BIND=' /etc/wanmeter/wanmeter.env 2>/dev/null | tail -n 1 | cut -d= -f2- || true)"
  fi
  if [[ -n "${bind}" ]]; then
    bind="${bind/0.0.0.0/127.0.0.1}"
    echo "http://${bind}"
  else
    echo "http://127.0.0.1:8091"
  fi
}

cmd="${1:-run}"
if [[ $# -gt 0 ]]; then
  shift
fi

case "${cmd}" in
  -h|--help|help)
    usage
    exit 0
    ;;
  version|--version|-V)
    echo "wanmeter ${VERSION}"
    exit 0
    ;;
  run)
    build_binary
    export WANMETER_BIND="${WANMETER_BIND:-127.0.0.1:8091}"
    export WANMETER_DB="${WANMETER_DB:-${ROOT}/data/wanmeter.db}"
    exec "${BIN_DIR}/wanmeter" "$@"
    ;;
  mock)
    build_mock
    exec "${BIN_DIR}/mockupnp" "$@"
    ;;
  dev)
    build_binary
    build_mock
    mock_port="${WANMETER_MOCK_PORT:-19000}"
    mock_log="${TMPDIR:-/tmp}/wanmeter-mock-${mock_port}.log"
    "${BIN_DIR}/mockupnp" -listen "127.0.0.1:${mock_port}" \
      -rx 3904000000 -tx 1700000000 -rate-rx 800000 -rate-tx 120000 \
      >"${mock_log}" 2>&1 &
    mock_pid=$!
    cleanup_dev() {
      kill "${mock_pid}" >/dev/null 2>&1 || true
      wait "${mock_pid}" >/dev/null 2>&1 || true
    }
    trap cleanup_dev EXIT INT TERM
    sleep 0.5
    export WANMETER_BIND="${WANMETER_BIND:-127.0.0.1:8091}"
    export WANMETER_DB="${WANMETER_DB:-${ROOT}/data/wanmeter-dev.db}"
    export WANMETER_UPNP_DESCRIPTION_URL="${WANMETER_UPNP_DESCRIPTION_URL:-http://127.0.0.1:${mock_port}/rootDesc.xml}"
    echo "Mock UPnP berjalan di http://127.0.0.1:${mock_port}/rootDesc.xml (pid ${mock_pid}, log ${mock_log})"
    echo "WanMeter lokal: http://${WANMETER_BIND}"
    "${BIN_DIR}/wanmeter" "$@"
    ;;
  build)
    target="${1:-host}"
    case "${target}" in
      host)
        build_binary
        echo "Built ${BIN_DIR}/wanmeter"
        ;;
      amd64|linux-amd64)
        require_go
        make -C "${ROOT}" build-linux-amd64 VERSION="${VERSION}"
        ;;
      arm64|linux-arm64)
        require_go
        make -C "${ROOT}" build-linux-arm64 VERSION="${VERSION}"
        ;;
      all)
        require_go
        make -C "${ROOT}" build-linux-amd64 build-linux-arm64 VERSION="${VERSION}"
        ;;
      *)
        die "Target build tidak dikenal: ${target} (gunakan host, amd64, arm64, atau all)"
        ;;
    esac
    ;;
  test)
    require_go
    (cd "${ROOT}" && go test ./...)
    ;;
  vet)
    require_go
    (cd "${ROOT}" && go vet ./...)
    ;;
  fmt)
    require_go
    (cd "${ROOT}" && gofmt -w .)
    ;;
  check)
    require_go
    make -C "${ROOT}" check VERSION="${VERSION}"
    ;;
  install)
    exec "${ROOT}/deploy/install.sh" "$@"
    ;;
  update)
    exec "${ROOT}/deploy/install.sh" --update "$@"
    ;;
  uninstall)
    exec "${ROOT}/deploy/uninstall.sh" "$@"
    ;;
  start|stop|restart)
    command -v systemctl >/dev/null 2>&1 || die "systemctl tidak ditemukan."
    systemctl "${cmd}" wanmeter.service
    echo "wanmeter.service: ${cmd} selesai"
    ;;
  status)
    if command -v systemctl >/dev/null 2>&1; then
      systemctl status wanmeter.service --no-pager || true
    else
      echo "systemctl tidak ditemukan."
    fi
    url="$(service_health_url)"
    echo
    echo "Health ${url}/api/health:"
    if command -v curl >/dev/null 2>&1; then
      curl -fsS --max-time 3 "${url}/api/health" || echo "(tidak dapat dihubungi)"
      echo
    else
      echo "curl tidak ditemukan; buka manual ${url}/api/health"
    fi
    ;;
  logs)
    command -v journalctl >/dev/null 2>&1 || die "journalctl tidak ditemukan."
    exec journalctl -u wanmeter.service -f
    ;;
  -*)
    # Teruskan flag langsung ke perintah run, mis. ./run.sh -bind 127.0.0.1:9000.
    build_binary
    export WANMETER_BIND="${WANMETER_BIND:-127.0.0.1:8091}"
    export WANMETER_DB="${WANMETER_DB:-${ROOT}/data/wanmeter.db}"
    exec "${BIN_DIR}/wanmeter" "${cmd}" "$@"
    ;;
  *)
    echo "Perintah tidak dikenal: ${cmd}" >&2
    echo >&2
    usage >&2
    exit 2
    ;;
esac
