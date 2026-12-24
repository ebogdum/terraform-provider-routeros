package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// attributeAliases lists attributes that write one and the same RouterOS
// property. Both spellings stay for existing configurations.
var attributeAliases = map[string][][2]string{
	"routeros_interface_ethernet": {
		{"sfp_ignore_rx_los", "ignore_rx_los"}, {"sfp_rate_select", "rate_select"},
	},
	"routeros_interface_wifi":             {{"authentication_types", "types"}},
	"routeros_interface_wifi_access_list": {{"days", "weekdays"}},
	"routeros_interface_wifi_configuration": {
		{"authentication_types", "types"}, {"tx_power", "max_tx_power"},
	},
	"routeros_interface_wifi_interworking": {{"hotspot20_dgaf", "dgaf"}},
	"routeros_interface_wifi_security": {
		{"authentication_types", "types"}, {"encryption", "ciphers"}, {"ft", "ft_enabled"},
		{"ft_reassociation_deadline", "ft_reassoc_deadline"},
	},
	"routeros_interface_wifi_steering": {
		{"neighbor_group", "neighbor_groups"}, {"transition_request_period", "transition_threshold_period"},
	},
	"routeros_interface_vrrp": {{"group_authority", "group_master"}},
}

func checkAliases(typeName string, config map[string]tftypes.Value, diags *diag.Diagnostics) {
	for _, pair := range attributeAliases[typeName] {
		a, b := config[pair[0]], config[pair[1]]
		if hasValue(a) && hasValue(b) {
			diags.AddAttributeError(path.Root(pair[1]), "Same setting given twice",
				fmt.Sprintf("`%s` and `%s` are the same RouterOS property. Set only `%s`.", pair[0], pair[1], pair[0]))
		}
	}
}
