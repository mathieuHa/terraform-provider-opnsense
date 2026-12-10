resource "opnsense_interfaces_loopback" "services" {
  description = "Service addresses"
}

resource "opnsense_interfaces_assignment" "services" {
  device      = opnsense_interfaces_loopback.services.device
  description = "SERVICES"

  # IP settings left out keep the value configured on OPNsense
  ipv4_type    = "staticv4"
  ipv4_address = "10.255.0.1/32"
  mtu          = 1400
}

// Internal network on a VLAN, with the firewall as its gateway (OPNsense 26.7.6 or later)
resource "opnsense_interfaces_vlan" "iot" {
  description = "IoT"
  tag         = 30
  parent      = "vtnet1"
  device      = "vlan0.30"
}

resource "opnsense_interfaces_assignment" "iot" {
  device       = opnsense_interfaces_vlan.iot.device
  description  = "IOT"
  ipv4_type    = "staticv4"
  ipv4_address = "10.0.30.1/24"
}
