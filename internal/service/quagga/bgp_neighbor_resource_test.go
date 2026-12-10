package quagga_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const testAccBGPNeighbor = "opnsense_quagga_bgp_neighbor.test"

func testAccBGPNeighborConfig(peerIP, extra string) string {
	return fmt.Sprintf(`
resource "opnsense_quagga_bgp_neighbor" "test" {
  enabled     = false
  description = "tfacc"
  peer_ip     = %q
  remote_as   = 65010
%s
}
`, peerIP, extra)
}

func TestAccQuaggaBGPNeighborResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.EndpointPreCheck(t, "/quagga/bgp/get", "plugin os-frr") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccBGPNeighborConfig("192.0.2.10", `  multi_protocol = true
  family         = ["ipv4"]`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Conflicting address families`),
			},
			{
				Config: testAccBGPNeighborConfig("2001:db8::10", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(testAccBGPNeighbor, "peer_ip", "2001:db8::10"),
					resource.TestCheckResourceAttr(testAccBGPNeighbor, "family.#", "1"),
					resource.TestCheckTypeSetElemAttr(testAccBGPNeighbor, "family.*", "ipv6"),
					resource.TestCheckResourceAttr(testAccBGPNeighbor, "multi_protocol", "false"),
					resource.TestCheckResourceAttrSet(testAccBGPNeighbor, "id"),
				),
			},
			{
				ResourceName:      testAccBGPNeighbor,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccBGPNeighborConfig("2001:db8::10", `  family = ["ipv4", "ipv6"]
  keep_alive = 30
  hold_down  = 90`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(testAccBGPNeighbor, "family.#", "2"),
					resource.TestCheckTypeSetElemAttr(testAccBGPNeighbor, "family.*", "ipv4"),
					resource.TestCheckTypeSetElemAttr(testAccBGPNeighbor, "family.*", "ipv6"),
					resource.TestCheckResourceAttr(testAccBGPNeighbor, "multi_protocol", "true"),
					resource.TestCheckResourceAttr(testAccBGPNeighbor, "keep_alive", "30"),
				),
			},
			{
				ResourceName:      testAccBGPNeighbor,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Deprecated multi_protocol still selects both families.
				Config: testAccBGPNeighborConfig("192.0.2.10", `  multi_protocol = true`) + `
data "opnsense_quagga_bgp_neighbor" "test" {
  id = opnsense_quagga_bgp_neighbor.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(testAccBGPNeighbor, "peer_ip", "192.0.2.10"),
					resource.TestCheckResourceAttr(testAccBGPNeighbor, "family.#", "2"),
					resource.TestCheckResourceAttr(testAccBGPNeighbor, "multi_protocol", "true"),
					resource.TestCheckResourceAttr("data.opnsense_quagga_bgp_neighbor.test", "family.#", "2"),
					resource.TestCheckResourceAttr("data.opnsense_quagga_bgp_neighbor.test", "multi_protocol", "true"),
				),
			},
			{
				Config: testAccBGPNeighborConfig("192.0.2.10", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(testAccBGPNeighbor, "family.#", "1"),
					resource.TestCheckTypeSetElemAttr(testAccBGPNeighbor, "family.*", "ipv4"),
					resource.TestCheckResourceAttr(testAccBGPNeighbor, "multi_protocol", "false"),
				),
			},
		},
	})
}
