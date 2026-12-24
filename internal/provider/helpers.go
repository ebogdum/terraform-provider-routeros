package provider

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

// canonRate expands every "/"-separated part of a rate value, returning the
// canonical string and whether the whole value parsed.
func canonRate(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return s, false
	}
	parts := strings.Split(s, "/")
	out := make([]string, len(parts))
	for i, p := range parts {
		n, ok := expandRateSuffix(strings.TrimSpace(p))
		if !ok {
			return s, false
		}
		out[i] = n
	}
	// A single rate is symmetric (rx=tx); RouterOS stores it as the pair "X/X".
	// Normalise to a pair so "10M" and "10M/10M" compare equal.
	if len(out) == 1 {
		out = append(out, out[0])
	}
	return strings.Join(out, "/"), true
}

func expandRateSuffix(p string) (string, bool) {
	if p == "" {
		return "", false
	}
	mult := int64(1)
	num := p
	switch p[len(p)-1] {
	case 'k', 'K':
		mult, num = 1000, p[:len(p)-1]
	case 'M':
		mult, num = 1000000, p[:len(p)-1]
	case 'G':
		mult, num = 1000000000, p[:len(p)-1]
	}
	if iv, err := strconv.ParseInt(num, 10, 64); err == nil {
		return strconv.FormatInt(iv*mult, 10), true
	}
	if mult != 1 {
		if fv, err := strconv.ParseFloat(num, 64); err == nil {
			return strconv.FormatInt(int64(fv*float64(mult)), 10), true
		}
	}
	return "", false
}

// diagBuf is the diagnostics type used by the Apply/Upsert helpers.
type diagBuf = diag.Diagnostics

// nullifyUnknownAttrs resolves any attribute still marked Unknown on the model
// to its typed Null value. It is called before writing plan-derived state back
// to Terraform (Create/Update). An Apply helper only assigns an attribute when
// the device response actually carries that key; a Computed attribute the
// device never returns (e.g. /ip/cloud dns-name on a board with DDNS off) is
// therefore left at its incoming value. On Create that incoming value is the
// plan's Unknown, and Terraform rejects a result that still has Unknowns
// ("Provider returned invalid result object after apply"). Resolving only
// Unknown -> Null is safe in every path: user-set Optional values and prior
// state are already known, so they are untouched.
func nullifyUnknownAttrs(m any) {
	rv := reflect.ValueOf(m)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return
	}
	rv = rv.Elem()
	if rv.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < rv.NumField(); i++ {
		f := rv.Field(i)
		if !f.CanSet() {
			continue
		}
		av, ok := f.Interface().(attr.Value)
		if !ok || !av.IsUnknown() {
			continue
		}
		switch av.(type) {
		case types.String:
			f.Set(reflect.ValueOf(types.StringNull()))
		case types.Bool:
			f.Set(reflect.ValueOf(types.BoolNull()))
		case types.Int64:
			f.Set(reflect.ValueOf(types.Int64Null()))
		case types.Float64:
			f.Set(reflect.ValueOf(types.Float64Null()))
		case types.Number:
			f.Set(reflect.ValueOf(types.NumberNull()))
		default:
			if nv, ok := nullOf(av); ok && reflect.TypeOf(nv) == f.Type() {
				f.Set(reflect.ValueOf(nv))
			}
		}
	}
}

// nullOf builds the null of av's own type, covering custom types (csvSetValue)
// and collections that the switch above cannot name.
func nullOf(av attr.Value) (attr.Value, bool) {
	ctx := context.Background()
	t := av.Type(ctx)
	nv, err := t.ValueFromTerraform(ctx, tftypes.NewValue(t.TerraformType(ctx), nil))
	if err != nil {
		return nil, false
	}
	return nv, true
}

