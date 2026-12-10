package kea_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccKeaDhcpv4SubnetResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccDhcpv4SubnetResourceConfig(
					"192.168.200.0/24",
					"192.168.200.100 - 192.168.200.200",
					false,
					"192.168.200.1",
					"8.8.8.8",
					"Test Kea DHCPv4 Subnet",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "subnet", "192.168.200.0/24"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "pools.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "pools.*", "192.168.200.100 - 192.168.200.200"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "match_client_id", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "auto_collect", "false"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "routers.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "routers.*", "192.168.200.1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "dns_servers.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "dns_servers.*", "8.8.8.8"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "description", "Test Kea DHCPv4 Subnet"),
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv4_subnet.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_kea_dhcpv4_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccDhcpv4SubnetResourceConfig(
					"192.168.200.0/24",
					"192.168.200.100 - 192.168.200.150",
					false,
					"192.168.200.1",
					"8.8.8.8",
					"Test Kea DHCPv4 Subnet Updated",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "pools.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "pools.*", "192.168.200.100 - 192.168.200.150"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "description", "Test Kea DHCPv4 Subnet Updated"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "interface", ""),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ping_check", "false"),
				),
			},
			// Update the BOOTP, interface and match attributes
			{
				Config: testAccDhcpv4SubnetResourceConfigBootp(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "match_code", "60"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "match_encoding", "string"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "match_data", "PXEClient"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "next_server", "192.168.200.2"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ping_check", "true"),
				),
			},
			{
				ResourceName:      "opnsense_kea_dhcpv4_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccDhcpv4SubnetResourceConfig(subnet, pool string, autoCollect bool, router, dns, description string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet       = %[1]q
  pools        = [%[2]q]
  auto_collect = %[3]t
  routers      = [%[4]q]
  dns_servers  = [%[5]q]
  description  = %[6]q
}
`, subnet, pool, autoCollect, router, dns, description)
}

func testAccDhcpv4SubnetResourceConfigBootp(bootOptions string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet          = "192.168.200.0/24"
  pools           = ["192.168.200.100 - 192.168.200.150"]
  auto_collect    = false
  description     = "Test Kea DHCPv4 Subnet Updated"
  interface       = "wan"
  match_code      = "60"
  match_encoding  = "string"
  match_data      = "PXEClient"
  next_server     = "192.168.200.2"
  ping_check      = true
%s}
`, bootOptions)
}

const testAccDhcpv4BootOptions = `
  server_hostname = "boot.example.com"
  boot_file_name  = "pxelinux.0"
`

// server_hostname and boot_file_name exist since OPNsense 26.7.11
func TestAccKeaDhcpv4SubnetResource_BootOptions(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.FieldPreCheck(t, "/kea/dhcpv4/get_subnet", "subnet4", "boot_file_name", true) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv4SubnetResourceConfigBootp(testAccDhcpv4BootOptions),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "server_hostname", "boot.example.com"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "boot_file_name", "pxelinux.0"),
				),
			},
			{
				ResourceName:      "opnsense_kea_dhcpv4_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDhcpv4SubnetResourceConfigBootp(""),
				Check:  resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "boot_file_name", ""),
			},
		},
	})
}

func TestAccKeaDhcpv4SubnetResource_BootOptionsUnsupported(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.FieldPreCheck(t, "/kea/dhcpv4/get_subnet", "subnet4", "boot_file_name", false) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccDhcpv4SubnetResourceConfigBootp(testAccDhcpv4BootOptions),
				ExpectError: regexp.MustCompile(`requires OPNsense 26\.7\.11 or later`),
			},
		},
	})
}

func TestAccKeaDhcpv4SubnetStaticRoutes(t *testing.T) {
	config := `
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet = "192.168.201.0/24"
  static_routes = [
    { destination_ip = "10.10.10.10", router_ip = "192.168.201.1" },
    { destination_ip = "10.10.10.11", router_ip = "192.168.201.2" },
  ]
}
`
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "static_routes.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("opnsense_kea_dhcpv4_subnet.test", "static_routes.*", map[string]string{"destination_ip": "10.10.10.11", "router_ip": "192.168.201.2"}),
				),
			},
			{
				ResourceName:      "opnsense_kea_dhcpv4_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccKeaDhcpv4SubnetResource_InterfaceNeedsMatchCode(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: testAccKeaDhcpv4SubnetInterfaceConfig(`"wan"`), PlanOnly: true, ExpectError: regexp.MustCompile(`Missing match_code`)},
			{Config: testAccKeaDhcpv4SubnetInterfaceConfig(`""`), PlanOnly: true, ExpectNonEmptyPlan: true},
		},
	})
}

func testAccKeaDhcpv4SubnetInterfaceConfig(iface string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet    = "192.168.201.0/24"
  interface = %s
}`, iface)
}
