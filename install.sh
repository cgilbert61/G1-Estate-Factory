#!/usr/bin/env bash
set -euo pipefail

echo "========================================================================"
echo "  G1 Estate Factory — One-Click Linux/macOS Launcher (G1163RT Security Labs)"
echo "========================================================================"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export ESTATE_HOST_DIR="${ESTATE_HOST_DIR:-${SCRIPT_DIR}/estates}"
export G1_DISCOVERY_HOST_DIR="${G1_DISCOVERY_HOST_DIR:-${HOME}/.g1/estates}"
mkdir -p "${ESTATE_HOST_DIR}" "${G1_DISCOVERY_HOST_DIR}"

echo "[1/3] Building custom live-tier images (tls-server + ssh-server)..."
docker build -t g1-estate-factory/tls-server:local -f "${SCRIPT_DIR}/images/tls-server/Dockerfile" "${SCRIPT_DIR}"
docker build -t g1-estate-factory/ssh-server:local -f "${SCRIPT_DIR}/images/ssh-server/Dockerfile" "${SCRIPT_DIR}"
docker build -t g1-estate-factory/nginx-openssl:local -f "${SCRIPT_DIR}/images/nginx-openssl/Dockerfile" "${SCRIPT_DIR}"

echo "[2/3] Starting G1 Estate Factory GUI via Docker Compose on http://localhost:8090 ..."
docker compose -f "${SCRIPT_DIR}/docker-compose.yml" up -d --build

echo "[3/3] Polling http://localhost:8090/healthz ..."
for _ in $(seq 1 20); do
  if curl -fsS http://127.0.0.1:8090/healthz >/dev/null 2>&1; then
    echo ""
    echo "[READY] G1 Estate Factory Web GUI is live at: http://localhost:8090"
    echo "[DIR]   Estates workspace:                    ${ESTATE_HOST_DIR}"
    exit 0
  fi
  sleep 1
done

echo "[WARN] Container started but /healthz did not respond within 20s. Check: docker logs g1-estate-factory-gui"
exit 1
