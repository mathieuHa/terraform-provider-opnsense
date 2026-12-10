package kea

import (
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv6SubnetResourceModel describes the resource data model.
type dhcpv6SubnetResourceModel struct {
	Subnet      types.String `tfsdk:"subnet"`
	Allocator   types.String `tfsdk:"allocator"`
	PDAllocator types.String `tfsdk:"pd_allocator"`
	Pools       types.Set    `tfsdk:"pools"`
	Interface   types.String `tfsdk:"interface"`

	ValidLifetime types.Int64 `tfsdk:"valid_lifetime"`
	DynamicPrefix types.Bool  `tfsdk:"dynamic_prefix"`
	AutoCollect   types.Bool  `tfsdk:"auto_collect"`

	DdnsForwardZone            types.String `tfsdk:"ddns_forward_zone"`
	DdnsReverseZone            types.String `tfsdk:"ddns_reverse_zone"`
	DdnsQualifyingSuffix       types.String `tfsdk:"ddns_qualifying_suffix"`
	DdnsDnsServer              types.String `tfsdk:"ddns_dns_server"`
	DdnsDnsPort                types.Int64  `tfsdk:"ddns_dns_port"`
	DdnsDomainKeyName          types.String `tfsdk:"ddns_key_name"`
	DdnsDomainKeySecret        types.String `tfsdk:"ddns_key_secret"`
	DdnsDomainKeyAlgorithm     types.String `tfsdk:"ddns_key_algorithm"`
	DdnsOverrideNoUpdate       types.Bool   `tfsdk:"ddns_override_no_update"`
	DdnsOverrideClientUpdate   types.Bool   `tfsdk:"ddns_override_client_update"`
	DdnsUpdateOnRenew          types.Bool   `tfsdk:"ddns_update_on_renew"`
	DdnsConflictResolutionMode types.String `tfsdk:"ddns_conflict_resolution_mode"`

	DnsServers   types.Set `tfsdk:"dns_servers"`
	DomainSearch types.Set `tfsdk:"domain_search"`

	Options types.Set `tfsdk:"options"`

	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func dhcpv6SubnetResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure DHCPv6 subnets for Kea.",

		Attributes: map[string]schema.Attribute{
			"subnet": schema.StringAttribute{
				MarkdownDescription: "IPv6 Subnet (e.g. `\"2001:db8::/64\"`). Required unless `dynamic_prefix` is enabled, in which case it must be empty. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"allocator": schema.StringAttribute{
				MarkdownDescription: "Address allocator to use. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"pd_allocator": schema.StringAttribute{
				MarkdownDescription: "Prefix delegation allocator. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"pools": schema.SetAttribute{
				MarkdownDescription: "Set of address pools (e.g. `\"2001:db8::100 - 2001:db8::200\"`). Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"interface": schema.StringAttribute{
				MarkdownDescription: "Interface to listen on, e.g. `lan`. It must be one of the interfaces selected in the Kea DHCPv6 settings.",
				Required:            true,
			},
			"valid_lifetime": schema.Int64Attribute{
				MarkdownDescription: "Valid lifetime in seconds for this subnet scope, `-1` for the server default. Defaults to `-1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
				Validators:          []validator.Int64{int64validator.AtLeast(-1)},
			},
			"dynamic_prefix": schema.BoolAttribute{
				MarkdownDescription: "When enabled, use the identity association prefix allocated to `interface` and generate the subnet and pools automatically; `subnet` and `pools` must then be empty. DHCP options that are not auto collected are unaffected by prefix changes and remain static. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"auto_collect": schema.BoolAttribute{
				MarkdownDescription: "When enabled, automatically update option data for relevant attributes such as DNS servers when applying settings from the GUI; `dns_servers` and `domain_search` must then be empty. With `dynamic_prefix`, this sets the correct primary IP address automatically. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"ddns_forward_zone": schema.StringAttribute{
				MarkdownDescription: "DNS zone where DHCP clients should be registered (e.g. `home.arpa.`). Requires `ddns_dns_server` and an enabled `opnsense_kea_ddns_settings`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"ddns_reverse_zone": schema.StringAttribute{
				MarkdownDescription: "Full reverse DNS zone receiving PTR updates (e.g. `8.b.d.0.1.0.0.2.ip6.arpa.`). Not adjusted when `dynamic_prefix` is enabled. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"ddns_qualifying_suffix": schema.StringAttribute{
				MarkdownDescription: "Suffix appended to the host name a client sends in option 81 to create an FQDN (e.g. `home.arpa.`). Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"ddns_dns_server": schema.StringAttribute{
				MarkdownDescription: "Authoritative DNS server receiving dynamic updates. Requires `ddns_forward_zone`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"ddns_dns_port": schema.Int64Attribute{
				MarkdownDescription: "Port of the authoritative DNS server, `-1` for the default (53). Defaults to `-1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
			},
			"ddns_key_name": schema.StringAttribute{
				MarkdownDescription: "TSIG key name used for secure DNS updates. Requires `ddns_key_secret`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"ddns_key_secret": schema.StringAttribute{
				MarkdownDescription: "Base64 encoded TSIG key secret. Requires `ddns_key_name` and `ddns_key_algorithm`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Sensitive:           true,
			},
			"ddns_key_algorithm": schema.StringAttribute{
				MarkdownDescription: "Algorithm used for TSIG authentication: `hmac-md5`, `hmac-sha1`, `hmac-sha224`, `hmac-sha256`, `hmac-sha384` or `hmac-sha512`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Validators:          []validator.String{stringvalidator.OneOf("", "hmac-md5", "hmac-sha1", "hmac-sha224", "hmac-sha256", "hmac-sha384", "hmac-sha512")},
			},
			"ddns_override_no_update": schema.BoolAttribute{
				MarkdownDescription: "When enabled, ignore the client's wish for no DDNS updates to be performed. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"ddns_override_client_update": schema.BoolAttribute{
				MarkdownDescription: "When enabled, ignore the client's delegation requests and let Kea perform the DNS updates even though the client indicated it would do so itself. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"ddns_update_on_renew": schema.BoolAttribute{
				MarkdownDescription: "When enabled, always update the DNS information when a lease is renewed, even if it has not changed. May impact performance for servers with many clients that renew often. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"ddns_conflict_resolution_mode": schema.StringAttribute{
				MarkdownDescription: "How DDNS conflicts with DHCID records are handled: empty for `check-with-dhcid`, `no-check-with-dhcid`, `check-exists-with-dhcid` or `no-check-without-dhcid`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Validators:          []validator.String{stringvalidator.OneOf("", "no-check-with-dhcid", "check-exists-with-dhcid", "no-check-without-dhcid")},
			},
			"dns_servers": schema.SetAttribute{
				MarkdownDescription: "DNS servers to offer. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"domain_search": schema.SetAttribute{
				MarkdownDescription: "Domain search list. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"options": schema.SetAttribute{
				MarkdownDescription: "UUIDs of `opnsense_kea_dhcpv6_option` resources sent to the clients. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the subnet.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func dhcpv6SubnetDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Configure DHCPv6 subnets for Kea.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the subnet.",
				Required:            true,
			},
			"subnet": dschema.StringAttribute{
				MarkdownDescription: "IPv6 Subnet.",
				Computed:            true,
			},
			"allocator": dschema.StringAttribute{
				MarkdownDescription: "Address allocator in use.",
				Computed:            true,
			},
			"pd_allocator": dschema.StringAttribute{
				MarkdownDescription: "Prefix delegation allocator in use.",
				Computed:            true,
			},
			"pools": dschema.SetAttribute{
				MarkdownDescription: "Set of address pools.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"interface": dschema.StringAttribute{
				MarkdownDescription: "Interface to listen on.",
				Computed:            true,
			},
			"valid_lifetime":                dschema.Int64Attribute{MarkdownDescription: "Valid lifetime in seconds for this subnet scope, `-1` for the server default.", Computed: true},
			"dynamic_prefix":                dschema.BoolAttribute{MarkdownDescription: "Whether the subnet and pools are generated from the identity association prefix allocated to the interface.", Computed: true},
			"auto_collect":                  dschema.BoolAttribute{MarkdownDescription: "Whether option data such as DNS servers is collected automatically.", Computed: true},
			"ddns_forward_zone":             dschema.StringAttribute{MarkdownDescription: "DNS zone where DHCP clients are registered.", Computed: true},
			"ddns_reverse_zone":             dschema.StringAttribute{MarkdownDescription: "Full reverse DNS zone receiving PTR updates.", Computed: true},
			"ddns_qualifying_suffix":        dschema.StringAttribute{MarkdownDescription: "Suffix appended to the host name a client sends in option 81.", Computed: true},
			"ddns_dns_server":               dschema.StringAttribute{MarkdownDescription: "Authoritative DNS server receiving dynamic updates.", Computed: true},
			"ddns_dns_port":                 dschema.Int64Attribute{MarkdownDescription: "Port of the authoritative DNS server, `-1` for the default (53).", Computed: true},
			"ddns_key_name":                 dschema.StringAttribute{MarkdownDescription: "TSIG key name used for secure DNS updates.", Computed: true},
			"ddns_key_secret":               dschema.StringAttribute{MarkdownDescription: "Base64 encoded TSIG key secret.", Computed: true, Sensitive: true},
			"ddns_key_algorithm":            dschema.StringAttribute{MarkdownDescription: "Algorithm used for TSIG authentication.", Computed: true},
			"ddns_override_no_update":       dschema.BoolAttribute{MarkdownDescription: "Whether the client's wish for no DDNS updates is ignored.", Computed: true},
			"ddns_override_client_update":   dschema.BoolAttribute{MarkdownDescription: "Whether the client's delegation requests are ignored.", Computed: true},
			"ddns_update_on_renew":          dschema.BoolAttribute{MarkdownDescription: "Whether DNS information is updated on every lease renewal.", Computed: true},
			"ddns_conflict_resolution_mode": dschema.StringAttribute{MarkdownDescription: "How DDNS conflicts with DHCID records are handled; empty for `check-with-dhcid`.", Computed: true},
			"dns_servers": dschema.SetAttribute{
				MarkdownDescription: "DNS servers offered.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"domain_search": dschema.SetAttribute{
				MarkdownDescription: "Domain search list.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"options": dschema.SetAttribute{MarkdownDescription: "UUIDs of the custom options sent to the clients.", Computed: true, ElementType: types.StringType},
			"description": dschema.StringAttribute{
				MarkdownDescription: "Optional description.",
				Computed:            true,
			},
		},
	}
}

func convertDhcpv6SubnetSchemaToStruct(d *dhcpv6SubnetResourceModel) (*kea.SubnetV6, error) {
	return &kea.SubnetV6{
		Subnet:      d.Subnet.ValueString(),
		Allocator:   api.SelectedMap(d.Allocator.ValueString()),
		PDAllocator: api.SelectedMap(d.PDAllocator.ValueString()),
		Pools:       tools.SetToString(d.Pools, "\n"),
		Interface:   api.SelectedMap(d.Interface.ValueString()),
		OptionData: kea.OptionDataV6{
			DomainNameServers: tools.SetToStringSlice(d.DnsServers),
			DomainSearch:      tools.SetToStringSlice(d.DomainSearch),
		},
		ValidLifetime:              tools.Int64ToStringNegative(d.ValidLifetime.ValueInt64()),
		DynamicPrefix:              tools.BoolToString(d.DynamicPrefix.ValueBool()),
		OptionDataAutocollect:      tools.BoolToString(d.AutoCollect.ValueBool()),
		DDNSForwardZone:            d.DdnsForwardZone.ValueString(),
		DDNSReverseZone:            d.DdnsReverseZone.ValueString(),
		DDNSQualifyingSuffix:       d.DdnsQualifyingSuffix.ValueString(),
		DDNSDNSServer:              d.DdnsDnsServer.ValueString(),
		DDNSDNSPort:                tools.Int64ToStringNegative(d.DdnsDnsPort.ValueInt64()),
		DDNSDomainKeyName:          d.DdnsDomainKeyName.ValueString(),
		DDNSDomainKeySecret:        d.DdnsDomainKeySecret.ValueString(),
		DDNSDomainKeyAlgorithm:     api.SelectedMap(d.DdnsDomainKeyAlgorithm.ValueString()),
		DDNSOverrideNoUpdate:       tools.BoolToString(d.DdnsOverrideNoUpdate.ValueBool()),
		DDNSOverrideClientUpdate:   tools.BoolToString(d.DdnsOverrideClientUpdate.ValueBool()),
		DDNSUpdateOnRenew:          tools.BoolToString(d.DdnsUpdateOnRenew.ValueBool()),
		DDNSConflictResolutionMode: api.SelectedMap(d.DdnsConflictResolutionMode.ValueString()),
		Options:                    optionsList(d.Options),
		Description:                d.Description.ValueString(),
	}, nil
}

func convertDhcpv6SubnetStructToSchema(d *kea.SubnetV6) (*dhcpv6SubnetResourceModel, error) {
	return &dhcpv6SubnetResourceModel{
		Subnet:       types.StringValue(d.Subnet),
		Allocator:    types.StringValue(d.Allocator.String()),
		PDAllocator:  types.StringValue(d.PDAllocator.String()),
		Pools:        tools.StringSliceToSet(strings.Split(d.Pools, "\n")),
		Interface:    types.StringValue(d.Interface.String()),
		DnsServers:   tools.StringSliceToSet(d.OptionData.DomainNameServers),
		DomainSearch: tools.StringSliceToSet(d.OptionData.DomainSearch),
		Options:      tools.StringSliceToSet(d.Options),
		Description:  types.StringValue(d.Description),

		ValidLifetime:              types.Int64Value(tools.StringToInt64(d.ValidLifetime)),
		DynamicPrefix:              types.BoolValue(tools.StringToBool(d.DynamicPrefix)),
		AutoCollect:                types.BoolValue(tools.StringToBool(d.OptionDataAutocollect)),
		DdnsForwardZone:            types.StringValue(d.DDNSForwardZone),
		DdnsReverseZone:            types.StringValue(d.DDNSReverseZone),
		DdnsQualifyingSuffix:       types.StringValue(d.DDNSQualifyingSuffix),
		DdnsDnsServer:              types.StringValue(d.DDNSDNSServer),
		DdnsDnsPort:                types.Int64Value(tools.StringToInt64(d.DDNSDNSPort)),
		DdnsDomainKeyName:          types.StringValue(d.DDNSDomainKeyName),
		DdnsDomainKeySecret:        types.StringValue(d.DDNSDomainKeySecret),
		DdnsDomainKeyAlgorithm:     types.StringValue(d.DDNSDomainKeyAlgorithm.String()),
		DdnsOverrideNoUpdate:       types.BoolValue(tools.StringToBool(d.DDNSOverrideNoUpdate)),
		DdnsOverrideClientUpdate:   types.BoolValue(tools.StringToBool(d.DDNSOverrideClientUpdate)),
		DdnsUpdateOnRenew:          types.BoolValue(tools.StringToBool(d.DDNSUpdateOnRenew)),
		DdnsConflictResolutionMode: types.StringValue(d.DDNSConflictResolutionMode.String()),
	}, nil
}
