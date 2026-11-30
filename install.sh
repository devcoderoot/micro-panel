#!/bin/sh
# Micro Panel installer.  https://micropanel.biz.id
#
#   curl -fsSL https://micropanel.biz.id/install.sh | sh
#
# Installs nginx 1.30.7 with the pagespeed module and the panel itself (ModSecurity is added when it is switched on). PHP, Node.js and the database are not installed here:
# pick the ones you want later on the Services page of the panel.
#
# Optional environment variables:
#   MCP_VERSION    release to install, such as 1.0.0 (default: the latest release)
#   MCP_PANEL_PORT HTTPS port of the panel (default: 2610)
set -eu

REPO="devcoderoot/micro-panel"
# The MCP_ prefix matters: /etc/os-release, sourced below, sets VERSION, ID and others.
MCP_WANT="${MCP_VERSION:-}"
MCP_PORT="${MCP_PANEL_PORT:-2610}"

say()  { printf '\033[1;36m==>\033[0m %s\n' "$*"; }
die()  { printf '\033[1;31mError:\033[0m %s\n' "$*" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || die "run this as root (for example: curl -fsSL https://micropanel.biz.id/install.sh | sudo sh)"
[ "$(uname -s)" = "Linux" ] || die "Micro Panel runs on Linux only"
case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) die "unsupported CPU $(uname -m); Micro Panel needs x86_64 or arm64 (aarch64)" ;;
esac
command -v systemctl >/dev/null 2>&1 || die "systemd is required"

[ -r /etc/os-release ] || die "cannot read /etc/os-release"
# shellcheck disable=SC1091
. /etc/os-release
# AlmaLinux and Rocky Linux give the minor release in VERSION_ID (9.8, 10.2), CentOS Stream only the major one.
MCP_FAMILY=debian
case "${ID:-}:${VERSION_ID:-}" in
  ubuntu:22.04|ubuntu:24.04|ubuntu:26.04|debian:12|debian:13) ;;
  almalinux:9|almalinux:9.*|almalinux:10|almalinux:10.*|rocky:9|rocky:9.*|rocky:10|rocky:10.*|centos:9|centos:10) MCP_FAMILY=el ;;
  *) die "unsupported system ${PRETTY_NAME:-unknown}; supported: Ubuntu 22.04, 24.04, 26.04, Debian 12, 13, AlmaLinux, Rocky Linux and CentOS Stream 9, 10" ;;
esac
case "$MCP_PORT" in ''|*[!0-9]*) die "MCP_PANEL_PORT must be a number" ;; esac

if ! command -v curl >/dev/null 2>&1 || ! command -v sha256sum >/dev/null 2>&1; then
  say "Installing curl"
  if [ "$MCP_FAMILY" = el ]; then
    # The images ship curl-minimal, which gives the curl command; asking for curl would conflict with it.
    dnf -y -q install ca-certificates coreutils || die "dnf could not install coreutils"
  else
    DEBIAN_FRONTEND=noninteractive apt-get update -qq
    DEBIAN_FRONTEND=noninteractive apt-get install -y -qq curl ca-certificates coreutils
  fi
fi

case "$MCP_WANT" in ''|v[0-9]*|[0-9]*) ;; *) die "MCP_VERSION must look like 1.0.0" ;; esac
case "$MCP_WANT" in *[!0-9A-Za-z.v-]*) die "MCP_VERSION must look like 1.0.0" ;; esac
if [ -n "$MCP_WANT" ]; then
  BASE="https://github.com/$REPO/releases/download/v${MCP_WANT#v}"
else
  BASE="https://github.com/$REPO/releases/latest/download"
fi

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT INT TERM

