# Build the small diagnostics service as a static binary.
FROM golang:1.27-alpine AS healthcheck-builder

WORKDIR /src
COPY healthcheck/healthcheck.go .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /altstore-healthcheck healthcheck.go

# The upstream image bundles the packet reflector and Tailscale containerboot.
FROM ghcr.io/xddxdd/sidestore-vpn:tailscale

RUN apk add --no-cache jq

COPY --from=healthcheck-builder /altstore-healthcheck /usr/local/bin/altstore-healthcheck
COPY run.sh /run-ha-app.sh
RUN chmod 0755 /run-ha-app.sh

LABEL io.hass.type="app" \
      io.hass.version="0.3.0" \
      io.hass.arch="aarch64|amd64"

ENTRYPOINT ["/run-ha-app.sh"]
