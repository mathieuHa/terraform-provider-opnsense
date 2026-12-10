package wireguard

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ ephemeral.EphemeralResource = &generateKeyPairEphemeral{}
var _ ephemeral.EphemeralResourceWithConfigure = &generateKeyPairEphemeral{}

func newGenerateKeyPairEphemeral() ephemeral.EphemeralResource {
	return &generateKeyPairEphemeral{}
}

type generateKeyPairEphemeral struct {
	client opnsense.Client
}

type generateKeyPairEphemeralModel struct {
	PrivateKey types.String `tfsdk:"private_key"`
	PublicKey  types.String `tfsdk:"public_key"`
}

func (r *generateKeyPairEphemeral) Metadata(ctx context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_wireguard_generate_key_pair"
}

func (r *generateKeyPairEphemeral) Schema(ctx context.Context, req ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Generates a fresh WireGuard key pair on the firewall by calling `/wireguard/server/keyPair` on each apply. The keys are exposed only in-memory during the run — they are never written to Terraform state. Ephemeral values can be consumed by provider configurations, by other ephemeral blocks, and by `ephemeral = true` outputs; they cannot be passed to a regular resource argument (use a write-only attribute or a secrets-manager provider instead).",

		Attributes: map[string]schema.Attribute{
			"private_key": schema.StringAttribute{
				MarkdownDescription: "The generated private key (base64).",
				Computed:            true,
				Sensitive:           true,
			},
			"public_key": schema.StringAttribute{
				MarkdownDescription: "The public key derived from `private_key` (base64).",
				Computed:            true,
			},
		},
	}
}

func (r *generateKeyPairEphemeral) Configure(ctx context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	r.client = configureEphemeralClient(req, resp)
}

func (r *generateKeyPairEphemeral) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	res, err := r.client.Wireguard().ServiceGenKeyPair(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to generate wireguard key pair, got error: %s", err))
		return
	}
	if res.Status != "ok" || res.PrivKey == "" || res.PubKey == "" {
		resp.Diagnostics.AddError("WireGuard key pair generation failed", fmt.Sprintf("key_pair returned status %q.", res.Status))
		return
	}

	data := generateKeyPairEphemeralModel{
		PrivateKey: types.StringValue(res.PrivKey),
		PublicKey:  types.StringValue(res.PubKey),
	}
	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}

// configureEphemeralClient builds the API client from the provider data, adding a diagnostic on a type mismatch.
func configureEphemeralClient(req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) opnsense.Client {
	if req.ProviderData == nil {
		return nil
	}
	apiClient, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected EphemeralResource Configure Type",
			fmt.Sprintf("Expected *api.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return nil
	}
	return opnsense.NewClient(apiClient)
}
