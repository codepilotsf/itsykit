#!/bin/sh
set -eu

stage=$1
case "$stage" in /tmp/itsy-setup.*) ;; *) echo "Invalid staging directory" >&2; exit 1;; esac
test "$(id -u)" = 0 || { echo "Installation requires root or sudo." >&2; exit 1; }
. /etc/os-release
test "$ID" = ubuntu || { echo "Ubuntu is required." >&2; exit 1; }
case "$VERSION_ID" in 22.04|24.04|26.04) ;; *) echo "Unsupported Ubuntu release." >&2; exit 1;; esac
test -d /run/systemd/system
command -v ss >/dev/null || { echo "The ss command (iproute2) is required for the port check." >&2; exit 1; }
# Check every IPv4/IPv6 TCP and UDP listener, including HTTPS/QUIC. Only the
# verified ItsyKit main process and canonical systemd socket may be exempted.
check_web_ports() {
  allowed_pid=0
  allowed_systemd=0
  if test "${1:-}" = --reinstall; then
    allowed_pid=$(systemctl show itsy.service --property=MainPID --value) || return 1
    case "$allowed_pid" in ''|*[!0-9]*) allowed_pid=0;; esac
    if test "$allowed_pid" != 0; then
      executable=$(readlink "/proc/$allowed_pid/exe") || return 1
      if test "$executable" != /usr/local/bin/itsy-server; then allowed_pid=0; fi
    fi
    # PID 1 may retain ItsyKit's listening descriptors. Exempt it only for the
    # exact active socket unit, loaded without overrides or pending changes.
    if cmp -s "$stage/itsy.socket" /etc/systemd/system/itsy.socket &&
       socket_fragment=$(systemctl show itsy.socket --property=FragmentPath --value) &&
       socket_dropins=$(systemctl show itsy.socket --property=DropInPaths --value) &&
       socket_reload=$(systemctl show itsy.socket --property=NeedDaemonReload --value) &&
       test "$socket_fragment" = /etc/systemd/system/itsy.socket &&
       test -z "$socket_dropins" && test "$socket_reload" = no &&
       systemctl is-active --quiet itsy.socket; then
      allowed_systemd=1
    fi
  fi
  for protocol in t u; do
    listeners=$(ss -H -ln${protocol}p '( sport = :80 or sport = :443 )') || {
      echo "Could not check ports 80 and 443. Setup stopped." >&2
      return 1
    }
    test -n "$listeners" || continue
    printf '%s\n' "$listeners" | while IFS= read -r listener; do
      pids=$(printf '%s\n' "$listener" | grep -o 'pid=[0-9]*' | cut -d= -f2)
      if test -z "$pids"; then
        echo "Ports 80 or 443 are in use, but their owner could not be verified. Setup stopped." >&2
        exit 1
      fi
      for pid in $pids; do
        if test "$pid" = 1 && test "$allowed_systemd" = 1 && test "$protocol" = t; then continue; fi
        if test "$allowed_pid" = 0 || test "$pid" != "$allowed_pid"; then
          echo "Another service is using port 80 or 443. Stop it before running ItsyKit setup." >&2
          exit 1
        fi
      done
    done || return 1
  done
}

# This must precede backups, service stops, and any installation changes.
check_web_ports "${2:-}"
# Reinstallation is opt-in and only applies to a recognizable installation.
# Preserve the old files rather than recursively deleting site data.
reuse_account=0
if test "${2:-}" = --reinstall; then
  for path in /usr/local/bin/itsy-server /etc/itsy /etc/systemd/system/itsy.service /etc/systemd/system/itsy.socket /var/lib/itsy; do
    test ! -L "$path" || { echo "Refusing to replace a symlink: $path" >&2; exit 1; }
  done
  test -f /usr/local/bin/itsy-server
  test -f /etc/itsy/server.json
  test -f /etc/systemd/system/itsy.service
  for file in itsy-server server.json itsy.service itsy.socket; do
    test -f "$stage/$file" && test ! -L "$stage/$file"
  done
  getent passwd itsy >/dev/null
  getent group itsy >/dev/null
  backup=$(mktemp -d /var/backups/itsy.XXXXXXXXXX)
  chmod 0700 "$backup"
  echo "Previous installation backup: $backup"
  systemctl disable --now itsy.service
  if test -f /etc/systemd/system/itsy.socket; then
    systemctl disable --now itsy.socket
    mv /etc/systemd/system/itsy.socket "$backup/itsy.socket"
  fi
  mv /usr/local/bin/itsy-server "$backup/itsy-server"
  mv /etc/itsy "$backup/config"
  mv /etc/systemd/system/itsy.service "$backup/itsy.service"
  if test -e /var/lib/itsy; then mv /var/lib/itsy "$backup/data"; fi
  systemctl daemon-reload
  reuse_account=1
