package captiveportal_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const testAccZone = "opnsense_captiveportal_zone.test"

// Zones need an interface with a static IPv4 address, so the test assigns a loopback.
func testAccZoneConfig(zone string) string {
	return fmt.Sprintf(`
resource "opnsense_interfaces_loopback" "cp" {
  description = "tf-acc captive portal"
}

resource "opnsense_interfaces_assignment" "cp" {
  device       = opnsense_interfaces_loopback.cp.device
  description  = "TFACCCP"
  ipv4_type    = "staticv4"
  ipv4_address = "198.51.100.65/28"
}

resource "opnsense_captiveportal_zone" "test" {
  interfaces = [opnsense_interfaces_assignment.cp.id]
%s}
`, zone)
}

func TestAccCaptiveportalZoneResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig(`
  description  = "tfacc zone"
  auth_servers = ["Local Database"]
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(testAccZone, "interfaces.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(testAccZone, "interfaces.*", "opnsense_interfaces_assignment.cp", "id"),
					resource.TestCheckResourceAttr(testAccZone, "description", "tfacc zone"),
					resource.TestCheckResourceAttr(testAccZone, "auth_servers.#", "1"),
					resource.TestCheckTypeSetElemAttr(testAccZone, "auth_servers.*", "Local Database"),
					resource.TestCheckResourceAttr(testAccZone, "cors_policy", "any"),
					resource.TestCheckResourceAttr(testAccZone, "cors_origins.#", "0"),
					resource.TestCheckResourceAttrSet(testAccZone, "id"),
				),
			},
			{
				ResourceName:      testAccZone,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccZoneConfig(`
  description           = "tfacc zone 2"
  idle_timeout          = 30
  hard_timeout          = 120
  allowed_addresses     = ["10.99.2.50"]
  allowed_mac_addresses = ["02:00:00:00:00:01"]
  roaming               = false
  cors_policy           = "listed"
  cors_origins          = ["https://login.example.com", "http://192.0.2.1:8080", "https://[2001:db8::1]:8443"]
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(testAccZone, "description", "tfacc zone 2"),
					resource.TestCheckResourceAttr(testAccZone, "idle_timeout", "30"),
					resource.TestCheckResourceAttr(testAccZone, "hard_timeout", "120"),
					resource.TestCheckResourceAttr(testAccZone, "allowed_addresses.#", "1"),
					resource.TestCheckTypeSetElemAttr(testAccZone, "allowed_addresses.*", "10.99.2.50"),
					resource.TestCheckResourceAttr(testAccZone, "allowed_mac_addresses.#", "1"),
					resource.TestCheckTypeSetElemAttr(testAccZone, "allowed_mac_addresses.*", "02:00:00:00:00:01"),
					resource.TestCheckResourceAttr(testAccZone, "roaming", "false"),
					resource.TestCheckResourceAttr(testAccZone, "cors_policy", "listed"),
					resource.TestCheckResourceAttr(testAccZone, "cors_origins.#", "3"),
					resource.TestCheckTypeSetElemAttr(testAccZone, "cors_origins.*", "https://login.example.com"),
					resource.TestCheckTypeSetElemAttr(testAccZone, "cors_origins.*", "http://192.0.2.1:8080"),
					resource.TestCheckTypeSetElemAttr(testAccZone, "cors_origins.*", "https://[2001:db8::1]:8443"),
				),
			},
			{
				ResourceName:      testAccZone,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccZoneConfig(`
  description  = "tfacc zone 2"
  idle_timeout = 30
  hard_timeout = 120
  roaming      = false
  cors_policy  = "same_origin"
`) + `
data "opnsense_captiveportal_zone" "test" {
  id = opnsense_captiveportal_zone.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(testAccZone, "cors_policy", "same_origin"),
					resource.TestCheckResourceAttr(testAccZone, "cors_origins.#", "0"),
					resource.TestCheckResourceAttrPair("data.opnsense_captiveportal_zone.test", "description", testAccZone, "description"),
					resource.TestCheckResourceAttrPair("data.opnsense_captiveportal_zone.test", "idle_timeout", testAccZone, "idle_timeout"),
					resource.TestCheckResourceAttrPair("data.opnsense_captiveportal_zone.test", "hard_timeout", testAccZone, "hard_timeout"),
					resource.TestCheckResourceAttrPair("data.opnsense_captiveportal_zone.test", "roaming", testAccZone, "roaming"),
					resource.TestCheckResourceAttrPair("data.opnsense_captiveportal_zone.test", "cors_policy", testAccZone, "cors_policy"),
					resource.TestCheckResourceAttrPair("data.opnsense_captiveportal_zone.test", "cors_origins.#", testAccZone, "cors_origins.#"),
				),
			},
		},
	})
}
