package wireguard

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ ephemeral.EphemeralResource = &generatePSKEphemeral{}
var _ ephemeral.EphemeralResourceWithConfigure = &generatePSKEphemeral{}

func newGeneratePSKEphemeral() ephemeral.EphemeralResource {
	return &generatePSKEphemeral{}
}

type generatePSKEphemeral struct {
	client opnsense.Client
}

type generatePSKEphemeralModel struct {
	PSK types.String `tfsdk:"psk"`
}

func (r *generatePSKEphemeral) Metadata(ctx context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_wireguard_generate_psk"
}

func (r *generatePSKEphemeral) Schema(ctx context.Context, req ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Generates a fresh WireGuard pre-shared key on the firewall by calling `/wireguard/client/psk` on each apply. The key is exposed only in-memory during the run — it is never written to Terraform state. Ephemeral values can be consumed by provider configurations, by other ephemeral blocks, and by `ephemeral = true` outputs; they cannot be passed to a regular resource argument (use a write-only attribute or a secrets-manager provider instead).",

		Attributes: map[string]schema.Attribute{
			"psk": schema.StringAttribute{
				MarkdownDescription: "The generated pre-shared key (base64).",
				Computed:            true,
				Sensitive:           true,
			},
		},
	}
}

func (r *generatePSKEphemeral) Configure(ctx context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	r.client = configureEphemeralClient(req, resp)
}

func (r *generatePSKEphemeral) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	res, err := r.client.Wireguard().ServiceGenPsk(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to generate wireguard pre-shared key, got error: %s", err))
		return
	}
	if res.Status != "ok" || res.Psk == "" {
		resp.Diagnostics.AddError("WireGuard pre-shared key generation failed", fmt.Sprintf("psk returned status %q.", res.Status))
		return
	}

	data := generatePSKEphemeralModel{PSK: types.StringValue(res.Psk)}
	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
