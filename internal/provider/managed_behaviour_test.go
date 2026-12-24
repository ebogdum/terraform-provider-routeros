package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func errorsOf(diags []*tfprotov6.Diagnostic) string {
	return problems(diags, tfprotov6.DiagnosticSeverityError)
}

func warningsOf(diags []*tfprotov6.Diagnostic) string {
	return problems(diags, tfprotov6.DiagnosticSeverityWarning)
}

func yes(v bool) tftypes.Value  { return tftypes.NewValue(tftypes.Bool, v) }
func num(n int64) tftypes.Value { return tftypes.NewValue(tftypes.Number, n) }

func rule(comment string, more attrMap) attrMap {
	return with(attrMap{
		"chain": str("input"), "action": str("accept"), "protocol": str("tcp"), "comment": str(comment),
	}, more)
}

func order(f *fakeRouter, menu string) string {
	var out []string
	for _, r := range f.rows[menu] {
		out = append(out, r["comment"])
	}
	return strings.Join(out, ",")
}

const filterMenu = "/ip/firewall/filter"

func TestARuleMatcherRemovedOnTheDeviceIsPutBack(t *testing.T) {
	f := newFakeRouter(t)
	h := newHarness(t, "routeros_ip_firewall_filter", onRouter(f))
	config := rule("ssh", attrMap{"src_address": str("10.0.0.0/8")})
	s := h.apply(nil, config)
	f.edit(filterMenu, "*1", func(row map[string]string) { delete(row, "src-address") })
	s = h.read(s)
	if c := h.changes(s, config); len(c) != 1 || !strings.HasPrefix(c[0], "src_address") {
		t.Fatalf("plan = %v, want src_address only", c)
	}
	h.apply(s, config)
	if got := f.rows[filterMenu][0]["src-address"]; got != "10.0.0.0/8" {
		t.Errorf("src-address = %q after repair", got)
	}
}

func TestChangingAnotherAttributeKeepsTheRuleComment(t *testing.T) {
	f := newFakeRouter(t)
	h := newHarness(t, "routeros_ip_firewall_filter", onRouter(f))
	s := h.importOf(f, map[string]string{"chain": "input", "action": "accept", "protocol": "tcp", "comment": "by hand"})
	config := attrMap{"chain": str("input"), "action": str("accept"), "protocol": str("udp")}
	h.apply(s, config)
	if got := f.rows[filterMenu][0]["comment"]; got != "by hand" {
		t.Errorf("comment = %q, want it untouched", got)
	}
}

func (h *protocolHarness) importOf(f *fakeRouter, row map[string]string) *resourceState {
	row[".id"] = "*1"
	f.nextID = 1
	f.rows[filterMenu] = []map[string]string{row}
	return h.importID("*1")
}

func TestAnAttributeDroppedFromConfigurationIsCleared(t *testing.T) {
	f := newFakeRouter(t)
	f.unset[filterMenu] = []string{"src-address"}
	h := newHarness(t, "routeros_ip_firewall_filter", onRouter(f))
	s := h.apply(nil, rule("ssh", attrMap{"src_address": str("10.0.0.0/8"), "log": str("yes")}))
	config := attrMap{"chain": str("input"), "action": str("accept"), "protocol": str("tcp"), "log": str("yes")}
	s = h.apply(h.read(s), config)
	row := f.rows[filterMenu][0]
	if _, still := row["src-address"]; still || row["comment"] != "" {
		t.Errorf("row = %v, want src-address and comment gone", row)
	}
	if row["log"] != "true" || row["protocol"] != "tcp" {
		t.Errorf("row = %v, an unrelated property was cleared", row)
	}
	if c := h.changes(h.read(s), config); len(c) > 0 {
		t.Errorf("plan after clearing is not empty: %v", c)
	}
}

