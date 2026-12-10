// A minimal OpenVPN server instance authenticating against the Local Database.
resource "opnsense_openvpn_instance" "server" {
  description = "example-server"
  vpn_id      = 2001

  role     = "server"
  dev_type = "tun"
  protocol = "udp"
  topology = "subnet"

  server                  = "10.10.20.0/24"
  port                    = 1194
  verify_client_cert      = "none"
  username_as_common_name = true
  auth_mode               = ["Local Database"]

  push_route = ["192.168.1.0/24"]

  // Log verbosity, 0 (fatal errors only) to 11 (debug)
  verb = "4"
}

// An OpenVPN client instance dialing a remote server.
resource "opnsense_openvpn_instance" "client" {
  description = "example-client"
  vpn_id      = 2002

  role     = "client"
  dev_type = "tun"
  protocol = "udp"

  remote                = ["vpn.example.com:1194"]
  certificate_authority = opnsense_trust_ca.vpn.ref_id
  verify_client_cert    = "none"
  remote_cert_tls       = true
}

resource "opnsense_trust_ca" "vpn" {
  description = "VPN provider CA"
  common_name = "vpn-ca.example.com"
}
