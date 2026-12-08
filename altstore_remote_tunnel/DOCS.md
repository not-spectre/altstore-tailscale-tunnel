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
- Tailscale's local health endpoint listens only on `127.0.0.1:9002` inside the app container.
- A separate diagnostics service listens on port `9003` inside the app container.
- The app uses its own container network namespace and does not change the existing Home Assistant Tailscale app.

The route remains fixed at `10.7.0.1/32` to preserve the known working reflector configuration.

## Health checks and diagnostics

The diagnostics service checks all three local components:

- **Tailscale readiness:** Tailscale's local `/healthz` endpoint reports that the node has a tailnet IP address.
- **Reflector process:** the upstream `sidestore-vpn` process is running.
- **TUN interface:** the `sidestore` network interface exists.

The combined health endpoint is:

```text
http://<app-container-ip>:9003/healthz
```

It returns HTTP `200` when all three checks pass, or HTTP `503` when one or more checks fail. The detailed JSON status is available at:

```text
http://<app-container-ip>:9003/status
```

Home Assistant's app configuration includes a Watchdog target for `/healthz`. To have Supervisor restart the app when the combined check fails, open the app's **Info** page and enable **Watchdog**. The check is internal to the Home Assistant app network; the diagnostics port is not published to the host by default.

For manual access to `/status`, you can optionally enable the `9003/tcp` port in the app's **Network** settings. This exposes the diagnostics endpoint on the host. It contains only health information, but keep it on a trusted network and do not forward it to the public internet.

The app also writes a diagnostic summary to its Home Assistant logs at startup and approximately once per minute:

```text
health diagnostics: tailscale_ready=true reflector_process=true tun_interface=true
```

These checks confirm the local Tailscale node, reflector process, and TUN interface are present. They do **not** prove that the `10.7.0.1/32` route has been approved in the Tailscale admin console, that an iPhone can reach the endpoint, or that a selected Remote AltServer or Apple's authentication service is working. Route approval and an end-to-end AltStore installation still need to be checked separately.

## Troubleshooting

### Tailscale node is online but AltStore cannot connect

- Confirm the `10.7.0.1/32` route is approved.
- Check the app logs or the `/status` diagnostics endpoint.
- Confirm the iPhone is connected to Tailscale and Wi-Fi.
- Disconnect LocalDevVPN.
- Force-quit and reopen AltStore Classic.
- Verify that the selected Remote AltServer is available.

### Diagnostics report Tailscale as not ready

Check the Tailscale auth key and confirm the new node appears online in the Tailscale admin console. The local Tailscale health endpoint reports readiness when the node has a tailnet IP address.

### Diagnostics report the reflector process or TUN interface as missing

Check the app logs for startup errors and verify that `/dev/net/tun` is available. The app requires `NET_ADMIN`.

### Apple authentication returns HTTP 503

This can be a Remote AltServer or Apple authentication-service issue rather than a reflector failure. Try another Remote AltServer before changing the tunnel.

### Tailscale warns about IP forwarding

The upstream Tailscale image may report that IPv6 forwarding is disabled. The reflector workflow uses the IPv4 `10.7.0.1/32` route; do not assume the warning alone means the app failed. Check whether the node is online and the route is advertised and approved.

### App startup fails

Check the logs for an invalid auth key, missing `/dev/net/tun`, unsupported architecture, or permission errors. The app requires `NET_ADMIN`.

## Security

The app requires `NET_ADMIN` and `/dev/net/tun`. The auth key is stored in Home Assistant app configuration and should be treated as a credential. Never share logs or exported configuration containing it. Revoke the node/key from Tailscale Admin if compromised.

The Tailscale health endpoint is bound to loopback. The app's diagnostics endpoint is internal to the app network unless you explicitly enable the optional `9003/tcp` host port. Do not expose either endpoint to the public internet.
