# Changelog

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
