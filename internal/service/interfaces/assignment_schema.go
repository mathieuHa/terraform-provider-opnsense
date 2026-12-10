package interfaces

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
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

	IPv6TrackPrefixID             types.String `tfsdk:"ipv6_track_prefix_id"`
	IPv6TrackInterfaceID          types.String `tfsdk:"ipv6_track_interface_id"`
	SpoofMAC                      types.String `tfsdk:"spoof_mac"`
	Promiscuous                   types.Bool   `tfsdk:"promiscuous"`
	MTU                           types.Int64  `tfsdk:"mtu"`
	MSS                           types.Int64  `tfsdk:"mss"`
	DHCPHostname                  types.String `tfsdk:"dhcp_hostname"`
	DHCPRejectFrom                types.Set    `tfsdk:"dhcp_reject_from"`
	DHCP6PrefixDelegationSize     types.Int64  `tfsdk:"dhcp6_prefix_delegation_size"`
	DHCP6PrefixOnly               types.Bool   `tfsdk:"dhcp6_prefix_only"`
	DHCP6SendPrefixHint           types.Bool   `tfsdk:"dhcp6_send_prefix_hint"`
	OverrideHardwareSettings      types.Bool   `tfsdk:"override_hardware_settings"`
	DisableChecksumOffloading     types.Bool   `tfsdk:"disable_checksum_offloading"`
	DisableSegmentationOffloading types.Bool   `tfsdk:"disable_segmentation_offloading"`
	DisableLargeReceiveOffloading types.Bool   `tfsdk:"disable_large_receive_offloading"`
	VLANHardwareFiltering         types.String `tfsdk:"vlan_hardware_filtering"`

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

// keptValidatedString is a keptString with validators and the default value of a new interface.
func keptValidatedString(description, value string, validators ...validator.String) schema.StringAttribute {
	a := keptString(description)
	a.MarkdownDescription = description + keptDefault(value)
	a.Validators = validators
	return a
}

// keptInt64 is an optional number attribute that keeps the value set on OPNsense when it is not configured. Extra plan modifiers run after
// UseStateForUnknown.
func keptInt64(description string, value int64, validators []validator.Int64, modifiers ...planmodifier.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{
		MarkdownDescription: description + keptDefault(strconv.FormatInt(value, 10)),
		Optional:            true,
		Computed:            true,
		PlanModifiers:       append([]planmodifier.Int64{int64planmodifier.UseStateForUnknown()}, modifiers...),
		Validators:          validators,
	}
}

// assignmentPrefixLengthDropped plans 64 for dhcp6_prefix_delegation_size when it is not configured and ipv6_type is set to another type
// than dhcp6: OPNsense then resets it to /64.
type assignmentPrefixLengthDropped struct{}

func (m assignmentPrefixLengthDropped) Description(_ context.Context) string {
	return "Plans 64 when not configured and ipv6_type is not dhcp6."
}

func (m assignmentPrefixLengthDropped) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m assignmentPrefixLengthDropped) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	var typeValue types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("ipv6_type"), &typeValue)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Before OPNsense 26.7.6 the field is absent and read as -1
	if !req.ConfigValue.IsNull() || req.PlanValue.IsUnknown() || req.PlanValue.ValueInt64() < 0 {
		return
	}
	if !typeValue.IsUnknown() && !typeValue.IsNull() && typeValue.ValueString() != "dhcp6" {
		resp.PlanValue = types.Int64Value(64)
	}
}

// hexIDPattern matches the canonical form OPNsense reads these IDs back in: lowercase hex, no leading zeros.
var hexIDPattern = regexp.MustCompile(`^(0x(0|[1-9a-f][0-9a-f]{0,15}))?$`)

var vlanHWFilterOptions = map[string]string{"0": "enabled", "1": "disabled", "2": "default"}

// prefixDelegationKey maps a prefix length to the option key of dhcp6-ia-pd-len ("0" is /64 ... "16" is /48).
func prefixDelegationKey(length int64) string {
	if length < 0 {
		return "none"
	}
	return strconv.FormatInt(64-length, 10)
}

