package interfaces

import (
	"context"
	"fmt"
	"slices"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type assignmentResourceModel struct {
	Device             types.String `tfsdk:"device"`
	Description        types.String `tfsdk:"description"`
	Lock               types.Bool   `tfsdk:"lock"`
	Enabled            types.Bool   `tfsdk:"enabled"`
	IPv4Type           types.String `tfsdk:"ipv4_type"`
	IPv4Address        types.String `tfsdk:"ipv4_address"`
	IPv4Gateway        types.String `tfsdk:"ipv4_gateway"`
	IPv6Type           types.String `tfsdk:"ipv6_type"`
	IPv6Address        types.String `tfsdk:"ipv6_address"`
	IPv6Gateway        types.String `tfsdk:"ipv6_gateway"`
	IPv6TrackInterface types.String `tfsdk:"ipv6_track_interface"`
	BlockPrivate       types.Bool   `tfsdk:"block_private"`
	BlockBogons        types.Bool   `tfsdk:"block_bogons"`

	Id types.String `tfsdk:"id"`
}

// keptDefault documents the default of an attribute that keeps the value set on OPNsense when it is not configured.
func keptDefault(value string) string {
	return " Defaults to `" + value + "` for a new interface, otherwise to the current value on OPNsense. Requires OPNsense 26.7.6 or later."
}

// keptString is an optional string attribute that keeps the value set on OPNsense when it is not configured. Extra plan modifiers run after
// UseStateForUnknown.
func keptString(description string, modifiers ...planmodifier.String) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: description + keptDefault(`""`),
		Optional:            true,
		Computed:            true,
		PlanModifiers:       append([]planmodifier.String{stringplanmodifier.UseStateForUnknown()}, modifiers...),
	}
}

// assignmentTypeDependent plans "" for an attribute that is not configured when its type attribute is set to a type that does not use it:
// OPNsense drops the value on save (e.g. the IPv4 address when ipv4_type changes from staticv4 to dhcp), so keeping the state would end the
// apply with an inconsistent result.
type assignmentTypeDependent struct {
	typeAttribute string
	usedBy        []string
}

func (m assignmentTypeDependent) Description(_ context.Context) string {
	return fmt.Sprintf("Plans \"\" when not configured and %s is not one of %v.", m.typeAttribute, m.usedBy)
}

func (m assignmentTypeDependent) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m assignmentTypeDependent) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	var typeValue types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root(m.typeAttribute), &typeValue)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if assignmentValueDropped(req.ConfigValue, typeValue, m.usedBy) {
		resp.PlanValue = types.StringValue("")
	}
}

// assignmentValueDropped reports whether OPNsense drops an attribute that is not configured, because its planned type is known and does not use it.
func assignmentValueDropped(config, typeValue types.String, usedBy []string) bool {
	if !config.IsNull() || typeValue.IsUnknown() || typeValue.IsNull() {
		return false
	}
	return !slices.Contains(usedBy, typeValue.ValueString())
}

// keptBool is an optional bool attribute that keeps the value set on OPNsense when it is not configured.
func keptBool(description string, value bool) schema.BoolAttribute {
	return schema.BoolAttribute{
		MarkdownDescription: description + keptDefault(fmt.Sprint(value)),
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
	}
}

func assignmentResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Interface assignments (**Interfaces ▸ Assignments**) turn a device into an interface such as `opt2`, usable in firewall rules and services. The IP configuration attributes require OPNsense 26.7.6 or later (earlier versions have no API for it); when they are not set, the provider keeps the values set on OPNsense, so assigning an existing interface does not change its addresses. Never reassign the interface you manage OPNsense through without console access.",

		Attributes: map[string]schema.Attribute{
			"device": schema.StringAttribute{
				MarkdownDescription: "Device to assign, e.g. `vtnet2`, `vlan0.10`, `lo1` or `gre0`.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Interface description, shown as its name in the GUI. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"lock": schema.BoolAttribute{
				MarkdownDescription: "When enabled, prevents removal of the interface in the GUI. The provider unlocks the interface before deleting it. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"enabled":   keptBool("Whether to enable the interface.", true),
			"ipv4_type": keptString("IPv4 configuration type: `staticv4`, `dhcp`, `pppoe`, `ppp` (OPNsense 26.7 also `pptp`, `l2tp`), or `\"\"` for none."),
			"ipv4_address": keptString("Static IPv4 address in CIDR notation, e.g. `10.0.10.254/24`. Required by OPNsense when `ipv4_type` is `staticv4`; "+
				"when not set, it becomes `\"\"` if `ipv4_type` is another type (OPNsense drops it).", assignmentTypeDependent{"ipv4_type", []string{"staticv4"}}),
			"ipv4_gateway": keptString("Upstream IPv4 gateway (name of a gateway of this interface), for a WAN with a static address."),
			"ipv6_type":    keptString("IPv6 configuration type: `staticv6`, `dhcp6`, `slaac`, `linklocal`, `6rd`, `6to4`, `idassoc6`, `track6`, `pppoev6`, or `\"\"` for none."),
			"ipv6_address": keptString("Static IPv6 address in CIDR notation. Required by OPNsense when `ipv6_type` is `staticv6`; "+
				"when not set, it becomes `\"\"` if `ipv6_type` is another type (OPNsense drops it).", assignmentTypeDependent{"ipv6_type", []string{"staticv6"}}),
			"ipv6_gateway": keptString("Upstream IPv6 gateway (name of a gateway of this interface), for a WAN with a static address."),
			"ipv6_track_interface": keptString("Interface (e.g. `wan`) whose delegated prefix this interface tracks, required by OPNsense when `ipv6_type` is "+
				"`track6` or `idassoc6`; when not set, it becomes `\"\"` if `ipv6_type` is another type (OPNsense drops it).",
				assignmentTypeDependent{"ipv6_type", []string{"track6", "idassoc6"}}),
			"block_private": keptBool("When enabled, blocks traffic from IP addresses reserved for private networks (RFC 1918), loopback and carrier-grade NAT addresses. Usually enabled on a WAN.", false),
			"block_bogons":  keptBool("When enabled, blocks traffic from IP addresses that are reserved (but not RFC 1918) or not yet assigned by IANA. Usually enabled on a WAN.", false),
			"id": schema.StringAttribute{
				MarkdownDescription: "Interface identifier assigned by OPNsense, e.g. `opt2`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// convertAssignmentSchemaToStruct applies the plan on top of current, the assignment read from OPNsense (nil for a new one, which starts from
// the OPNsense defaults). OPNsense saves each posted field, and the API client sends every field (empty ones included), so attributes that are
// unknown in the plan keep the current value instead of being sent empty.
func convertAssignmentSchemaToStruct(d *assignmentResourceModel, current *interfaces.Assignment) (*interfaces.Assignment, error) {
	a := interfaces.Assignment{Enable: "1", BlockPriv: "0", BlockBogons: "0"}
	if current != nil {
		a = *current
	}
	a.Identifier = ""
	a.Device = api.SelectedMap(d.Device.ValueString())
	a.Description = d.Description.ValueString()
	a.Lock = tools.BoolToString(d.Lock.ValueBool())

	setBool := func(v types.Bool, dst *string) {
		if !v.IsUnknown() && !v.IsNull() {
			*dst = tools.BoolToString(v.ValueBool())
		}
	}
	setString := func(v types.String, dst *string) {
		if !v.IsUnknown() && !v.IsNull() {
			*dst = v.ValueString()
		}
	}
	setSelected := func(v types.String, dst *api.SelectedMap) {
		if !v.IsUnknown() && !v.IsNull() {
			*dst = api.SelectedMap(v.ValueString())
		}
	}
	setBool(d.Enabled, &a.Enable)
	setSelected(d.IPv4Type, &a.Type4)
	setString(d.IPv4Address, &a.IPAddr)
	setSelected(d.IPv4Gateway, &a.Gateway)
	setSelected(d.IPv6Type, &a.Type6)
	setString(d.IPv6Address, &a.IPAddrV6)
	setSelected(d.IPv6Gateway, &a.GatewayV6)
	setSelected(d.IPv6TrackInterface, &a.Track6Interface)
	setBool(d.BlockPrivate, &a.BlockPriv)
	setBool(d.BlockBogons, &a.BlockBogons)
	return &a, nil
}

// convertAssignmentStructToSchema converts an assignment read from OPNsense. Before 26.7.6 the IP configuration fields are absent (empty):
// the interface is then reported enabled, without IP configuration.
func convertAssignmentStructToSchema(a *interfaces.Assignment) (*assignmentResourceModel, error) {
	enabled := tools.StringToBool(a.Enable)
	if !assignmentIPFieldsSupported(a) {
		enabled = true
	}
	return &assignmentResourceModel{
		Device:             types.StringValue(a.Device.String()),
		Description:        types.StringValue(a.Description),
		Lock:               types.BoolValue(tools.StringToBool(a.Lock)),
		Enabled:            types.BoolValue(enabled),
		IPv4Type:           types.StringValue(a.Type4.String()),
		IPv4Address:        types.StringValue(a.IPAddr),
		IPv4Gateway:        types.StringValue(a.Gateway.String()),
		IPv6Type:           types.StringValue(a.Type6.String()),
		IPv6Address:        types.StringValue(a.IPAddrV6),
		IPv6Gateway:        types.StringValue(a.GatewayV6.String()),
		IPv6TrackInterface: types.StringValue(a.Track6Interface.String()),
		BlockPrivate:       types.BoolValue(tools.StringToBool(a.BlockPriv)),
		BlockBogons:        types.BoolValue(tools.StringToBool(a.BlockBogons)),
	}, nil
}

// assignmentIPConfigured reports whether the plan sets an IP configuration attribute to a value other than its default, which needs OPNsense
// 26.7.6 or later: a non-empty string, or a bool that differs from its default (enabled true, block_private and block_bogons false).
func assignmentIPConfigured(d *assignmentResourceModel) bool {
	for _, v := range []types.String{d.IPv4Type, d.IPv4Address, d.IPv4Gateway, d.IPv6Type, d.IPv6Address, d.IPv6Gateway, d.IPv6TrackInterface} {
		if !v.IsUnknown() && !v.IsNull() && v.ValueString() != "" {
			return true
		}
	}
	for _, b := range []struct {
		value types.Bool
		def   bool
	}{{d.Enabled, true}, {d.BlockPrivate, false}, {d.BlockBogons, false}} {
		if !b.value.IsUnknown() && !b.value.IsNull() && b.value.ValueBool() != b.def {
			return true
		}
	}
	return false
}

// assignmentIPFieldsSupported reports whether OPNsense returned the IP configuration fields (26.7.6 or later): enable is then always set.
func assignmentIPFieldsSupported(a *interfaces.Assignment) bool {
	return a.Enable != ""
}
