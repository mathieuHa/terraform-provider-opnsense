# Compatibility

## OPNsense versions

Each release is tested against one OPNsense series. CI upgrades that series to its latest patch release, rebuilding the image every week, and runs the full acceptance suite before the release is published.

| Provider | Tested on OPNsense |
|---|---|
| 0.43 and later | 26.7, latest patch release (26.7.11 for 0.43.1) |
| 0.40 – 0.42 | 26.7 (26.7.10) |
| 0.17 – 0.39 | 26.1 |
| 0.12 – 0.16 | 25.7 |

Other versions are not tested. Resources whose API did not change usually work on the previous series, but use a provider release tested on your series when you can. Upgrade the provider after upgrading OPNsense to a new series.

## Minimum versions

Some resources and attributes need a minimum OPNsense version, often a patch release: OPNsense added their API within the series. On an older OPNsense, setting them fails with an error naming the version needed. Leaving them unset works on any version of the series.

{{ compatibility_table }}

## Behavior changes in OPNsense

| OPNsense | Change | Affects |
|---|---|---|
| 26.7.8 | A certificate import holds a single certificate: import intermediate CAs separately. | [`opnsense_trust_cert`](reference/resources/trust_cert.md) `crt` |
| 26.7 | IKEv1 is deprecated. | [`opnsense_ipsec_connection`](reference/resources/ipsec_connection.md) `version` |
| 26.1.11 | Outbound NAT rules only take effect in `manual` or `hybrid` outbound NAT mode. | [`opnsense_firewall_nat`](reference/resources/firewall_nat.md) |
| 26.1.10 | The route model renamed `disabled` to `enabled`. The provider handles both. | [`opnsense_route`](reference/resources/route.md) |
| os-frr 2.0 | Address families replace the multiprotocol flag. Before os-frr 2.0, `family` only takes the default or `["ipv4", "ipv6"]`. | [`opnsense_quagga_bgp_neighbor`](reference/resources/quagga_bgp_neighbor.md) `family`, `multi_protocol` |

## Plugins

Plugin resources need their plugin installed: see [Plugins](guides/plugins.md) for the package of each one.
