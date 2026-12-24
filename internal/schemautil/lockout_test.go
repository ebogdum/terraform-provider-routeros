package schemautil

import (
	"strings"
	"testing"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

func TestCheckFirewallLockout(t *testing.T) {
	cases := []struct {
		name     string
		menu     string
		body     client.Object
		ack      bool
		wantErr  bool
		wantSubs string
	}{
		{
			name:    "input/drop with no match -> reject",
			menu:    "/ip/firewall/filter",
			body:    client.Object{"chain": "input", "action": "drop"},
			wantErr: true, wantSubs: "input/drop",
		},
		{
			name: "input/drop with src-address -> allow",
			menu: "/ip/firewall/filter",
			body: client.Object{"chain": "input", "action": "drop", "src-address": "10.0.0.0/8"},
		},
		{
			name:    "forward/reject with no match -> reject",
			menu:    "/ipv6/firewall/filter",
			body:    client.Object{"chain": "forward", "action": "reject"},
			wantErr: true, wantSubs: "forward/reject",
		},
		{
			name: "input/accept -> allow",
			menu: "/ip/firewall/filter",
			body: client.Object{"chain": "input", "action": "accept"},
		},
		{
			name:    "input/drop with whitespace-only match -> reject",
			menu:    "/ip/firewall/filter",
			body:    client.Object{"chain": "input", "action": "drop", "src-address": "   "},
			wantErr: true, wantSubs: "input/drop",
		},
		{
			name: "ack=true bypasses",
			menu: "/ip/firewall/filter",
			body: client.Object{"chain": "input", "action": "drop"},
			ack:  true,
		},
		{
			name: "non-firewall menu -> allow",
			menu: "/ip/address",
			body: client.Object{"chain": "input", "action": "drop"},
		},
		{
			name: "output chain -> allow (not guarded)",
			menu: "/ip/firewall/filter",
			body: client.Object{"chain": "output", "action": "drop"},
		},
		{
			name:    "uppercase chain/action still detected",
			menu:    "/ip/firewall/filter",
			body:    client.Object{"chain": "INPUT", "action": "Drop"},
			wantErr: true, wantSubs: "input/drop",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckFirewallLockout(tc.menu, tc.body, tc.ack)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("want error, got nil")
				}
				if tc.wantSubs != "" && !strings.Contains(err.Error(), tc.wantSubs) {
					t.Fatalf("error %q does not contain %q", err.Error(), tc.wantSubs)
				}
				return
			}
			if err != nil {
				t.Fatalf("want nil, got %v", err)
			}
		})
	}
}

func TestRulesThatOnlyLookNarrowAreRefused(t *testing.T) {
	drop := func(extra client.Object) client.Object {
		body := client.Object{"chain": "input", "action": "drop"}
		for k, v := range extra {
			body[k] = v
		}
		return body
	}
	const filter = "/ip/firewall/filter"
	for _, extra := range []client.Object{
		{"src-address": "0.0.0.0/0"}, {"src-address": "::/0"}, {"in-interface-list": "all"},
		{"dst-port": "0-65535"}, {"connection-state": "new,established,related,invalid,untracked"},
		{"disabled": "no"}, {"comment": "x", "log": "yes"},
	} {
		if CheckFirewallLockout(filter, drop(extra), false) == nil {
			t.Errorf("%v was accepted", extra)
		}
	}
	for _, extra := range []client.Object{
		{"connection-limit": "100,32"}, {"nth": "2,1"}, {"packet-size": "0-100"}, {"ttl": "equal:1"},
		{"connection-state": "invalid"}, {"disabled": "yes"}, {"disabled": "true"},
	} {
		if err := CheckFirewallLockout(filter, drop(extra), false); err != nil {
			t.Errorf("%v: %v", extra, err)
		}
	}
	for menu, body := range map[string]client.Object{
		"/ip/firewall/raw":         {"chain": "prerouting", "action": "drop"},
		"/ip/firewall/nat":         {"chain": "dstnat", "action": "dst-nat", "to-addresses": "10.0.0.5"},
		"/interface/bridge/filter": {"chain": "input", "action": "drop"},
	} {
		if CheckFirewallLockout(menu, body, false) == nil {
			t.Errorf("%s: %v was accepted", menu, body)
		}
	}
}

