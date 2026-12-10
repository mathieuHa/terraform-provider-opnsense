package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccKeaDhcpv6SubnetResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.KeaDhcpv6PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccDhcpv6SubnetResourceConfig(
					"fd00:200::/64",
					"fd00:200::100-fd00:200::200",
					"wan",
					"Test Kea DHCPv6 Subnet",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "subnet", "fd00:200::/64"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "pools.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv6_subnet.test", "pools.*", "fd00:200::100-fd00:200::200"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "description", "Test Kea DHCPv6 Subnet"),
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv6_subnet.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_kea_dhcpv6_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccDhcpv6SubnetResourceConfig(
					"fd00:200::/64",
					"fd00:200::100-fd00:200::150",
					"wan",
					"Test Kea DHCPv6 Subnet Updated",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "pools.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv6_subnet.test", "pools.*", "fd00:200::100-fd00:200::150"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "description", "Test Kea DHCPv6 Subnet Updated"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "valid_lifetime", "-1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "dynamic_prefix", "false"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "auto_collect", "false"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_dns_port", "-1"),
				),
			},
			// Set lifetime, auto collect and DDNS attributes
			{
				Config: testAccDhcpv6SubnetResourceConfigDdns(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "valid_lifetime", "7200"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "auto_collect", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_forward_zone", "lan6.example."),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_reverse_zone", "0.0.2.0.0.0.d.f.ip6.arpa."),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_qualifying_suffix", "lan6.example."),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_dns_server", "fd00:200::53"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_dns_port", "5353"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_key_name", "tfacc-key6"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_key_secret", "dGZhY2Mtc2VjcmV0LWtleQ=="),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_key_algorithm", "hmac-sha512"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_override_no_update", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_override_client_update", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_update_on_renew", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv6_subnet.test", "ddns_conflict_resolution_mode", "check-exists-with-dhcid"),
				),
			},
			{
				ResourceName:      "opnsense_kea_dhcpv6_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccDhcpv6SubnetResourceConfig(subnet, pool, iface, description string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv6_subnet" "test" {
  subnet      = %[1]q
  pools       = [%[2]q]
  interface   = %[3]q
  description = %[4]q
}
`, subnet, pool, iface, description)
}

func testAccDhcpv6SubnetResourceConfigDdns() string {
	return `
resource "opnsense_kea_dhcpv6_subnet" "test" {
  subnet                        = "fd00:200::/64"
  pools                         = ["fd00:200::100-fd00:200::150"]
  interface                     = "wan"
  description                   = "Test Kea DHCPv6 Subnet Updated"
  valid_lifetime                = 7200
  auto_collect                  = true
  ddns_forward_zone             = "lan6.example."
  ddns_reverse_zone             = "0.0.2.0.0.0.d.f.ip6.arpa."
  ddns_qualifying_suffix        = "lan6.example."
  ddns_dns_server               = "fd00:200::53"
  ddns_dns_port                 = 5353
  ddns_key_name                 = "tfacc-key6"
  ddns_key_secret               = "dGZhY2Mtc2VjcmV0LWtleQ=="
  ddns_key_algorithm            = "hmac-sha512"
  ddns_override_no_update       = true
  ddns_override_client_update   = true
  ddns_update_on_renew          = true
  ddns_conflict_resolution_mode = "check-exists-with-dhcid"
}
`
}
