package interfaces_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccInterfacesTapResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: "\nresource \"opnsense_interfaces_tap\" \"test\" {\n  description = \"tf-acc tap\"\n}\n",
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_tap.test", "description", "tf-acc tap"),
					resource.TestMatchResourceAttr("opnsense_interfaces_tap.test", "device", regexp.MustCompile(`^tap0\d+$`)),
					resource.TestCheckResourceAttrSet("opnsense_interfaces_tap.test", "id"),
				),
			},
			{
				ResourceName:      "opnsense_interfaces_tap.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: "\nresource \"opnsense_interfaces_tap\" \"test\" {\n  description = \"tf-acc tap 2\"\n}\n",
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_tap.test", "description", "tf-acc tap 2"),
				),
			},
			{
				Config: "\nresource \"opnsense_interfaces_tap\" \"test\" {\n  description = \"tf-acc tap 2\"\n}\n\ndata \"opnsense_interfaces_tap\" \"test\" {\n  id = opnsense_interfaces_tap.test.id\n}\n",
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_tap.test", "description", "opnsense_interfaces_tap.test", "description"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_tap.test", "device", "opnsense_interfaces_tap.test", "device"),
				),
			},
		},
	})
}
