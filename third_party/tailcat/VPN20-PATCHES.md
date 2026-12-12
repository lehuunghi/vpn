# VPN20 integration patch

Source: https://github.com/tailscale/tailcat/tree/1fde77416500
Version: v0.8.1-0.20261202035541-1fde77416500

The upstream library disables `tailscale.com/net/netns` in region selection
and engine creation because its normal userspace stack has no OS VPN routes.
VPN20 embeds Tailcat inside an Android/Windows VPN, so transport sockets must
remain outside those routes, including after reconnection or enrollment.

`EnableSocketProtection()` opts in process-wide before Tailcat starts. The
two disable sites now honor this setting. Without opt-in behavior is unchanged.
No framing, cryptography, identity, DERP protocol or public upstream API changed.
All upstream files/license are retained; only these two call sites and the
new socketprotection.go are product changes. Regression tests are maintained
by VPN20 and exercise protected Android sockets and Windows Internet routing.