func TestDroppingTheMatcherThatNarrowsADropRuleIsRefused(t *testing.T) {
	f := newFakeRouter(t)
	f.unset[filterMenu] = []string{"src-address"}
	h := newHarness(t, "routeros_ip_firewall_filter", onRouter(f))
	drop := attrMap{"chain": str("input"), "action": str("drop")}
	s := h.apply(nil, with(drop, attrMap{"src_address": str("192.0.2.0/24")}))
	_, diags := h.tryApply(s, drop)
	if !strings.Contains(errorsOf(diags), "matches everything") {
		t.Fatalf("diagnostics = %q, want a refusal", errorsOf(diags))
	}
	if f.rows[filterMenu][0]["src-address"] == "" {
		t.Error("the matcher was cleared although the change was refused")
	}
}

func TestALoneRuleWithAPositionWarns(t *testing.T) {
	f := newFakeRouter(t)
	f.rows[filterMenu] = []map[string]string{{".id": "*F0", "chain": "input", "action": "drop", "comment": "drop all"}}
	h := newHarness(t, "routeros_ip_firewall_filter", onRouter(f))
	_, diags := h.tryApply(nil, rule("late", attrMap{"position": num(10)}))
	if errorsOf(diags) != "" || !strings.Contains(warningsOf(diags), "routeros_rule_order") {
		t.Fatalf("diagnostics = %q / %q, want one warning", errorsOf(diags), warningsOf(diags))
	}
}

func TestRuleOrderKeepsTheListedOrder(t *testing.T) {
	f := newFakeRouter(t)
	for _, r := range []string{"a", "drop", "b"} {
		f.nextID++
		f.rows[filterMenu] = append(f.rows[filterMenu], map[string]string{".id": "*" + r, "comment": r})
	}
	h := newHarness(t, "routeros_rule_order", onRouter(f))
	list := func(ids ...string) attrMap {
		var vs []tftypes.Value
		for _, id := range ids {
			vs = append(vs, str(id))
		}
		return attrMap{"menu": str(filterMenu), "sequence": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, vs)}
	}
	config := list("*a", "*b", "*drop")
	s := h.apply(nil, config)
	if got := order(f, filterMenu); got != "a,b,drop" {
		t.Fatalf("order = %s", got)
	}
	rows := f.rows[filterMenu]
	rows[0], rows[2] = rows[2], rows[0]
	if c := h.changes(h.read(s), config); len(c) != 1 {
		t.Errorf("a changed order plans %v, want sequence", c)
	}
	imported := h.importID(filterMenu)
	if c := h.changes(imported, list("*drop", "*b", "*a")); len(c) > 0 {
		t.Errorf("import plans %v", c)
	}
}

func TestImportRefusesAnAmbiguousName(t *testing.T) {
	f := newFakeRouter(t)
	f.rows["/ip/address"] = []map[string]string{
		{".id": "*1", "address": "10.0.0.1/24", "interface": "bridge"},
		{".id": "*2", "address": "10.0.1.1/24", "interface": "bridge"},
		{".id": "*3", "address": "10.0.2.1/24", "interface": "ether9"},
	}
	h := newHarness(t, "routeros_ip_address", onRouter(f))
	resp, err := h.server.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{TypeName: h.name, ID: "bridge"})
	if err != nil {
		t.Fatal(err)
	}
	if got := errorsOf(resp.Diagnostics); !strings.Contains(got, "*1, *2") {
		t.Errorf("diagnostics = %q, want both ids", got)
	}
	if s := h.importID("10.0.2.1/24"); scalarOf(s.attrs["id"]) != "*3" {
		t.Errorf("an address with a slash was not found")
	}
}

