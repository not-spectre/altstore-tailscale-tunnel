# AltStore Tailscale Tunnel

[![Home Assistant](https://img.shields.io/badge/Home%20Assistant-App-blue)](https://www.home-assistant.io/)
[![Status](https://img.shields.io/badge/status-experimental-orange)]()

A Home Assistant app that runs the [SideStore VPN packet reflector](https://github.com/xddxdd/sidestore-vpn) with its Tailscale-enabled image.

It provides the `10.7.0.1/32` endpoint used by the legacy LocalDevVPN-style networking flow. The goal is to let **AltStore Classic Remote AltServer** use that endpoint while your iPhone/iPad keeps Tailscale connected, rather than switching the VPN to LocalDevVPN.

> **Experimental:** This project is a community workaround, not an official AltStore or Tailscale product. It has been tested on a Home Assistant OS installation with an iPhone running AltStore Classic. Compatibility with other versions and hardware is not guaranteed.

## What it does

- Runs the upstream `ghcr.io/xddxdd/sidestore-vpn:tailscale` image.
- Creates a separate Tailscale node (it does not reuse your Home Assistant Tailscale identity).
- Advertises only `10.7.0.1/32`.
- Persists the new node's Tailscale state in the app's `/data` directory.
- Leaves your existing Home Assistant Tailscale app configuration alone.

## Install

### Add this repository to Home Assistant

[![Add repository to Home Assistant](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2Fnot-spectre%2Faltstore-tailscale-tunnel)

1. Open **Settings → Apps** in Home Assistant.
2. Open the app-store menu and choose **Repositories**.
3. Add this repository: `https://github.com/not-spectre/altstore-tailscale-tunnel`
4. Find **AltStore Tailscale Tunnel** in the app store and install it.

For a local app installation, place the `altstore_remote_tunnel` directory in your Home Assistant local apps directory and reload the app store. The directory/slug is an internal identifier; the displayed app name is **AltStore Tailscale Tunnel**.

### Configure

1. Create a Tailscale auth key in the [Tailscale admin console](https://login.tailscale.com/admin/settings/keys).
2. Use a **single-use, non-ephemeral** key. Treat it as a secret. The key is used only to register this separate node; the resulting node state is persisted.
3. Open the app's **Configuration** tab.
4. Paste the key into **Tailscale auth key**. The default hostname is `altstore-tailscale-tunnel`; you can change it if that name is already in use.
5. Save and start the app.
6. In the Tailscale admin console, find the `altstore-tailscale-tunnel` device and approve its advertised route: **`10.7.0.1/32`**.
7. Do **not** configure the reflector as an exit node. The iPhone should use Tailscale as usual, with LocalDevVPN disconnected.

### Use it

1. Connect the iPhone to Wi-Fi.
2. Connect Tailscale on the iPhone.
3. Disconnect LocalDevVPN.
4. Open AltStore Classic and use a Remote AltServer to install an IPA.

AltStore Remote AltServer requires Wi-Fi. This does not enable cellular-only installations.

## Troubleshooting

### The app starts but AltStore cannot reach the endpoint

- Confirm the new Tailscale device is online.
- Confirm `10.7.0.1/32` is approved in the Tailscale admin console.
- Confirm Tailscale is connected on the iPhone and LocalDevVPN is disconnected.
- Keep the iPhone on Wi-Fi.
- Force-quit and reopen AltStore Classic, then retry.

### `AppleDeveloperError 3000` / HTTP 503

An HTTP 503 from an Apple authentication server could be an issue with a specific Remote AltServer. Try a different Remote AltServer before changing the tunnel configuration.

### The app does not start

Check the Home Assistant app logs. Verify that the auth key is valid, `/dev/net/tun` is available, and the host architecture is supported.

## Security notes

- The app requires access to `/dev/net/tun` and `NET_ADMIN` to create and configure its tunnel interface.
- The Tailscale auth key is stored in the Home Assistant app configuration. Do not publish logs or configuration exports containing secrets.
- The app creates a separate Tailscale device. You can revoke that device or its key from the Tailscale admin console.
- It advertises only `10.7.0.1/32`; it is not intended to be an exit node or a general-purpose subnet router.
- Do not expose the reflector directly to the public internet.

## Credits and licensing

- Packet reflection is provided by [xddxdd/sidestore-vpn](https://github.com/xddxdd/sidestore-vpn), which declares its project public domain.
- Tailscale is provided by the upstream Tailscale-enabled container image.
- The Home Assistant app wrapper and documentation in this repository are licensed under MIT. See [LICENSE](LICENSE).
