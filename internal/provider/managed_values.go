package provider

import (
	"context"
	"encoding/json"
	"maps"
	"math/big"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
	"github.com/ebogdum/terraform-provider-routeros/internal/schemautil"
)

const (
	privateEchoed     = "echoed"
	privateConfigured = "configured"
)

type privateStore interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

func isLocalAttribute(name string) bool {
	switch name {
	case "id", "router", "position", "place_before", "lockout_ack":
		return true
	}
	return false
}

func attributesOf(raw tftypes.Value, diags *diag.Diagnostics) map[string]tftypes.Value {
	attrs := map[string]tftypes.Value{}
	if raw.IsNull() || !raw.IsKnown() {
		return attrs
	}
	if err := raw.As(&attrs); err != nil {
		diags.AddError("Unreadable resource data", err.Error())
	}
	return maps.Clone(attrs)
}

func rebuild(like tftypes.Value, attrs map[string]tftypes.Value) tftypes.Value {
	if like.IsNull() || len(attrs) == 0 {
		return like
	}
	return tftypes.NewValue(like.Type(), attrs)
}

func hasValue(v tftypes.Value) bool { return v.IsKnown() && !v.IsNull() }

// sameSwitch reports whether two strings are the yes/no and true/false spelling
// of one setting. RouterOS accepts both and answers with either.
func sameSwitch(a, b tftypes.Value) bool {
	var x, y string
	if !hasValue(a) || !hasValue(b) || a.As(&x) != nil || b.As(&y) != nil {
		return false
	}
	return switchSpelling(x) == switchSpelling(y)
}

func switchSpelling(s string) string {
	switch s {
	case "yes":
		return "true"
	case "no":
		return "false"
	}
	return s
}

func isZeroValue(v tftypes.Value) bool {
	if !hasValue(v) {
		return true
	}
	var s string
	if v.As(&s) == nil {
		return s == ""
	}
	var b bool
	if v.As(&b) == nil {
		return !b
	}
	n := new(big.Float)
	if v.As(&n) == nil {
		return n.Sign() == 0
	}
	var list []tftypes.Value
	return v.As(&list) == nil && len(list) == 0
}

func stringAttribute(attrs map[string]tftypes.Value, name string) types.String {
	v, ok := attrs[name]
	var s string
	if !ok || !hasValue(v) || v.As(&s) != nil {
		return types.StringNull()
	}
	return types.StringValue(s)
}

func boolAttribute(attrs map[string]tftypes.Value, name string) bool {
	var b bool
	v, ok := attrs[name]
	return ok && hasValue(v) && v.As(&b) == nil && b
}

func dropEmptyRouter(attrs map[string]tftypes.Value) {
	v, ok := attrs["router"]
	if ok && hasValue(v) && stringAttribute(attrs, "router").ValueString() == "" {
		attrs["router"] = tftypes.NewValue(v.Type(), nil)
	}
}

func presentNames(attrs map[string]tftypes.Value) map[string]bool {
	out := map[string]bool{}
	for name, v := range attrs {
		if hasValue(v) && !isLocalAttribute(name) {
			out[name] = true
		}
	}
	return out
}

func configuredNames(config tfsdk.Config, diags *diag.Diagnostics) map[string]bool {
	out := map[string]bool{}
	for name, v := range attributesOf(config.Raw, diags) {
		if !v.IsNull() {
			out[name] = true
		}
	}
	return out
}

func saveNames(ctx context.Context, store privateStore, key string, names map[string]bool, diags *diag.Diagnostics) {
	list := make([]string, 0, len(names))
	for n := range names {
		list = append(list, n)
	}
	slices.Sort(list)
	raw, err := json.Marshal(list)
	if err != nil {
		diags.AddError("Saving resource bookkeeping failed", err.Error())
		return
	}
	diags.Append(store.SetKey(ctx, key, raw)...)
}

func loadNames(ctx context.Context, store privateStore, key string, diags *diag.Diagnostics) (map[string]bool, bool) {
	raw, d := store.GetKey(ctx, key)
	diags.Append(d...)
	if len(raw) == 0 {
		return map[string]bool{}, false
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err != nil {
		diags.AddError("Reading resource bookkeeping failed", err.Error())
		return map[string]bool{}, false
	}
	out := make(map[string]bool, len(list))
	for _, n := range list {
		out[n] = true
	}
	return out, true
}

// unsettableAttributes maps attribute names to the properties menu can unset.
func unsettableAttributes(ctx context.Context, c *client.Client, menu string) map[string]string {
	out := map[string]string{}
	for wire := range c.Unsettable(ctx, menu) {
		out[strings.NewReplacer("-", "_", ".", "_").Replace(wire)] = wire
	}
	return out
}

var guardedRuleMenus = map[string]string{
	"routeros_ip_firewall_filter":      "/ip/firewall/filter",
	"routeros_ip_firewall_nat":         "/ip/firewall/nat",
	"routeros_ip_firewall_raw":         "/ip/firewall/raw",
	"routeros_ipv6_firewall_filter":    "/ipv6/firewall/filter",
	"routeros_ipv6_firewall_nat":       "/ipv6/firewall/nat",
	"routeros_ipv6_firewall_raw":       "/ipv6/firewall/raw",
	"routeros_interface_bridge_filter": "/interface/bridge/filter",
}

// checkRuleLockout refuses packet rules that would cut off management access.
func checkRuleLockout(typeName string, plan map[string]tftypes.Value, diags *diag.Diagnostics) {
	menu := guardedRuleMenus[typeName]
	if menu == "" {
		return
	}
	body := client.Object{}
	for name, v := range plan {
		if isLocalAttribute(name) || !hasValue(v) {
			continue
		}
		body[strings.ReplaceAll(name, "_", "-")] = scalarOf(v)
	}
	if err := schemautil.CheckFirewallLockout(menu, body, boolAttribute(plan, "lockout_ack")); err != nil {
		diags.AddError("Refusing dangerous firewall rule", err.Error())
	}
}

func scalarOf(v tftypes.Value) string {
	var s string
	if v.As(&s) == nil {
		return s
	}
	var b bool
	if v.As(&b) == nil {
		return client.FormatBool(b)
	}
	n := new(big.Float)
	if v.As(&n) == nil {
		return n.Text('f', -1)
	}
	return "set"
}
