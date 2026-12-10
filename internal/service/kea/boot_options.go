package kea

import (
	"context"
	"encoding/json"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// checkBootOptionsSupported adds an error when server_hostname or boot_file_name is set but OPNsense (before 26.7.11) has no such field,
// which it would silently ignore. getEndpoint returns the defaults of a new item wrapped in monad.
func checkBootOptionsSupported(ctx context.Context, c *api.Client, getEndpoint, monad string, serverHostname, bootFileName types.String, diags *diag.Diagnostics) {
	if serverHostname.ValueString() == "" && bootFileName.ValueString() == "" {
		return
	}
	var body map[string]map[string]json.RawMessage
	if _, err := api.Call(c, ctx, api.RPCOpts{BaseEndpoint: getEndpoint, Method: "GET"}, &body); err != nil {
		diags.AddError("Client Error", "Unable to check support for server_hostname and boot_file_name, got error: "+err.Error())
		return
	}
	if _, ok := body[monad]["boot_file_name"]; ok {
		return
	}
	for name, value := range map[string]types.String{"server_hostname": serverHostname, "boot_file_name": bootFileName} {
		if value.ValueString() != "" {
			diags.AddAttributeError(path.Root(name), "Unsupported OPNsense version", name+" requires OPNsense 26.7.11 or later.")
		}
	}
}
