# Changelog

## 0.3.0

- Add a diagnostics service with a JSON `/status` endpoint and combined `/healthz` endpoint.
- Check Tailscale readiness, the upstream reflector process, and the `sidestore` TUN interface.
- Add periodic diagnostic summaries to the Home Assistant app logs.
- Add an optional Home Assistant Watchdog target so Supervisor can restart the app when health checks fail.
- Keep the diagnostics endpoint's host port disabled by default; it can be enabled manually for local troubleshooting.
- Add automated Go unit tests and a Docker image build to GitHub Actions.
- Preserve the existing `10.7.0.1/32` route and persistent Tailscale state configuration.

## 0.2.0

- Rename the Home Assistant app to **AltStore Tailscale Tunnel** throughout metadata, logs, and documentation.
- Change the default Tailscale device hostname to `altstore-tailscale-tunnel`.
- Point app metadata to this repository.
- Keep the existing reflector image, route, networking flags, and persistent Tailscale state unchanged.

## 0.1.1

- Package the app as a complete Home Assistant app repository.
- Add repository metadata, translations, security notes, troubleshooting, and installation documentation.
- Declare the default empty auth-key option so the configuration UI exposes it consistently.
- Clarify that the project is experimental and tested only on a limited setup.

## 0.1.0

- Initial experimental Home Assistant app wrapper around the upstream Tailscale-enabled reflector image.
