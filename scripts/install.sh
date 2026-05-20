#!/bin/sh
set -eu

REPO="${REPO:-we11adam/trafix}"
BIN_NAME="${BIN_NAME:-trafix}"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
VERSION="${VERSION:-latest}"

log() {
  printf '%s\n' "$*"
}

fail() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || fail "required command not found: $1"
}

detect_target() {
  os="$(uname -s | tr '[:upper:]' '[:lower:]')"
  arch="$(uname -m | tr '[:upper:]' '[:lower:]')"
  bin_ext=""

  case "$os" in
    linux) os="linux" ;;
    darwin) os="darwin" ;;
    mingw*|msys*|cygwin*) os="windows"; bin_ext=".exe" ;;
    *) fail "unsupported operating system: $os" ;;
  esac

  case "$arch" in
    x86_64|amd64) arch="amd64" ;;
    arm64|aarch64) arch="arm64" ;;
    *) fail "unsupported architecture: $arch" ;;
  esac

  target="${os}-${arch}"
}

need_cmd curl
need_cmd tar
need_cmd uname
need_cmd mktemp

target=""
bin_ext=""
detect_target
asset="${BIN_NAME}-${target}.tar.gz"
archive_bin="${BIN_NAME}-${target}${bin_ext}"
install_bin="${BIN_NAME}${bin_ext}"

if [ "$VERSION" = "latest" ]; then
  url="https://github.com/${REPO}/releases/latest/download/${asset}"
else
  url="https://github.com/${REPO}/releases/download/${VERSION}/${asset}"
fi

tmp_dir="$(mktemp -d)"
cleanup() {
  rm -rf "$tmp_dir"
}
trap cleanup EXIT INT TERM

log "Downloading ${asset}"
curl -fsSL "$url" -o "$tmp_dir/$asset"

tar -xzf "$tmp_dir/$asset" -C "$tmp_dir"
mkdir -p "$INSTALL_DIR"

src="$tmp_dir/$archive_bin"
[ -f "$src" ] || fail "release archive did not contain $archive_bin"

cp "$src" "$INSTALL_DIR/$install_bin"
chmod 0755 "$INSTALL_DIR/$install_bin"

log "Installed ${BIN_NAME} to ${INSTALL_DIR}/${install_bin}"

case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) log "Note: ${INSTALL_DIR} is not in PATH" ;;
esac
