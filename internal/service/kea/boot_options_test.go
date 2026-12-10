package kea

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestCheckBootOptionsSupported(t *testing.T) {
	for _, c := range []struct {
		name, response string
		bootFileName   string
		wantErrors     int
	}{
		{"26.7.10", `{"subnet4":{"next_server":""}}`, "pxelinux.0", 1},
		{"26.7.11", `{"subnet4":{"next_server":"","boot_file_name":""}}`, "pxelinux.0", 0},
		{"not set", `not called`, "", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if c.response == "not called" {
					t.Error("unexpected request")
				}
				_, _ = w.Write([]byte(c.response))
			}))
			defer srv.Close()
			client := api.NewClient(api.Options{Uri: srv.URL, MaxRetries: 1})

			var diags diag.Diagnostics
			checkBootOptionsSupported(context.Background(), client, "/kea/dhcpv4/get_subnet", "subnet4", types.StringValue(""), types.StringValue(c.bootFileName), &diags)
			if diags.ErrorsCount() != c.wantErrors {
				t.Fatalf("expected %d errors, got %v", c.wantErrors, diags)
			}
		})
	}
}
