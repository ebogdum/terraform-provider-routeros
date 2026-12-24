package provider

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Every property RouterOS renamed is written and read back under the name the
// running version or board uses, and the plan stays empty afterwards.
func TestRenamedPropertiesWorkOnEveryVersion(t *testing.T) {
	cases := []struct {
		resource, attribute string
		names               map[string]string
	}{
		{"routeros_ip_service", "address", map[string]string{"7.1": "address", "7.23.3": "address", "7.24.1": "available-from", "7.25.3": "available-from"}},
		{"routeros_interface_dot1x_server", "reauth_timeout", map[string]string{"7.1": "reauth-timeout", "7.23.3": "reauth-timeout", "7.24.1": "reauth-period"}},
		{"routeros_interface_bridge", "last_member_interval", map[string]string{"7.1": "last-member-interval", "7.24.1": "last-member-interval", "7.25": "last-member-query-interval"}},
		{"routeros_interface_vrrp", "group_authority", map[string]string{"7.9.2": "group-master", "7.10": "group-authority", "7.24.1": "group-authority"}},
		{"routeros_interface_vxlan", "vtep_vrf", map[string]string{"7.19.6": "vrf", "7.20": "vtep-vrf", "7.24.1": "vtep-vrf"}},
		{"routeros_ip_hotspot_user", "otp_secret", map[string]string{"7.20": "totp-secret", "7.21.3": "otp-secret", "7.24.1": "otp-secret"}},
		{"routeros_routing_bgp_connection", "output_as_override", map[string]string{"7.9.2": "as-override", "7.10": "output.as-override"}},
		{"routeros_routing_bgp_template", "output_remove_private_as", map[string]string{"7.9.2": "remove-private-as", "7.10": "output.remove-private-as"}},
		{"routeros_tool_e_mail", "server", map[string]string{"7.11.2": "address", "7.12": "server", "7.24.1": "server"}},
	}
	for _, tc := range cases {
		for version, wire := range tc.names {
			t.Run(tc.resource+"/"+version, func(t *testing.T) {
				f := newFakeRouter(t)
				f.version = version
				h := newHarness(t, tc.resource, onRouter(f))
				h.checkRename(f, tc.attribute, wire)
			})
		}
	}
}

func TestBoardSpecificNamesAreUsed(t *testing.T) {
	for board, wire := range map[string]string{"hAP ax^3": "mirror-source", "RB5009UPr+S+": "mirror-egress-target"} {
		f := newFakeRouter(t)
		f.board = board
		newHarness(t, "routeros_interface_ethernet_switch", onRouter(f)).checkRename(f, "mirror_source", wire)
	}
}

func TestBackToHomeUsersMenuFollowsTheVersion(t *testing.T) {
	for version, menu := range map[string]string{
		"7.17.2": "/ip/cloud/back-to-home-users", "7.18": "/ip/cloud/back-to-home-user", "7.24.1": "/ip/cloud/back-to-home-user",
	} {
		f := newFakeRouter(t)
		f.version = version
		h := newHarness(t, "routeros_ip_cloud_back_to_home_user", onRouter(f))
		h.createSeeding(f, attrMap{"name": str("phone")})
		if len(f.rows[menu]) != 1 {
			t.Errorf("%s: rows = %v, want one in %s", version, f.rows, menu)
		}
	}
}

func (h *protocolHarness) checkRename(f *fakeRouter, attribute, wire string) {
	h.t.Helper()
	config := attrMap{}
	for _, a := range h.schema.Block.Attributes {
		if a.Required || a.Name == attribute || a.Name == "name" {
			config[a.Name], _ = h.sampleValue(a, 0)
		}
	}
	if h.name == "routeros_ip_service" {
		config["name"] = str("ssh")
	}
	s := h.createSeeding(f, config)
	record := f.settings[f.lastMenu]
	if record == nil {
		record = f.find(f.lastMenu, scalarOf(s.attrs["id"]))
	}
	provider := strings.ReplaceAll(attribute, "_", "-")
	if record[wire] == "" {
		h.t.Errorf("%q was not sent: %v", wire, record)
	}
	if _, wrong := record[provider]; wrong && provider != wire {
		h.t.Errorf("%q was sent as well: %v", provider, record)
	}
	if c := h.changes(h.read(s), config); len(c) > 0 {
		h.t.Errorf("plan is not empty: %v", c)
	}
	record[wire] = "99"
	if config[attribute].Type().Is(tftypes.String) && len(h.changes(h.read(s), config)) == 0 {
		h.t.Error("a change on the router was not noticed")
	}
}
