package interfaces

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestConvertAssignmentStructToSchemaBefore2676(t *testing.T) {
	// Before OPNsense 26.7.6 the assignment API only returns if, descr and lock
	model, err := convertAssignmentStructToSchema(&interfaces.Assignment{Device: api.SelectedMap("lo1"), Description: "TEST", Lock: "1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !model.Enabled.ValueBool() || model.IPv4Type.ValueString() != "" || model.IPv4Address.ValueString() != "" || model.BlockPrivate.ValueBool() {
		t.Fatalf("expected an enabled interface without IP configuration, got %+v", model)
	}
	if model.Device.ValueString() != "lo1" || model.Description.ValueString() != "TEST" || !model.Lock.ValueBool() {
		t.Fatalf("unexpected device, description or lock: %+v", model)
	}
}

func TestConvertAssignmentStructToSchemaIPFields(t *testing.T) {
	model, err := convertAssignmentStructToSchema(&interfaces.Assignment{
		Device:      api.SelectedMap("lo1"),
		Lock:        "0",
		Enable:      "0",
		Type4:       api.SelectedMap("staticv4"),
		IPAddr:      "192.0.2.1/32",
		Type6:       api.SelectedMap("track6"),
		BlockPriv:   "0",
		BlockBogons: "1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.Enabled.ValueBool() || model.IPv4Type.ValueString() != "staticv4" || model.IPv4Address.ValueString() != "192.0.2.1/32" ||
		model.IPv6Type.ValueString() != "track6" || model.BlockPrivate.ValueBool() || !model.BlockBogons.ValueBool() {
		t.Fatalf("unexpected conversion: %+v", model)
	}
}

func TestConvertAssignmentSchemaToStructNew(t *testing.T) {
	a, err := convertAssignmentSchemaToStruct(&assignmentResourceModel{
		Device:       types.StringValue("lo1"),
		Description:  types.StringValue("TEST"),
		Lock:         types.BoolValue(false),
		Enabled:      types.BoolUnknown(),
		IPv4Type:     types.StringValue("staticv4"),
		IPv4Address:  types.StringValue("192.0.2.1/32"),
		IPv6Type:     types.StringUnknown(),
		BlockPrivate: types.BoolUnknown(),
		BlockBogons:  types.BoolUnknown(),
	}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.Enable != "1" || a.BlockPriv != "0" || a.BlockBogons != "0" || a.Type6 != "" {
		t.Fatalf("expected the OPNsense defaults for unknown attributes, got %+v", a)
	}
	if a.Device != "lo1" || a.Type4 != "staticv4" || a.IPAddr != "192.0.2.1/32" || a.Lock != "0" {
		t.Fatalf("expected the planned values, got %+v", a)
	}
}

func TestConvertAssignmentSchemaToStructKeepsCurrentValues(t *testing.T) {
	current := &interfaces.Assignment{
		Device:      api.SelectedMap("lo1"),
		Description: "OLD",
		Lock:        "1",
		Enable:      "1",
		Type4:       api.SelectedMap("staticv4"),
		IPAddr:      "192.0.2.1/32",
		Gateway:     api.SelectedMap("GW"),
		BlockPriv:   "1",
		BlockBogons: "1",
		Identifier:  "opt1",
	}
	a, err := convertAssignmentSchemaToStruct(&assignmentResourceModel{
		Device:       types.StringValue("lo1"),
		Description:  types.StringValue("NEW"),
		Lock:         types.BoolValue(false),
		Enabled:      types.BoolUnknown(),
		IPv4Type:     types.StringUnknown(),
		IPv4Address:  types.StringValue("192.0.2.2/32"),
		IPv4Gateway:  types.StringNull(),
		BlockPrivate: types.BoolValue(false),
		BlockBogons:  types.BoolUnknown(),
	}, current)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.Enable != "1" || a.Type4 != "staticv4" || a.Gateway != "GW" || a.BlockBogons != "1" {
		t.Fatalf("expected the current values for unknown attributes, got %+v", a)
	}
	if a.Description != "NEW" || a.Lock != "0" || a.IPAddr != "192.0.2.2/32" || a.BlockPriv != "0" {
		t.Fatalf("expected the planned values, got %+v", a)
	}
	if a.Identifier != "" || current.Description != "OLD" {
		t.Fatalf("expected a copy without identifier, got %+v (current %+v)", a, current)
	}
}

func TestAssignmentIPConfiguredBools(t *testing.T) {
	model := func(enabled, blockPrivate, blockBogons types.Bool) *assignmentResourceModel {
		return &assignmentResourceModel{
			IPv4Type: types.StringUnknown(), IPv4Address: types.StringUnknown(), IPv4Gateway: types.StringUnknown(), IPv6Type: types.StringUnknown(),
			IPv6Address: types.StringUnknown(), IPv6Gateway: types.StringUnknown(), IPv6TrackInterface: types.StringUnknown(),
			Enabled: enabled, BlockPrivate: blockPrivate, BlockBogons: blockBogons,
		}
	}
	cases := []struct {
		name string
		d    *assignmentResourceModel
		want bool
	}{
		{"defaults", model(types.BoolValue(true), types.BoolValue(false), types.BoolValue(false)), false},
		{"unknown", model(types.BoolUnknown(), types.BoolUnknown(), types.BoolUnknown()), false},
		{"disabled", model(types.BoolValue(false), types.BoolValue(false), types.BoolValue(false)), true},
		{"block_private", model(types.BoolValue(true), types.BoolValue(true), types.BoolValue(false)), true},
		{"block_bogons", model(types.BoolUnknown(), types.BoolUnknown(), types.BoolValue(true)), true},
	}
	for _, c := range cases {
		if got := assignmentIPConfigured(c.d); got != c.want {
			t.Errorf("%s: expected %v, got %v", c.name, c.want, got)
		}
	}
}

func TestAssignmentValueDropped(t *testing.T) {
	static := []string{"staticv4"}
	cases := []struct {
		name      string
		config    types.String
		typeValue types.String
		want      bool
	}{
		{"type changed to dhcp, address not configured", types.StringNull(), types.StringValue("dhcp"), true},
		{"type changed to none, address not configured", types.StringNull(), types.StringValue(""), true},
		{"static type, address not configured", types.StringNull(), types.StringValue("staticv4"), false},
		{"address configured", types.StringValue("192.0.2.1/32"), types.StringValue("dhcp"), false},
		{"type unknown", types.StringNull(), types.StringUnknown(), false},
		{"type null", types.StringNull(), types.StringNull(), false},
	}
	for _, c := range cases {
		if got := assignmentValueDropped(c.config, c.typeValue, static); got != c.want {
			t.Errorf("%s: expected %v, got %v", c.name, c.want, got)
		}
	}
}

func TestConvertAssignmentInterfaceSettings(t *testing.T) {
	model, err := convertAssignmentStructToSchema(&interfaces.Assignment{
		Enable:              "1",
		MTU:                 "1400",
		DHCP6IAPDLen:        api.SelectedMap("8"),
		DHCPRejectFrom:      api.SelectedMapList{"192.0.2.1"},
		DisableVLANHWFilter: api.SelectedMap("2"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if model.MTU.ValueInt64() != 1400 || model.MSS.ValueInt64() != -1 || model.DHCP6PrefixDelegationSize.ValueInt64() != 56 ||
		len(model.DHCPRejectFrom.Elements()) != 1 || model.VLANHardwareFiltering.ValueString() != "default" {
		t.Fatalf("unexpected conversion: %+v", model)
	}

	model.MTU = types.Int64Value(-1)
	model.DHCP6PrefixDelegationSize = types.Int64Value(48)
	model.VLANHardwareFiltering = types.StringValue("disabled")
	a, err := convertAssignmentSchemaToStruct(model, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.MTU != "" || a.DHCP6IAPDLen != "16" || a.DisableVLANHWFilter != "1" || len(a.DHCPRejectFrom) != 1 {
		t.Fatalf("unexpected conversion: %+v", a)
	}
	if !assignmentIPConfigured(model) {
		t.Fatal("expected the interface settings to need OPNsense 26.7.6")
	}
}