func TestCheckUserLockout(t *testing.T) {
	admin := client.Object{".id": "*1", "name": "admin", "group": "full"}
	alice := client.Object{".id": "*2", "name": "alice", "group": "full"}
	resting := client.Object{".id": "*3", "name": "carol", "group": "full", "disabled": "true"}
	reader := client.Object{".id": "*4", "name": "bob", "group": "read"}
	cases := []struct {
		name    string
		users   []client.Object
		id      string
		change  client.Object
		self    string
		ack     bool
		wantErr bool
	}{
		{name: "delete the only admin", users: []client.Object{admin, reader}, id: "*1", wantErr: true},
		{name: "a disabled admin does not count", users: []client.Object{admin, resting}, id: "*1", wantErr: true},
		{name: "delete one of two admins", users: []client.Object{admin, alice}, id: "*1"},
		{name: "delete the provider's own account", users: []client.Object{admin, alice}, id: "*1", self: "admin", wantErr: true},
		{name: "disable the only admin", users: []client.Object{admin}, id: "*1", change: client.Object{"disabled": "yes"}, wantErr: true},
		{name: "move the only admin out of full", users: []client.Object{admin}, id: "*1", change: client.Object{"group": "read"}, wantErr: true},
		{name: "enable an admin", users: []client.Object{resting}, id: "*3", change: client.Object{"disabled": "no"}},
		{name: "delete a reader", users: []client.Object{admin, reader}, id: "*4"},
		{name: "acknowledged", users: []client.Object{admin}, id: "*1", ack: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckUserLockout(tc.users, tc.id, tc.change, tc.self, tc.ack)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, want error = %v", err, tc.wantErr)
			}
		})
	}
}

func TestCheckUserGroupPolicyLockout(t *testing.T) {
	const all = "read,write,policy,password,ssh,winbox,web,api,rest-api"
	cases := []struct {
		name, group, current, next string
		ack, wantErr               bool
	}{
		{name: "complete", group: "full", current: all, next: all + ",reboot"},
		{name: "loses api", group: "full", current: all, next: strings.Replace(all, ",api", ",!api", 1), wantErr: true},
		{name: "loses rest-api", group: "full", current: all, next: strings.TrimSuffix(all, ",rest-api"), wantErr: true},
		{name: "never had rest-api", group: "full", current: strings.TrimSuffix(all, ",rest-api"), next: strings.TrimSuffix(all, ",rest-api")},
		{name: "another group", group: "read", current: all, next: ""},
		{name: "acknowledged", group: "full", current: all, next: "api", ack: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckUserGroupPolicyLockout(tc.group, tc.current, tc.next, tc.ack)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, want error = %v", err, tc.wantErr)
			}
		})
	}
}

func TestCheckIPServiceLockout(t *testing.T) {
	for _, off := range []string{"true", "yes"} {
		rows := []client.Object{
			{"name": "ssh", "disabled": off},
			{"name": "winbox", "disabled": off},
			{"name": "ssh", "dynamic": "true", "disabled": "false"},
		}
		if CheckIPServiceLockout(rows, false) == nil {
			t.Errorf("disabled=%s: every service off was accepted", off)
		}
		if err := CheckIPServiceLockout(rows, true); err != nil {
			t.Errorf("acknowledged: %v", err)
		}
		rows[1]["disabled"] = "false"
		if err := CheckIPServiceLockout(rows, false); err != nil {
			t.Errorf("winbox is on: %v", err)
		}
	}
}

func TestCheckMACServerLockout(t *testing.T) {
	for _, p := range []string{"/tool/mac-server", "/tool/mac-server/mac-winbox", "/tool/mac-server/mac-winbox-server"} {
		if err := CheckMACServerLockout(p, client.Object{"allowed-interface-list": "all"}, false); err != nil {
			t.Fatalf("%s with allowed-interface-list=all should pass: %v", p, err)
		}
		if err := CheckMACServerLockout(p, client.Object{"allowed-interface-list": ""}, false); err == nil {
			t.Fatalf("%s with empty allowed-interface-list should reject", p)
		}
		if err := CheckMACServerLockout(p, client.Object{"allowed-interface-list": "none"}, false); err == nil {
			t.Fatalf("%s with none allowed-interface-list should reject", p)
		}
		if err := CheckMACServerLockout(p, client.Object{"allowed-interface-list": ""}, true); err != nil {
			t.Fatalf("%s ack should bypass: %v", p, err)
		}
		// Field absent from the body means the write does not touch
		// allowed-interface-list, so the guard must not fire (an empty
		// terraform config must not read as "set it to empty").
		if err := CheckMACServerLockout(p, client.Object{}, false); err != nil {
			t.Fatalf("%s with field absent should pass: %v", p, err)
		}
	}
	if err := CheckMACServerLockout("/ip/address", client.Object{"allowed-interface-list": ""}, false); err != nil {
		t.Fatalf("non-mac-server menu should pass: %v", err)
	}
}
