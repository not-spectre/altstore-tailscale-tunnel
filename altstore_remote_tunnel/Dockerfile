# The upstream image bundles the reflector and Tailscale containerboot.
# Keep this wrapper thin so the packet-handling implementation remains upstream.
FROM ghcr.io/xddxdd/sidestore-vpn:tailscale

RUN apk add --no-cache jq

COPY run.sh /run-ha-app.sh
RUN chmod 0755 /run-ha-app.sh

LABEL io.hass.type="app" \
      io.hass.version="0.1.1" \
      io.hass.arch="aarch64|amd64"

ENTRYPOINT ["/run-ha-app.sh"]