func TestTheLastAdministratorCannotBeRemoved(t *testing.T) {
	f := newFakeRouter(t)
	f.rows["/user"] = []map[string]string{{".id": "*F1", "name": "provider", "group": "read"}}
	h := newHarness(t, "routeros_user", onRouter(f))
	config := attrMap{"name": str("root"), "group": str("full"), "password": str("x")}
	s := h.apply(nil, config)
	for _, change := range []attrMap{{"disabled": yes(true)}, {"group": str("read")}} {
		if _, diags := h.tryApply(s, with(config, change)); errorsOf(diags) == "" {
			t.Errorf("%v was accepted", change)
		}
	}
	f.rows["/user"] = append(f.rows["/user"], map[string]string{".id": "*F2", "name": "other", "group": "full"})
	h.apply(s, with(config, attrMap{"group": str("read")}))
}

func TestTheWriteOnlyPasswordIsSentAndNeverStored(t *testing.T) {
	f := newFakeRouter(t)
	h := newHarness(t, "routeros_user", onRouter(f))
	config := attrMap{"name": str("bob"), "group": str("read"), "password_wo": str("first"), "password_wo_version": num(1)}
	s := h.apply(nil, config)
	if got := f.rows["/user"][0]["password"]; got != "first" {
		t.Fatalf("password on the router = %q", got)
	}
	delete(f.rows["/user"][0], "password")
	if !s.attrs["password_wo"].IsNull() || !s.attrs["password"].IsNull() {
		t.Fatal("the password is in state")
	}
	config["password_wo"] = str("second")
	if c := h.changes(s, config); len(c) > 0 {
		t.Errorf("a new password without a new version plans %v", c)
	}
	config["password_wo_version"] = num(2)
	s = h.apply(s, config)
	if got := f.rows["/user"][0]["password"]; got != "second" {
		t.Errorf("password on the router = %q", got)
	}
	resp, err := h.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName: h.name, PriorState: h.state(s), PriorPrivate: s.private,
		ProposedNewState: h.dynamic(h.objType, h.proposed(s, with(config, attrMap{"password_wo_version": num(1)}))),
		Config:           h.dynamic(h.objType, with(config, attrMap{"password_wo_version": num(1)})),
	})
	if err != nil {
		t.Fatal(err)
	}
	if errorsOf(resp.Diagnostics) == "" {
		t.Error("a lower version was accepted")
	}
}

const testKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAABAgMEBQYHCAkKCwwNDg8QERITFBUWFxgZGhscHR4f someone"

func TestAnSSHKeyIsBoundToItsUserAndChecked(t *testing.T) {
	f := newFakeRouter(t)
	fingerprint, err := sshFingerprint(testKey)
	if err != nil {
		t.Fatal(err)
	}
	f.rows["/user/ssh-keys"] = []map[string]string{{".id": "*1", "user": "bob", "fingerprint": fingerprint + "="}}
	h := newHarness(t, "routeros_user_ssh_keys", onRouter(f))
	config := attrMap{"user": str("bob"), "key": str(testKey)}
	s := h.importID("*1")
	if got := scalarOf(s.attrs["fingerprint"]); got != fingerprint {
		t.Errorf("fingerprint = %q, want it without padding", got)
	}
	planned, _ := h.plan(s, config)
	if len(planned.RequiresReplace) > 0 {
		t.Errorf("the same key plans a replacement")
	}
	other := with(config, attrMap{"key": str(strings.Replace(testKey, "BQYH", "BQYI", 1))})
	if planned, _ = h.plan(s, other); len(planned.RequiresReplace) == 0 {
		t.Errorf("another key does not plan a replacement")
	}
	for id, ok := range map[string]bool{
		`{"id":"*1","user":"bob","public_key":"` + testKey + `"}`: true,
		`{"id":"*1","user":"eve"}`:                                false,
		`{"id":"*1","public_key":"ssh-ed25519 AAAA"}`:             false,
	} {
		resp, err := h.server.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{TypeName: h.name, ID: id})
		if err != nil {
			t.Fatal(err)
		}
		if (errorsOf(resp.Diagnostics) == "") != ok {
			t.Errorf("import %s: %q, want ok = %v", id, errorsOf(resp.Diagnostics), ok)
		}
	}
}