func prefixDelegationLength(key string) int64 {
	n, err := strconv.ParseInt(key, 10, 64)
	if err != nil {
		return -1
	}
	return 64 - n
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
			"ipv6_track_prefix_id": keptValidatedString("Delegated hexadecimal IPv6 prefix ID, e.g. `0x9`, which determines the configurable /64 network ID based on the dynamic IPv6 connection. "+
				"Used with `ipv6_type` `track6` or `idassoc6`. Lowercase without leading zeros, as OPNsense reads it back.", `""`,
				stringvalidator.RegexMatches(hexIDPattern, "must be a lowercase hexadecimal value without leading zeros, e.g. 0x9, or empty")),
			"ipv6_track_interface_id": keptValidatedString("Hexadecimal IPv6 interface ID used to construct the lower part of the resulting IPv6 prefix address, e.g. `0xfff` "+
				"(at most `0x7fffffffffffffff`). Used with `ipv6_type` `track6` or `idassoc6`. Lowercase without leading zeros, as OPNsense reads it back.", `""`,
				stringvalidator.RegexMatches(hexIDPattern, "must be a lowercase hexadecimal value without leading zeros, e.g. 0xfff, or empty")),
			"spoof_mac": keptValidatedString("MAC address to spoof on the interface, in the format `xx:xx:xx:xx:xx:xx`, or `\"\"` for the hardware address. On a single VLAN interface `promiscuous` is required for this to work.", `""`,
				stringvalidator.RegexMatches(regexp.MustCompile(`^([0-9a-fA-F]{2}(:[0-9a-fA-F]{2}){5})?$`), "must be a MAC address in the format xx:xx:xx:xx:xx:xx, or empty")),
			"promiscuous": keptBool("When enabled, puts the interface into permanently promiscuous mode. Only to be used for specific use cases requiring the interface to receive all packets.", false),
			"mtu": keptInt64("MTU of the interface (576-65535), `-1` for the adapter's default (typically 1500).", -1,
				[]validator.Int64{int64validator.Any(int64validator.Between(576, 65535), int64validator.OneOf(-1))}),
			"mss": keptInt64("MSS clamping for TCP connections (576-65535): the value minus 40 (IPv4) or 60 (IPv6) is in effect. `-1` to disable.", -1,
				[]validator.Int64{int64validator.Any(int64validator.Between(576, 65535), int64validator.OneOf(-1))}),
			"dhcp_hostname": keptString("Hostname sent as DHCP client identifier and hostname when requesting a DHCP lease. Some ISPs may require this. Used with `ipv4_type` `dhcp`."),
			"dhcp_reject_from": schema.SetAttribute{
				MarkdownDescription: "IPv4 addresses of upstream DHCP servers to ignore, e.g. a cable modem that offers private IPs when it loses upstream sync. Used with `ipv4_type` `dhcp`." + keptDefault("[]"),
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
				Validators: []validator.Set{setvalidator.ValueStringsAre(stringvalidator.RegexMatches(
					regexp.MustCompile(`^(25[0-5]|2[0-4]\d|1?\d?\d)(\.(25[0-5]|2[0-4]\d|1?\d?\d)){3}$`), "must be an IPv4 address without prefix length"))},
			},
			"dhcp6_prefix_delegation_size": keptInt64("Delegated prefix length provided by the DHCPv6 server (48-64), `-1` for none. Only kept by OPNsense with `ipv6_type` `dhcp6`: "+
				"when not set, it becomes `64` if `ipv6_type` is another type.", 64,
				[]validator.Int64{int64validator.Any(int64validator.Between(48, 64), int64validator.OneOf(-1))}, assignmentPrefixLengthDropped{}),
			"dhcp6_prefix_only":                keptBool("When enabled, only requests an IPv6 prefix, not an IPv6 address. Used with `ipv6_type` `dhcp6`.", false),
			"dhcp6_send_prefix_hint":           keptBool("When enabled, sends an IPv6 prefix hint to indicate the desired prefix size for delegation. Used with `ipv6_type` `dhcp6`.", false),
			"override_hardware_settings":       keptBool("When enabled, the hardware settings below override the global interface settings.", false),
			"disable_checksum_offloading":      keptBool("When enabled, disables hardware checksum offloading. Used with `override_hardware_settings`.", false),
			"disable_segmentation_offloading":  keptBool("When enabled, disables hardware TCP segmentation offloading (TSO, TSO4, TSO6). Used with `override_hardware_settings`.", false),
			"disable_large_receive_offloading": keptBool("When enabled, disables hardware large receive offloading (LRO). Used with `override_hardware_settings`.", false),
			"vlan_hardware_filtering": keptValidatedString("VLAN hardware filtering: `enabled`, `disabled` or `default` (leave the driver default). Used with `override_hardware_settings`.", "enabled",
				stringvalidator.OneOf("enabled", "disabled", "default")),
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
	a := interfaces.Assignment{
		Enable:                        "1",
		BlockPriv:                     "0",
		BlockBogons:                   "0",
		Promiscuous:                   "0",
		DHCP6IAPDLen:                  "0",
		DHCP6PrefixOnly:               "0",
		DHCP6IAPDSendHint:             "0",
		HWSettingsOverwrite:           "0",
		DisableChecksumOffloading:     "0",
		DisableSegmentationOffloading: "0",
		DisableLargeReceiveOffloading: "0",
		DisableVLANHWFilter:           "0",
	}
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
	setString(d.IPv6TrackPrefixID, &a.Track6PrefixID)
	setString(d.IPv6TrackInterfaceID, &a.Track6IfID)
	setString(d.SpoofMAC, &a.SpoofMAC)
	setBool(d.Promiscuous, &a.Promiscuous)
	if !d.MTU.IsUnknown() && !d.MTU.IsNull() {
		a.MTU = tools.Int64ToStringNegative(d.MTU.ValueInt64())
	}
	if !d.MSS.IsUnknown() && !d.MSS.IsNull() {
		a.MSS = tools.Int64ToStringNegative(d.MSS.ValueInt64())
	}
	setString(d.DHCPHostname, &a.DHCPHostname)
	if !d.DHCPRejectFrom.IsUnknown() && !d.DHCPRejectFrom.IsNull() {
		a.DHCPRejectFrom = api.SelectedMapList(setToSlice(d.DHCPRejectFrom))
	}
	if !d.DHCP6PrefixDelegationSize.IsUnknown() && !d.DHCP6PrefixDelegationSize.IsNull() {
		a.DHCP6IAPDLen = api.SelectedMap(prefixDelegationKey(d.DHCP6PrefixDelegationSize.ValueInt64()))
	}
	setBool(d.DHCP6PrefixOnly, &a.DHCP6PrefixOnly)
	setBool(d.DHCP6SendPrefixHint, &a.DHCP6IAPDSendHint)
	setBool(d.OverrideHardwareSettings, &a.HWSettingsOverwrite)
	setBool(d.DisableChecksumOffloading, &a.DisableChecksumOffloading)
	setBool(d.DisableSegmentationOffloading, &a.DisableSegmentationOffloading)
	setBool(d.DisableLargeReceiveOffloading, &a.DisableLargeReceiveOffloading)
	if !d.VLANHardwareFiltering.IsUnknown() && !d.VLANHardwareFiltering.IsNull() {
		for key, name := range vlanHWFilterOptions {
			if name == d.VLANHardwareFiltering.ValueString() {
				a.DisableVLANHWFilter = api.SelectedMap(key)
			}
		}
	}
	return &a, nil
}

