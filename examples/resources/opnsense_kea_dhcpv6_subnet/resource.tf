# Minimal example
resource "opnsense_kea_dhcpv6_subnet" "lan" {
  subnet      = "2001:db8:1::/64"
  interface   = "lan"
  description = "LAN IPv6"

  depends_on = [opnsense_kea_dhcpv6_settings.this]
}

# Full resource
resource "opnsense_kea_dhcpv6_subnet" "example" {
  subnet = "2001:db8::/64"

  pools = [
    "2001:db8::100 - 2001:db8::200",
    "2001:db8::300 - 2001:db8::400"
  ]

  allocator    = "random"
  pd_allocator = "random"

  interface = "lan"

  dns_servers = [
    "2001:db8::53",
    "2001:db8::54"
  ]

  domain_search = [
    "example.com",
    "search.example.com"
  ]

  valid_lifetime = 7200

  ddns_forward_zone  = "lan.example.com."
  ddns_reverse_zone  = "8.b.d.0.1.0.0.2.ip6.arpa."
  ddns_dns_server    = "2001:db8::53"
  ddns_key_name      = "kea-key"
  ddns_key_secret    = "c2VjcmV0LWtleQ=="
  ddns_key_algorithm = "hmac-sha256"

  description = "EXAMPLE IPv6 Subnet"
}
