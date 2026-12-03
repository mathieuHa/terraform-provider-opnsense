package interfaces_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccInterfacesAssignmentResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAssignmentConfig("TFACC", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr("opnsense_interfaces_assignment.test", "id", regexp.MustCompile(`^opt\d+$`)),
					resource.TestCheckResourceAttrPair("opnsense_interfaces_assignment.test", "device", "opnsense_interfaces_loopback.test", "device"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "description", "TFACC"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "lock", "false"),
				),
			},
			{
				ResourceName:      "opnsense_interfaces_assignment.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAssignmentConfig("TFACC2", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "description", "TFACC2"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "lock", "true"),
				),
			},
		},
	})
}

func testAccAssignmentConfig(description string, lock bool) string {
	return fmt.Sprintf(`
resource "opnsense_interfaces_loopback" "test" {
  description = "tf-acc assignment"
}

resource "opnsense_interfaces_assignment" "test" {
  device      = opnsense_interfaces_loopback.test.device
  description = %q
  lock        = %t
}
`, description, lock)
}

func TestAccInterfacesAssignmentResource_IPConfiguration(t *testing.T) {
	resource.Test(t, resource.TestCase{
		// The IP configuration fields exist in the assignment API since OPNsense 26.7.6
		PreCheck:                 func() { acctest.OptionPreCheck(t, "/interfaces/assignment/get_item", "interface", "type4", "staticv4") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAssignmentIPConfig(`
  ipv4_type    = "staticv4"
  ipv4_address = "192.0.2.1/32"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_type", "staticv4"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_address", "192.0.2.1/32"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv6_type", ""),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "block_private", "false"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "block_bogons", "false"),
				),
			},
			{
				ResourceName:      "opnsense_interfaces_assignment.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAssignmentIPConfig(`
  enabled      = false
  ipv4_type    = "staticv4"
  ipv4_address = "192.0.2.2/32"
  block_bogons = true
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_address", "192.0.2.2/32"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "block_bogons", "true"),
				),
			},
			// Attributes removed from the configuration keep the value set on OPNsense
			{
				Config: testAccAssignmentIPConfig(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_type", "staticv4"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_address", "192.0.2.2/32"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "block_bogons", "true"),
				),
			},
			// OPNsense drops the address of a non-static type: an address that is not configured is planned as ""
			{
				Config: testAccAssignmentIPConfig(`
  ipv4_type = "dhcp"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_type", "dhcp"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_address", ""),
				),
			},
			{
				Config: testAccAssignmentIPConfig(`
  ipv4_type    = "staticv4"
  ipv4_address = "192.0.2.3/32"
`),
				Check: resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_address", "192.0.2.3/32"),
			},
			{
				Config: testAccAssignmentIPConfig(`
  ipv4_type    = ""
  ipv4_address = ""
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_type", ""),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_address", ""),
				),
			},
		},
	})
}

func testAccAssignmentIPConfig(attributes string) string {
	return fmt.Sprintf(`
resource "opnsense_interfaces_loopback" "test" {
  description = "tf-acc assignment ip"
}

resource "opnsense_interfaces_assignment" "test" {
  device      = opnsense_interfaces_loopback.test.device
  description = "TFACCIP"
%s}
`, attributes)
}
