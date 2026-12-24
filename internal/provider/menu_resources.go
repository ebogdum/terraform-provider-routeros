package provider

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// menuAttributes reads a space-separated list of property names. A trailing "?"
// marks a yes/no property and a trailing "!" a required one.
func menuAttributes(list string) []menuAttribute {
	var out []menuAttribute
	for _, w := range strings.Fields(list) {
		out = append(out, menuAttribute{
			wire:     strings.TrimRight(w, "?!"),
			isBool:   strings.HasSuffix(w, "?"),
			reserved: strings.HasSuffix(w, "!"),
		})
	}
	return out
}

func newMenuResource(typeName, menu string, shape menuShape, attrs string) func() resource.Resource {
	return func() resource.Resource {
		return &menuResource{
			typeName:    typeName,
			menu:        menu,
			shape:       shape,
			description: "Manages RouterOS `" + menu + "`. Only on hardware that has this menu.",
			attrs:       menuAttributes(attrs),
		}
	}
}

func menuResources() []func() resource.Resource {
	const poe = "/interface/ethernet/poe"
	const l3hw = "/interface/ethernet/switch/l3hw-settings"
	const qos = "/interface/ethernet/switch/qos"
	return []func() resource.Resource{
		newMenuResource("_interface_ethernet_poe_settings", poe+"/settings", settingsMenu,
			"psu-max-power psu1-max-power psu2-max-power jack-max-power jack1-max-power jack2-max-power "+
				"2pin-max-power 2pin1-max-power 2pin2-max-power poe-in-max-power"),
		newMenuResource("_interface_ethernet_switch_l3hw_settings", l3hw, settingsMenu,
			"autorestart? icmp-reply-on-error? ipv6-hw?"),
		newMenuResource("_interface_ethernet_switch_l3hw_settings_advanced", l3hw+"/advanced", settingsMenu,
			"neigh-discovery-burst-delay neigh-discovery-burst-limit neigh-discovery-interval neigh-dump-retries "+
				"neigh-keepalive-interval route-index-delay-max route-index-delay-min route-queue-limit-high "+
				"route-queue-limit-low shwp-reset-counter"),
		newMenuResource("_interface_ethernet_switch_qos_settings", qos+"/settings", settingsMenu,
			"mirror-buffers mirror-profile multicast-buffers shared-buffers"),
		newMenuResource("_interface_ethernet_switch_qos_port", qos+"/port", fixedRowsMenu,
			"name! map profile trust-l2 trust-l3 tx-manager egress-rate-queue0 egress-rate-queue1 egress-rate-queue2 "+
				"egress-rate-queue3 egress-rate-queue4 egress-rate-queue5 egress-rate-queue6 egress-rate-queue7"),
		newMenuResource("_interface_ethernet_switch_qos_profile", qos+"/profile", collectionMenu,
			"name! automap? comment disabled? dscp pcp traffic-class"),
		newMenuResource("_interface_ethernet_switch_qos_map", qos+"/map", collectionMenu,
			"name! comment disabled?"),
		newMenuResource("_interface_ethernet_switch_qos_tx_manager", qos+"/tx-manager", collectionMenu,
			"name! comment disabled? queue-buffers"),
	}
}
