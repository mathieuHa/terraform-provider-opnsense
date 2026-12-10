# Define a category for use in filter examples
resource "opnsense_firewall_category" "example" {
  name = "Example Category"
}

# Example 1: Minimal firewall filter with only required attributes
resource "opnsense_firewall_filter" "minimal" {
  interface = {
    interface = ["lan"]
  }

  filter = {
    action    = "pass"
    direction = "in"
    protocol  = "any"
  }
}

# Example 2: Floating firewall rule (applies to all interfaces)
resource "opnsense_firewall_filter" "floating_icmpv6" {
  enabled     = true
  sequence    = 1
  description = "Allow ICMPv6 on all interfaces"

  interface = {
    interface = []
  }

  filter = {
    quick       = true
    action      = "pass"
    direction   = "in"
    protocol    = "IPV6-ICMP"
    ip_protocol = "inet6"
  }
}

# Example 3: Typical use case: Allow HTTPS traffic from specific source to web server
resource "opnsense_firewall_filter" "allow_https" {
  enabled     = true
  sequence    = 100
  description = "Allow HTTPS traffic to web server"

  categories = [
    opnsense_firewall_category.example.id,
  ]

  interface = {
    interface = ["wan"]
  }

  filter = {
    quick     = true
    action    = "pass"
    direction = "in"
    protocol  = "TCP"

    source = {
      net = "any"
    }

    destination = {
      net  = "192.168.1.100"
      port = "https"
    }

    log = true
  }

  stateful_firewall = {
    type = "keep"
  }
}

# Example 4: Allow ICMP echo requests and replies from the LAN
resource "opnsense_firewall_filter" "icmp_echo" {
  description = "Allow ping from the LAN"

  interface = {
    interface = ["lan"]
  }

  filter = {
    action      = "pass"
    direction   = "in"
    ip_protocol = "inet"
    protocol    = "ICMP"
    icmp_type   = ["echoreq", "echorep"]
  }
}

# Example 5: Comprehensive example with all attributes explicitly configured
resource "opnsense_firewall_filter" "comprehensive" {
  enabled        = true
  sequence       = 200
  no_xmlrpc_sync = false
  description    = "Comprehensive example with all attributes"

  categories = [
    opnsense_firewall_category.example.id,
  ]

  interface = {
    invert = false
    interface = [
      "lan",
      "opt1",
    ]
  }

  filter = {
    quick         = true
    action        = "pass"
    allow_options = false
    direction     = "in"
    ip_protocol   = "inet"
    protocol      = "TCP"

    source = {
      invert = false
      net    = "192.168.1.0/24"
      port   = "1024-65535"
    }

    destination = {
      invert = false
      net    = "10.0.0.10"
      port   = "https"
    }

    log = true

    tcp_flags = [
      "syn",
      "ack",
    ]

    tcp_flags_out_of = [
      "syn",
      "ack",
      "fin",
      "rst",
    ]

    schedule  = ""
    divert_to = "8000" # Intrusion Detection
  }

  stateful_firewall = {
    type    = "keep"
    policy  = ""
    timeout = 3600

    adaptive_timeouts = {
      start = 60000
      end   = 120000
    }

    max = {
      states             = 10000
      source_nodes       = 1000
      source_states      = 500
      source_connections = 100

      new_connections = {
        count   = 10
        seconds = 10
      }
    }

    overload_table = ""
    no_pfsync      = false

    udp_first    = 60
    udp_single   = 30
    udp_multiple = 120
  }

  rate_limiting = {
    packets = 1000
    seconds = 60
  }

  traffic_shaping = {
    shaper         = ""
    reverse_shaper = ""
  }

  source_routing = {
    gateway          = ""
    disable_reply_to = false
    reply_to         = ""
  }

  priority = {
    match         = -1
    set           = 3
    low_delay_set = 4
    match_tos     = "lowdelay"
  }

  internal_tagging = {
    set_local   = "webtraffic"
    match_local = ""
  }
}

# Example 6: Zone rule, only match traffic leaving WAN that was received on the LAN
resource "opnsense_firewall_filter" "lan_to_wan_zone" {
  description = "Allow LAN to WAN"

  interface = {
    interface   = ["wan"]
    received_on = ["lan"]
  }

  filter = {
    action        = "pass"
    direction     = "out"
    protocol      = "TCP"
    tcp_flags_any = true
  }
}

# Example 7: Allow ICMPv6 echo request and reply (type codes 128 and 129)
resource "opnsense_firewall_filter" "icmpv6_echo" {
  interface = {
    interface = ["lan"]
  }

  filter = {
    action      = "pass"
    direction   = "in"
    ip_protocol = "inet6"
    protocol    = "IPV6-ICMP"
    icmp6_type  = ["128", "129"]
  }
}
