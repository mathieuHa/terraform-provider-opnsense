resource "opnsense_kea_dhcpv6_reservation" "example" {
  subnet_id = opnsense_kea_dhcpv6_subnet.lan.id

  ip_address = "2001:db8::102"
  duid       = "00:03:00:01:00:25:96:12:34:55"

  hostname = "myhost.example.com"

  domain_search = [
    "example.com"
  ]

  description = "example IPv6 host"
}

# Prefix delegation reservation matched on the MAC address
resource "opnsense_kea_dhcpv6_reservation" "pd" {
  subnet_id = opnsense_kea_dhcpv6_subnet.lan.id

  prefix     = "2001:db8:0:0:1::/80"
  hw_address = "00:25:96:12:34:56"

  description = "example IPv6 prefix"
}

resource "opnsense_kea_dhcpv6_subnet" "lan" {
  subnet      = "2001:db8::/64"
  interface   = "lan"
  description = "LAN IPv6"

  depends_on = [opnsense_kea_dhcpv6_settings.this]
}