say "Downloading Micro Panel ($ARCH)"
curl -fsSL --proto '=https' --retry 3 -o "$TMP/mcp" "$BASE/mcp_linux_$ARCH"
curl -fsSL --proto '=https' --retry 3 -o "$TMP/SHA256SUMS" "$BASE/SHA256SUMS"
want=$(awk -v f="mcp_linux_$ARCH" '$2 == f { print $1 }' "$TMP/SHA256SUMS")
got=$(sha256sum "$TMP/mcp" | cut -d' ' -f1)
[ -n "$want" ] || die "SHA256SUMS has no entry for mcp_linux_$ARCH"
[ "$want" = "$got" ] || die "checksum mismatch for mcp_linux_$ARCH (expected $want, got $got); nothing was installed"
chmod 0755 "$TMP/mcp"
# The copy to off-site storage is a second program, mcp-cloud (mcp with rclone).
HAVE_CLOUD=0
if awk -v f="mcp-cloud_linux_$ARCH" '$2 == f { found = 1 } END { exit !found }' "$TMP/SHA256SUMS"; then
  curl -fsSL --proto '=https' --retry 3 -o "$TMP/mcp-cloud" "$BASE/mcp-cloud_linux_$ARCH"
  want=$(awk -v f="mcp-cloud_linux_$ARCH" '$2 == f { print $1 }' "$TMP/SHA256SUMS")
  got=$(sha256sum "$TMP/mcp-cloud" | cut -d' ' -f1)
  [ "$want" = "$got" ] || die "checksum mismatch for mcp-cloud_linux_$ARCH (expected $want, got $got); nothing was installed"
  chmod 0755 "$TMP/mcp-cloud"
  HAVE_CLOUD=1
fi
say "Micro Panel $("$TMP/mcp" version), checksum OK"

if [ -x /usr/local/bin/mcp ] && [ -f /etc/systemd/system/mcp-web.service ]; then
  # Already installed: replace the program only. Running the whole plan again would rewrite settings chosen since
  # (the phpMyAdmin port in mcp-web.service, for one).
  say "Micro Panel is already installed ($(/usr/local/bin/mcp version)); updating the program"
  install -m 0755 "$TMP/mcp" /usr/local/bin/mcp
  [ "$HAVE_CLOUD" = 1 ] && install -m 0755 "$TMP/mcp-cloud" /usr/local/bin/mcp-cloud
  systemctl restart mcp-root mcp-web
  # Bring the files a first install writes up to date (the panel on its socket).
  rc=0
  /usr/local/bin/mcp panel migrate -apply || rc=$?
  [ "$rc" -eq 0 ] || [ "$rc" -eq 2 ] || die "mcp panel migrate failed; the program was updated, run it again once the cause is fixed"
  say "Updated to $(/usr/local/bin/mcp version)"
  exit 0
fi

say "Installing nginx, its modules and the panel (this takes a few minutes)"
[ "$HAVE_CLOUD" = 1 ] && install -m 0755 "$TMP/mcp-cloud" /usr/local/bin/mcp-cloud
"$TMP/mcp" plan -engine none -panel -panel-port "$MCP_PORT" -apply

IP=$(ip -4 route get 1.1.1.1 2>/dev/null | awk '{ for (i = 1; i < NF; i++) if ($i == "src") { print $(i + 1); exit } }')
[ -n "$IP" ] || IP="<server-ip>"
# The setup page opens only with the key in this link.
SETUP=$(/usr/local/bin/mcp web setup-link -quiet 2>/dev/null || true)
[ -n "$SETUP" ] || SETUP="https://$IP:$MCP_PORT/setup"

cat <<EOF

  Micro Panel is installed.

  1. Open the panel now and create the administrator account:

       $SETUP

     The certificate is self-signed for now, so the browser shows a warning; continue to the page.
     Keep this link to yourself: it opens the setup page until the account exists.
     Lost it? Run: mcp web setup-link

  2. Install what your websites need on the Services page:
     PHP (7.0 to 8.5), Node.js (18 to 24), MariaDB or MySQL, phpMyAdmin.

  3. Add a website, point its domain to $IP and turn on SSL.

  If your provider has a firewall, open TCP ports 80, 443 and $MCP_PORT.
EOF
if [ "$MCP_FAMILY" = el ]; then
  cat <<EOF
  On this system firewalld was turned off: the panel manages the firewall itself (Firewall page).
  SELinux stays on; the panel labels the folders of the websites for nginx and PHP-FPM.
EOF
fi
cat <<EOF
  Forgot the password later? Run: mcp web passwd
  Documentation: https://micropanel.biz.id

  ---
EOF