// configureRegistry is called from every resource's and data source's
// Configure(). It pulls a *client.Registry out of ProviderData and stores it.
// Returns the registry plus a diagnostic if the provider isn't configured yet.
func configureRegistry(providerData any) (*client.Registry, diag.Diagnostics) {
	var d diag.Diagnostics
	if providerData == nil {
		return nil, d
	}
	reg, ok := providerData.(*client.Registry)
	if !ok {
		d.AddError("Unexpected provider data", fmt.Sprintf("got %T, want *client.Registry", providerData))
		return nil, d
	}
	return reg, d
}

// pickClient resolves a `router` attribute value to a *Client, falling back to
// the registry's default.
func pickClient(reg *client.Registry, routerAttr types.String, diags *diag.Diagnostics) *client.Client {
	if reg == nil {
		diags.AddError("Provider not configured", "the provider was not fully initialised before this resource was used")
		return nil
	}
	name := ""
	if !routerAttr.IsNull() && !routerAttr.IsUnknown() {
		name = routerAttr.ValueString()
	}
	c, err := reg.Get(name)
	if err != nil {
		diags.AddError("Unknown router", err.Error())
		return nil
	}
	return c
}

// naturalKeyCandidates lists the columns that, in priority order, are tested
// as the natural-key match during import. Many RouterOS menus pick one of
// these (name for /interface, address for /ip/address, dst-address for
// /ip/route, ...). Scanning a small, well-known list is safer than scanning
// every value of every row.
var naturalKeyCandidates = []string{
	"name",
	"address",
	"dst-address",
	"src-address",
	"gateway",
	"interface",
	"host",
	"comment",
	"target",
	"ipv6-address",
	"dns-name",
}

// lookupByNaturalKey scans rows at menuPath looking for one whose well-known
// natural-key column equals id. Used by every ImportState helper
// when the import target is not a bare *<id>.
func lookupByNaturalKey(ctx context.Context, c *client.Client, menuPath, id string) ([]client.Object, error) {
	rows, err := c.List(ctx, menuPath)
	if err != nil {
		return nil, err
	}
	for _, k := range naturalKeyCandidates {
		var hits []client.Object
		for _, r := range rows {
			if v, ok := r[k]; ok && v == id {
				hits = append(hits, r)
			}
		}
		if len(hits) > 0 {
			return hits, nil
		}
	}
	return nil, nil
}

// parseImportID splits a Terraform import ID into a router name and a key. The
// accepted shapes are <router>::<key>, <router>/<key> and <key>. A prefix only
// counts as a router when one is configured under that name, so addresses such
// as 10.0.0.1/24 and 2001:db8::1/64 are read as keys.
func parseImportID(reg *client.Registry, raw string) (router, key string) {
	for _, sep := range []string{"::", "/"} {
		candidate, rest, found := strings.Cut(raw, sep)
		if !found || candidate == "" || strings.HasPrefix(raw, "*") {
			continue
		}
		if _, err := reg.Get(candidate); err == nil {
			return candidate, rest
		}
	}
	return "", raw
}

func ambiguousImport(id string, rows []client.Object) string {
	found := make([]string, len(rows))
	for i, r := range rows {
		found[i] = r[".id"]
	}
	return fmt.Sprintf("%q matches %d records (%s). Import the one you want by its .id.",
		id, len(rows), strings.Join(found, ", "))
}

func newRunID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func warnUnplaced(diags *diag.Diagnostics, menuPath string, position int64) {
	diags.AddWarning("Rule order not checked", fmt.Sprintf(
		"position = %d on %s only orders rules created or changed in the same apply, and there were no others, "+
			"so this rule stays where RouterOS put it (new rules go last). "+
			"Use routeros_rule_order to fix the order of new and existing rules together.", position, menuPath))
}

func warnPending(reg *client.Registry, diags *diag.Diagnostics) bool {
	if reg == nil || !reg.Pending() {
		return false
	}
	diags.AddWarning("Router not contacted",
		client.ErrPendingConfig.Error()+"; the last known values are used for this plan.")
	return true
}
