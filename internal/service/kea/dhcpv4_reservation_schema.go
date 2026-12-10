package kea

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpv4ReservationResourceModel describes the resource data model.
type dhcpv4ReservationResourceModel struct {
	SubnetId types.String `tfsdk:"subnet_id"`

	IpAddress  types.String `tfsdk:"ip_address"`
	MacAddress types.String `tfsdk:"mac_address"`
	ClientId   types.String `tfsdk:"client_id"`
	Hostname   types.String `tfsdk:"hostname"`

	NextServer     types.String `tfsdk:"next_server"`
	ServerHostname types.String `tfsdk:"server_hostname"`
	BootFileName   types.String `tfsdk:"boot_file_name"`

	Options types.Set `tfsdk:"options"`

	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func dhcpv4ReservationResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Configure DHCPv4 reservations for Kea.",

		Attributes: map[string]schema.Attribute{
			"subnet_id": schema.StringAttribute{
				MarkdownDescription: "Subnet ID the reservation belongs to.",
				Required:            true,
			},
			"ip_address": schema.StringAttribute{
				MarkdownDescription: "IP address to offer to the client.",
				Required:            true,
			},
			"mac_address": schema.StringAttribute{
				MarkdownDescription: "MAC/Ether address of the client in question. Exactly one of `mac_address` and `client_id` must be set. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"client_id": schema.StringAttribute{
				MarkdownDescription: "ID of the client in question, as a colon-separated hexadecimal sequence (e.g. `01:02:f3`). Exactly one of `mac_address` and `client_id` must be set. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^(?:[0-9A-Fa-f]{2}(?::[0-9A-Fa-f]{2})+)?$`), "must be a colon-separated hexadecimal sequence (e.g. 01:02:f3)"),
				},
			},
			"next_server": schema.StringAttribute{
				MarkdownDescription: "Boot server IPv4 address sent in the BOOTP siaddr field. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"server_hostname": schema.StringAttribute{
				MarkdownDescription: "Boot server hostname sent in the BOOTP sname field (maximum 63 bytes). Requires OPNsense 26.7.11 or later. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Validators:          []validator.String{bootpServerHostnameValidator},
			},
			"boot_file_name": schema.StringAttribute{
				MarkdownDescription: "Boot filename sent in the BOOTP file field (maximum 127 bytes). Requires OPNsense 26.7.11 or later. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Validators:          []validator.String{bootpBootFileNameValidator},
			},
			"hostname": schema.StringAttribute{
				MarkdownDescription: "Hostname to offer to the client. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"options": schema.SetAttribute{
				MarkdownDescription: "UUIDs of `opnsense_kea_dhcpv4_option` resources sent to the clients. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the reservation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func dhcpv4ReservationDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Configure DHCPv4 reservations for Kea.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the reservation.",
				Required:            true,
			},
			"subnet_id": dschema.StringAttribute{
				MarkdownDescription: "Subnet ID the reservation belongs to.",
				Computed:            true,
			},
			"ip_address": dschema.StringAttribute{
				MarkdownDescription: "IP address to offer to the client.",
				Computed:            true,
			},
			"mac_address": dschema.StringAttribute{
				MarkdownDescription: "MAC/Ether address of the client in question.",
				Computed:            true,
			},
			"client_id": dschema.StringAttribute{
				MarkdownDescription: "ID of the client in question.",
				Computed:            true,
			},
			"next_server": dschema.StringAttribute{
				MarkdownDescription: "Boot server IPv4 address sent in the BOOTP siaddr field.",
				Computed:            true,
			},
			"server_hostname": dschema.StringAttribute{
				MarkdownDescription: "Boot server hostname sent in the BOOTP sname field. Requires OPNsense 26.7.11 or later.",
				Computed:            true,
			},
			"boot_file_name": dschema.StringAttribute{
				MarkdownDescription: "Boot filename sent in the BOOTP file field. Requires OPNsense 26.7.11 or later.",
				Computed:            true,
			},
			"hostname": dschema.StringAttribute{
				MarkdownDescription: "Hostname to offer to the client.",
				Computed:            true,
			},
			"options": dschema.SetAttribute{MarkdownDescription: "UUIDs of the custom options sent to the clients.", Computed: true, ElementType: types.StringType},
			"description": dschema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Computed:            true,
			},
		},
	}
}

func convertDhcpv4ReservationSchemaToStruct(d *dhcpv4ReservationResourceModel) (*kea.ReservationV4, error) {
	return &kea.ReservationV4{
		Subnet:         api.SelectedMap(d.SubnetId.ValueString()),
		IpAddress:      d.IpAddress.ValueString(),
		HwAddress:      d.MacAddress.ValueString(),
		ClientID:       d.ClientId.ValueString(),
		Hostname:       d.Hostname.ValueString(),
		NextServer:     d.NextServer.ValueString(),
		ServerHostname: d.ServerHostname.ValueString(),
		BootFileName:   d.BootFileName.ValueString(),
		Options:        optionsList(d.Options),
		Description:    d.Description.ValueString(),
	}, nil
}

func convertDhcpv4ReservationStructToSchema(d *kea.ReservationV4) (*dhcpv4ReservationResourceModel, error) {
	return &dhcpv4ReservationResourceModel{
		SubnetId:       types.StringValue(d.Subnet.String()),
		IpAddress:      types.StringValue(d.IpAddress),
		MacAddress:     types.StringValue(d.HwAddress),
		ClientId:       types.StringValue(d.ClientID),
		Hostname:       types.StringValue(d.Hostname),
		NextServer:     types.StringValue(d.NextServer),
		ServerHostname: types.StringValue(d.ServerHostname),
		BootFileName:   types.StringValue(d.BootFileName),
		Options:        tools.StringSliceToSet(d.Options),
		Description:    types.StringValue(d.Description),
	}, nil
}
