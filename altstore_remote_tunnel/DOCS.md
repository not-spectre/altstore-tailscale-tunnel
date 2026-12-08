# AltStore Tailscale Tunnel

This app runs the upstream `ghcr.io/xddxdd/sidestore-vpn:tailscale` image as a separate Tailscale node. It is an experimental workaround for using the legacy `10.7.0.1` packet-reflector endpoint from AltStore Classic Remote AltServer while keeping Tailscale connected on iOS.

## Requirements

- Home Assistant OS / Supervisor with support for local apps.
- `aarch64` or `amd64` host.
- A Tailscale account and permission to add a device and approve subnet routes.
- iPhone connected to Wi-Fi when using AltStore Remote AltServer.

## Setup

1. Create a Tailscale auth key in the Tailscale admin console. Use a single-use, non-ephemeral key.
2. Enter it in **Configuration → Tailscale auth key**.
3. Leave the hostname at `altstore-tailscale-tunnel` or choose another unique name.
4. Save and start the app.
5. In Tailscale Admin → Machines, locate the new node and approve `10.7.0.1/32`.
6. Leave the reflector's exit-node setting disabled.
7. On the iPhone, connect Tailscale, disconnect LocalDevVPN, stay on Wi-Fi, and try AltStore Classic Remote AltServer.

The app persists Tailscale state in `/data/tailscale`. After the first successful login, the auth key is not needed for normal restarts. Do not delete the app's data unless you intend to register a new Tailscale node.

## What is configured

- Tailscale userspace networking is disabled so the reflector can use a TUN device.
- Tailscale DNS acceptance is disabled.
- Only `10.7.0.1/32` is advertised.
- `--snat-subnet-routes=false` is passed to Tailscale.
- The app uses its own container network namespace and does not change the existing Home Assistant Tailscale app.

## Troubleshooting

### Tailscale node is online but AltStore cannot connect

- Confirm the `10.7.0.1/32` route is approved.
- Confirm the iPhone is connected to Tailscale and Wi-Fi.
- Disconnect LocalDevVPN.
- Force-quit and reopen AltStore Classic.
- Verify that the selected Remote AltServer is available.

### Apple authentication returns HTTP 503

This can be a Remote AltServer or Apple authentication-service issue rather than a reflector failure. Try another Remote AltServer before changing the tunnel.

### Tailscale warns about IP forwarding

The upstream Tailscale image may report that IPv6 forwarding is disabled. The reflector workflow uses the IPv4 `10.7.0.1/32` route; do not assume the warning alone means the app failed. Check whether the node is online and the route is advertised and approved.

### App startup fails

Check the logs for an invalid auth key, missing `/dev/net/tun`, unsupported architecture, or permission errors. The app requires `NET_ADMIN`.

## Security

The app requires `NET_ADMIN` and `/dev/net/tun`. The auth key is stored in Home Assistant app configuration and should be treated as a credential. Never share logs or exported configuration containing it. Revoke the node/key from Tailscale Admin if compromised.
