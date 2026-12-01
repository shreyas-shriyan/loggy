#!/bin/sh
# Install loggy — the latest release from GitHub.
#
# Usage:
#   curl -sSfL https://raw.githubusercontent.com/shreyas-shriyan/loggy/main/install.sh | sh
#
# Override the install directory:
#   INSTALL_DIR=~/.local/bin curl -sSfL ... | sh
set -e

REPO="shreyas-shriyan/loggy"
INSTALL_DIR="${INSTALL_DIR:-}"

# ── OS / arch detection ────────────────────────────────────────────────────────
os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"

case "$arch" in
  x86_64)        arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  *)
    echo "Unsupported architecture: $arch" >&2
    exit 1
    ;;
esac

case "$os" in
  linux|darwin) ;;
  *)
    echo "Unsupported OS: $os" >&2
    echo "For Windows (PowerShell), run:" >&2
    echo "  irm https://raw.githubusercontent.com/${REPO}/main/install.ps1 | iex" >&2
    exit 1
    ;;
esac

# ── HTTP fetch helper ─────────────────────────────────────────────────────────
if command -v curl >/dev/null 2>&1; then
  fetch_to() { curl -sSfL -o "$2" "$1"; }
elif command -v wget >/dev/null 2>&1; then
  fetch_to() { wget -qO "$2" "$1"; }
else
  echo "curl or wget is required" >&2
  exit 1
fi

# ── Download to temp dir ──────────────────────────────────────────────────────
# Resolve the latest release via github.com/releases/latest/download (instead of
# api.github.com) so shared/NAT IPs do not hit the unauthenticated API rate limit.
tmp="$(mktemp -d)"
# shellcheck disable=SC2064
trap 'rm -rf "$tmp"' EXIT

checksum_url="https://github.com/${REPO}/releases/latest/download/checksums.txt"
fetch_to "$checksum_url" "${tmp}/checksums.txt"

# ── Resolve latest version ────────────────────────────────────────────────────
latest="$(tr -d '\r' < "${tmp}/checksums.txt" \
          | grep -E "^[0-9a-fA-F]{64}[[:space:]]+\*?loggy_.+_${os}_${arch}\.tar\.gz$" \
          | head -n 1 \
          | sed "s/.*loggy_\(.*\)_${os}_${arch}\.tar\.gz$/\1/")"

if [ -z "$latest" ]; then
  echo "Could not determine the latest release version." >&2
  exit 1
fi

echo "Installing loggy v${latest} (${os}/${arch})..."

# ── Build URLs ────────────────────────────────────────────────────────────────
base="loggy_${latest}_${os}_${arch}"
archive_url="https://github.com/${REPO}/releases/download/v${latest}/${base}.tar.gz"

fetch_to "$archive_url" "${tmp}/${base}.tar.gz"

# ── Verify checksum ───────────────────────────────────────────────────────────
cd "$tmp"
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum --ignore-missing -c checksums.txt
elif command -v shasum >/dev/null 2>&1; then
  shasum -a 256 --ignore-missing -c checksums.txt
else
  echo "Warning: sha256sum/shasum not found — skipping checksum verification." >&2
fi

# ── Extract binary ────────────────────────────────────────────────────────────
tar -xzf "${base}.tar.gz" loggy

# ── Choose install directory ──────────────────────────────────────────────────
if [ -z "$INSTALL_DIR" ]; then
  if [ -w /usr/local/bin ]; then
    INSTALL_DIR="/usr/local/bin"
  else
    INSTALL_DIR="${HOME}/.local/bin"
    mkdir -p "$INSTALL_DIR"
  fi
fi

mv loggy "${INSTALL_DIR}/loggy"
chmod +x "${INSTALL_DIR}/loggy"

echo ""
echo "loggy v${latest} installed to ${INSTALL_DIR}/loggy"

# ── PATH reminder ─────────────────────────────────────────────────────────────
case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *)
    echo ""
    echo "NOTE: ${INSTALL_DIR} is not in your PATH."
    echo "Add the following line to your shell profile (~/.bashrc, ~/.zshrc, etc.):"
    echo "  export PATH=\"${INSTALL_DIR}:\$PATH\""
    ;;
esac