// convertAssignmentStructToSchema converts an assignment read from OPNsense. Before 26.7.6 the IP configuration fields are absent (empty):
// the interface is then reported enabled, without IP configuration.
func convertAssignmentStructToSchema(a *interfaces.Assignment) (*assignmentResourceModel, error) {
	enabled := tools.StringToBool(a.Enable)
	if !assignmentIPFieldsSupported(a) {
		enabled = true
	}
	vlanHWFilter, ok := vlanHWFilterOptions[a.DisableVLANHWFilter.String()]
	if !ok {
		vlanHWFilter = "enabled"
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

		IPv6TrackPrefixID:             types.StringValue(a.Track6PrefixID),
		IPv6TrackInterfaceID:          types.StringValue(a.Track6IfID),
		SpoofMAC:                      types.StringValue(a.SpoofMAC),
		Promiscuous:                   types.BoolValue(tools.StringToBool(a.Promiscuous)),
		MTU:                           types.Int64Value(tools.StringToInt64(a.MTU)),
		MSS:                           types.Int64Value(tools.StringToInt64(a.MSS)),
		DHCPHostname:                  types.StringValue(a.DHCPHostname),
		DHCPRejectFrom:                tools.StringSliceToSet(a.DHCPRejectFrom),
		DHCP6PrefixDelegationSize:     types.Int64Value(prefixDelegationLength(a.DHCP6IAPDLen.String())),
		DHCP6PrefixOnly:               types.BoolValue(tools.StringToBool(a.DHCP6PrefixOnly)),
		DHCP6SendPrefixHint:           types.BoolValue(tools.StringToBool(a.DHCP6IAPDSendHint)),
		OverrideHardwareSettings:      types.BoolValue(tools.StringToBool(a.HWSettingsOverwrite)),
		DisableChecksumOffloading:     types.BoolValue(tools.StringToBool(a.DisableChecksumOffloading)),
		DisableSegmentationOffloading: types.BoolValue(tools.StringToBool(a.DisableSegmentationOffloading)),
		DisableLargeReceiveOffloading: types.BoolValue(tools.StringToBool(a.DisableLargeReceiveOffloading)),
		VLANHardwareFiltering:         types.StringValue(vlanHWFilter),
	}, nil
}

