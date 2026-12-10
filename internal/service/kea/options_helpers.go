package kea

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func optionsList(s types.Set) api.SelectedMapList {
	out := tools.SetToStringSlice(s)
	if out == nil {
		return api.SelectedMapList{}
	}
	return api.SelectedMapList(out)
}

// BOOTP sname/file header fields, as constrained by the OPNsense model.
var (
	bootpServerHostnameValidator = stringvalidator.RegexMatches(regexp.MustCompile(`^[^"]{0,63}$`), "must be at most 63 characters without double quotes")
	bootpBootFileNameValidator   = stringvalidator.RegexMatches(regexp.MustCompile(`^[^"]{0,127}$`), "must be at most 127 characters without double quotes")
)