fi
# Recheck after stopping ItsyKit, before installing replacement files.
check_web_ports

# Setup is deliberately a first-install operation. Never replace existing data,
# binaries, configuration, accounts, or administrator-managed service units.
for path in /usr/local/bin/itsy-server /etc/itsy /etc/systemd/system/itsy.service /etc/systemd/system/itsy.socket /var/lib/itsy; do
  if test -e "$path" || test -L "$path"; then
    echo "Refusing to replace existing $path. Setup is for a fresh installation." >&2
    exit 1
  fi
done
if test "$reuse_account" = 0 && { getent passwd itsy >/dev/null || getent group itsy >/dev/null; }; then
  echo "The itsy account or group already exists; refusing to repurpose it." >&2
  exit 1
fi
if systemctl cat itsy.service >/dev/null 2>&1 || systemctl cat itsy.socket >/dev/null 2>&1; then
  echo "An itsy.service or itsy.socket unit already exists." >&2
  exit 1
fi
for file in itsy-server server.json itsy.service itsy.socket; do
  test -f "$stage/$file" && test ! -L "$stage/$file"
done

installed_binary=0
installed_config=0
installed_unit=0
installed_socket=0
success=0
cleanup() {
  if test "$success" = 0; then
    if test "$installed_socket" = 1; then
      systemctl disable --now itsy.socket >/dev/null 2>&1 || true
      rm -f /etc/systemd/system/itsy.socket
    fi
    if test "$installed_unit" = 1; then
      systemctl disable --now itsy.service >/dev/null 2>&1 || true
      rm -f /etc/systemd/system/itsy.service
      systemctl daemon-reload || true
    fi
    if test "$installed_binary" = 1; then rm -f /usr/local/bin/itsy-server; fi
    if test "$installed_config" = 1; then rm -f /etc/itsy/server.json /etc/itsy/deploy.lock; rmdir /etc/itsy || true; fi
    echo "Install failed. Any created itsy account and /var/lib/itsy were retained for inspection." >&2
  fi
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

if test "$reuse_account" = 0; then
  useradd --system --user-group --home-dir /var/lib/itsy --no-create-home --shell /usr/sbin/nologin itsy
fi
install -d -o root -g root -m 0755 /var/lib/itsy
install -d -o root -g root -m 0755 /var/lib/itsy/sites
install -d -o itsy -g itsy -m 0700 /var/lib/itsy/certs
install -d -m 0755 /etc/itsy
installed_config=1
install -o itsy -g itsy -m 0600 /dev/null /etc/itsy/deploy.lock
install -m 0644 "$stage/server.json" /etc/itsy/server.json
installed_binary=1
install -m 0755 "$stage/itsy-server" /usr/local/bin/itsy-server
installed_unit=1
install -m 0644 "$stage/itsy.service" /etc/systemd/system/itsy.service
installed_socket=1
install -m 0644 "$stage/itsy.socket" /etc/systemd/system/itsy.socket
systemctl daemon-reload
systemctl enable --now itsy.socket itsy.service

attempt=0
until /usr/local/bin/itsy-server -config /etc/itsy/server.json -check >/dev/null 2>&1; do
  attempt=$((attempt + 1))
  if test "$attempt" -ge 10; then
    systemctl status itsy.service --no-pager >&2 || true
    exit 1
  fi
  sleep 1
done
systemctl is-active --quiet itsy.service itsy.socket
success=1
echo "ItsyKit service installed and ready."