// assignmentIPConfigured reports whether the plan sets an IP configuration attribute to a value other than its default, which needs OPNsense
// 26.7.6 or later: a non-empty string, a number set, a non-empty set, or a bool that differs from its default.
func assignmentIPConfigured(d *assignmentResourceModel) bool {
	for _, v := range []types.String{d.IPv4Type, d.IPv4Address, d.IPv4Gateway, d.IPv6Type, d.IPv6Address, d.IPv6Gateway, d.IPv6TrackInterface,
		d.IPv6TrackPrefixID, d.IPv6TrackInterfaceID, d.SpoofMAC, d.DHCPHostname} {
		if !v.IsUnknown() && !v.IsNull() && v.ValueString() != "" {
			return true
		}
	}
	if !d.VLANHardwareFiltering.IsUnknown() && !d.VLANHardwareFiltering.IsNull() && d.VLANHardwareFiltering.ValueString() != "enabled" {
		return true
	}
	if !d.DHCPRejectFrom.IsUnknown() && !d.DHCPRejectFrom.IsNull() && len(d.DHCPRejectFrom.Elements()) > 0 {
		return true
	}
	for _, v := range []types.Int64{d.MTU, d.MSS} {
		if !v.IsUnknown() && !v.IsNull() && v.ValueInt64() >= 0 {
			return true
		}
	}
	if v := d.DHCP6PrefixDelegationSize; !v.IsUnknown() && !v.IsNull() && v.ValueInt64() >= 0 && v.ValueInt64() != 64 {
		return true
	}
	for _, b := range []struct {
		value types.Bool
		def   bool
	}{{d.Enabled, true}, {d.BlockPrivate, false}, {d.BlockBogons, false}, {d.Promiscuous, false}, {d.DHCP6PrefixOnly, false},
		{d.DHCP6SendPrefixHint, false}, {d.OverrideHardwareSettings, false}, {d.DisableChecksumOffloading, false},
		{d.DisableSegmentationOffloading, false}, {d.DisableLargeReceiveOffloading, false}} {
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
