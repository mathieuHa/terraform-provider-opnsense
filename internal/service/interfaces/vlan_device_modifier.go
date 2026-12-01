package interfaces

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type keepGeneratedDevice struct{}

func (keepGeneratedDevice) Description(context.Context) string {
	return "Keeps the device name OPNsense generated when the configuration does not set it."
}

func (m keepGeneratedDevice) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (keepGeneratedDevice) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// The configuration sets a device name: nothing to do
	if req.ConfigValue.IsUnknown() || (!req.ConfigValue.IsNull() && req.ConfigValue.ValueString() != "") {
		return
	}
	// New VLAN: OPNsense generates the name on create, so it is unknown until then (not "", which references would get at plan time)
	if req.StateValue.IsNull() {
		resp.PlanValue = types.StringUnknown()
		return
	}
	// Existing VLAN: keep the name OPNsense generated
	resp.PlanValue = req.StateValue
}
