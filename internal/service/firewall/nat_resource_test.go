package firewall_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccFirewallNATResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallNATResourceConfigMinimal(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "protocol", "TCP"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "target.ip", "203.0.113.5"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "no_xmlrpc_sync", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "pool_options", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "source_hash_key", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "static_port", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "categories.#", "0"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "set_local_tag", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "match_local_tag", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "endpoint_independent", "false"),
					resource.TestCheckResourceAttrSet("opnsense_firewall_nat.test", "id"),
				),
			},
			{
				ResourceName:      "opnsense_firewall_nat.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFirewallNATResourceConfigFull(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "protocol", "UDP"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "no_xmlrpc_sync", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "pool_options", "source-hash"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "source_hash_key", "0x0123456789abcdef0123456789abcdef"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "static_port", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "categories.#", "1"),
					resource.TestCheckResourceAttrPair("opnsense_firewall_nat.test", "categories.0", "opnsense_firewall_category.test", "id"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "set_local_tag", "snat_out"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "match_local_tag", "lan_in"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "endpoint_independent", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat.test", "description", "Updated source NAT"),
				),
			},
			{
				ResourceName:      "opnsense_firewall_nat.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccFirewallNATResourceConfigMinimal() string {
	return `
resource "opnsense_firewall_nat" "test" {
  interface = "wan"
  protocol  = "TCP"

  source = {
    net = "192.0.2.0/24"
  }

  target = {
    ip = "203.0.113.5"
  }

  description = "Test source NAT"
}
`
}

func testAccFirewallNATResourceConfigFull() string {
	return `
resource "opnsense_firewall_category" "test" {
  name = "acc-test-snat"
}

resource "opnsense_firewall_nat" "test" {
  interface = "wan"
  protocol  = "UDP"

  source = {
    net = "192.0.2.0/24"
  }

  target = {
    ip = "203.0.113.5"
  }

  no_xmlrpc_sync       = true
  pool_options         = "source-hash"
  source_hash_key      = "0x0123456789abcdef0123456789abcdef"
  static_port          = true
  categories           = [opnsense_firewall_category.test.id]
  set_local_tag        = "snat_out"
  match_local_tag      = "lan_in"
  endpoint_independent = true

  description = "Updated source NAT"
}
`
}
