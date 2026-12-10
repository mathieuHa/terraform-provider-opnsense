# Source NAT rules only take effect when the outbound NAT mode is manual or hybrid
# (OPNsense 26.1.11 and later), see opnsense_firewall_outbound_nat_settings.

resource "opnsense_firewall_nat" "example_one" {
  disable_nat = true

  interface = "wan"
  protocol  = "TCP"

  target = {
    ip = "wanip"
  }

  log         = true
  description = "Example"
}

resource "opnsense_firewall_nat" "example_two" {
  enabled = false

  interface = "wan"
  protocol  = "TCP"

  source = {
    net = "wan" # This is equiv. to WAN Net
  }

  destination = {
    net  = "10.8.0.1"
    port = "443"
  }

  target = {
    ip   = "wanip"
    port = "http"
  }

  log         = true
  description = "Example"
}

resource "opnsense_firewall_nat" "example_three" {
  interface = "wan"
  protocol  = "TCP"

  source = {
    net    = "192.168.0.0/16" # This is equiv. to WAN Net
    invert = true
  }

  destination = {
    net  = opnsense_firewall_alias.web_servers.name
    port = "80-443"
  }

  target = {
    ip   = "wanip"
    port = "443"
  }

  description = "Example"
}

resource "opnsense_firewall_alias" "web_servers" {
  name    = "web_servers"
  type    = "host"
  content = ["10.0.20.10", "10.0.20.11"]
}

resource "opnsense_firewall_category" "nat" {
  name = "nat"
}

resource "opnsense_firewall_nat" "example_four" {
  interface = "wan"
  protocol  = "UDP"

  source = {
    net = "192.168.10.0/24"
  }

  target = {
    ip = "203.0.113.0/29"
  }

  pool_options         = "source-hash"
  source_hash_key      = "0x0123456789abcdef0123456789abcdef"
  static_port          = true
  endpoint_independent = true
  match_local_tag      = "voip"
  categories           = [opnsense_firewall_category.nat.id]

  description = "VoIP source NAT"
}
