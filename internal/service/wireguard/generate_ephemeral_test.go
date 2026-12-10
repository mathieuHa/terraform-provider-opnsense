package wireguard_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/echoprovider"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

var wgKeyRegexp = regexp.MustCompile(`^[A-Za-z0-9+/]{42}[AEIMQUYcgkosw048]=$`)

func echoProviderFactories() map[string]func() (tfprotov6.ProviderServer, error) {
	out := map[string]func() (tfprotov6.ProviderServer, error){
		"echo": echoprovider.NewProviderServer(),
	}
	for k, v := range acctest.ProtoV6ProviderFactories {
		out[k] = v
	}
	return out
}

func TestAccWireguardGenerateKeyPairEphemeral(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_10_0)},
		ProtoV6ProviderFactories: echoProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
ephemeral "opnsense_wireguard_generate_key_pair" "test" {}

provider "echo" {
  data = ephemeral.opnsense_wireguard_generate_key_pair.test
}

resource "echo" "test" {}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr("echo.test", "data.private_key", wgKeyRegexp),
					resource.TestMatchResourceAttr("echo.test", "data.public_key", wgKeyRegexp),
				),
			},
		},
	})
}

func TestAccWireguardGeneratePSKEphemeral(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_10_0)},
		ProtoV6ProviderFactories: echoProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
ephemeral "opnsense_wireguard_generate_psk" "test" {}

provider "echo" {
  data = ephemeral.opnsense_wireguard_generate_psk.test
}

resource "echo" "test" {}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr("echo.test", "data.psk", wgKeyRegexp),
				),
			},
		},
	})
}
