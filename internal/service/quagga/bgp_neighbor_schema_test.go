package quagga

import (
	"slices"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestConvertBGPNeighborSchemaToStructSendsBothFamilyKeys(t *testing.T) {
	tests := []struct {
		name          string
		family        []string
		multiProtocol string
	}{
		{"ipv4", []string{"ipv4"}, "0"},
		{"ipv6", []string{"ipv6"}, "0"},
		{"both", []string{"ipv4", "ipv6"}, "1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n, err := convertBGPNeighborSchemaToStruct(&bgpNeighborResourceModel{
				PeerIP:        types.StringValue("192.0.2.1"),
				MultiProtocol: types.BoolValue(tt.multiProtocol == "1"),
				Family:        tools.StringSliceToSet(tt.family),
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := []string(n.Family)
			slices.Sort(got)
			if !slices.Equal(got, tt.family) || n.MultiProtocol != tt.multiProtocol {
				t.Fatalf("expected family=%v multiprotocol=%q, got family=%v multiprotocol=%q", tt.family, tt.multiProtocol, got, n.MultiProtocol)
			}
		})
	}
}

func TestConvertBGPNeighborStructToSchemaFamily(t *testing.T) {
	tests := []struct {
		name          string
		neighbor      quagga.BGPNeighbor
		family        []string
		multiProtocol bool
	}{
		{"os-frr 2.0+ ipv4", quagga.BGPNeighbor{PeerIP: "192.0.2.1", Family: api.SelectedMapList{"ipv4"}}, []string{"ipv4"}, false},
		{"os-frr 2.0+ ipv4 on ipv6 peer", quagga.BGPNeighbor{PeerIP: "2001:db8::1", Family: api.SelectedMapList{"ipv4"}}, []string{"ipv4"}, false},
		{"os-frr 2.0+ both", quagga.BGPNeighbor{PeerIP: "192.0.2.1", Family: api.SelectedMapList{"ipv4", "ipv6"}}, []string{"ipv4", "ipv6"}, true},
		{"pre-2.0 ipv4 peer", quagga.BGPNeighbor{PeerIP: "192.0.2.1", MultiProtocol: "0"}, []string{"ipv4"}, false},
		{"pre-2.0 ipv6 peer", quagga.BGPNeighbor{PeerIP: "2001:db8::1", MultiProtocol: "0"}, []string{"ipv6"}, false},
		{"pre-2.0 multiprotocol", quagga.BGPNeighbor{PeerIP: "192.0.2.1", MultiProtocol: "1"}, []string{"ipv4", "ipv6"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model, err := convertBGPNeighborStructToSchema(&tt.neighbor)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := tools.SetToStringSlice(model.Family)
			slices.Sort(got)
			if !slices.Equal(got, tt.family) || model.MultiProtocol.ValueBool() != tt.multiProtocol {
				t.Fatalf("expected family=%v multi_protocol=%v, got family=%v multi_protocol=%v", tt.family, tt.multiProtocol, got, model.MultiProtocol.ValueBool())
			}
		})
	}
}
