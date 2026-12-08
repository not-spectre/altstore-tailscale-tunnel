#!/bin/sh
set -eu

OPTIONS_FILE="/data/options.json"

if [ ! -r "$OPTIONS_FILE" ]; then
  echo "ERROR: Home Assistant app options file is missing: $OPTIONS_FILE" >&2
  exit 1
fi

AUTH_KEY="$(jq -er '.auth_key | select(type == "string" and length > 0)' "$OPTIONS_FILE" 2>/dev/null || true)"
if [ -z "$AUTH_KEY" ]; then
  echo "ERROR: Set a Tailscale auth key in the AltStore Tailscale Tunnel app configuration." >&2
  exit 1
fi

NODE_NAME="$(jq -r '.hostname // "altstore-tailscale-tunnel"' "$OPTIONS_FILE")"
case "$NODE_NAME" in
  ""|-*|*-|*[!a-zA-Z0-9-]*)
    echo "ERROR: Hostname must contain only letters, numbers, and hyphens, and cannot start or end with a hyphen." >&2
    exit 1
    ;;
esac
if [ "${#NODE_NAME}" -gt 63 ]; then
  echo "ERROR: Hostname must be 63 characters or fewer." >&2
  exit 1
fi

# Persist the Tailscale node identity in Home Assistant-managed app data.
mkdir -p /data/tailscale

echo "INFO: Starting AltStore Tailscale Tunnel."
echo "INFO: Tailscale device hostname: $NODE_NAME"
echo "INFO: Advertised route: 10.7.0.1/32"
echo "INFO: Tailscale state directory: /data/tailscale"
echo "INFO: Local Tailscale health endpoint: 127.0.0.1:9002/healthz"
echo "INFO: App diagnostics endpoint: port 9003 (/healthz and /status)"
echo "INFO: The 10.7.0.1/32 route must be approved in the Tailscale admin console."

# Keep the Tailscale health endpoint private to this container.
# The separate diagnostics service combines this readiness check with reflector/TUN checks.
export TS_ENABLE_HEALTH_CHECK="true"
export TS_LOCAL_ADDR_PORT="127.0.0.1:9002"

# Keep this node separate from the Home Assistant Tailscale app.
# The upstream image's containerboot consumes these environment variables.
export TS_AUTHKEY="$AUTH_KEY"
export TS_HOSTNAME="$NODE_NAME"
export TS_STATE_DIR="/data/tailscale"
export TS_AUTH_ONCE="true"
export TS_USERSPACE="false"
export TS_ACCEPT_DNS="false"
export TS_ROUTES="10.7.0.1/32"
export TS_EXTRA_ARGS="--snat-subnet-routes=false"

# Run diagnostics alongside the upstream reflector and Tailscale containerboot.
# Home Assistant's optional Watchdog checks /healthz on this internal app endpoint.
export ALTSTORE_HEALTH_ADDR="0.0.0.0:9003"
/usr/local/bin/altstore-healthcheck &

exec /tailscale-entrypoint.sh
