package provider

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func managedTypeNames() []string {
	var out []string
	for _, newResource := range registryResources() {
		r, ok := newResource().(*managedResource)
		if !ok {
			continue
		}
		resp := &resource.MetadataResponse{}
		r.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "routeros"}, resp)
		out = append(out, resp.TypeName)
	}
	return out
}

// importOnly holds the menus of records RouterOS creates itself.
var importOnly = map[string]string{
	"routeros_user_manager_session":              "/user-manager/session",
	"routeros_certificate_builtin":               "/certificate/builtin",
	"routeros_interface_wifi_registration_table": "/interface/wifi/registration-table",
	"routeros_routing_rip_neighbor":              "/routing/rip/neighbor",
	"routeros_routing_rpki_session":              "/routing/rpki/session",
}

func TestRecordsRouterOSCreatesCanOnlyBeImported(t *testing.T) {
	for name, menu := range importOnly {
		t.Run(name, func(t *testing.T) {
			f := newFakeRouter(t)
			f.rows[menu] = []map[string]string{{".id": "*1"}}
			h := newHarness(t, name, onRouter(f))
			if _, diags := h.tryApply(nil, attrMap{}); problems(diags, tfprotov6.DiagnosticSeverityError) == "" {
				t.Error("creating one was accepted")
			}
			s := h.importID("*1")
			if c := h.changes(s, attrMap{}); len(c) > 0 {
				t.Errorf("plan after import is not empty: %v", c)
			}
			h.destroy(s)
		})
	}
}

// overrides replaces sampled values that only make sense together.
var overrides = map[string]attrMap{
	"routeros_ip_service":    {"name": str("ssh")},
	"routeros_ip_dns_static": {"regexp": tftypes.NewValue(tftypes.String, nil)},
}

// Every resource is created, planned again, changed, damaged behind Terraform's
// back, imported and destroyed. Nothing may change that was not asked for.
func TestEveryResourceLifecycle(t *testing.T) {
	for _, name := range managedTypeNames() {
		if importOnly[name] != "" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFakeRouter(t)
			h := newHarness(t, name, onRouter(f))
			runLifecycle(t, h, f)
		})
	}
}

func runLifecycle(t *testing.T, h *protocolHarness, f *fakeRouter) {
	first, second := h.sampleConfigs()
	created := h.createSeeding(f, first)
	menu := f.lastMenu
	if c := h.changes(created, first); len(c) > 0 {
		t.Errorf("plan after create is not empty: %v", c)
	}
	refreshed := h.read(created)
	if c := h.changes(refreshed, first); len(c) > 0 {
		t.Errorf("plan after refresh is not empty: %v", c)
	}
	h.checkUpdate(f, refreshed, first, second, menu)
	h.checkImport(refreshed, first)
	h.checkDrift(f, refreshed, first, menu)
	h.destroy(refreshed)
}

func (h *protocolHarness) sampleConfigs() (first, second attrMap) {
	h.t.Helper()
	first, second = attrMap{}, attrMap{}
	for _, a := range h.schema.Block.Attributes {
		if a.Name == "lockout_ack" {
			first[a.Name], _ = h.sampleValue(a, 0)
		}
		if !(a.Optional || a.Required) || a.WriteOnly || isLocalAttribute(a.Name) || a.Name == "password_wo_version" {
			continue
		}
		v, ok := h.sampleValue(a, 0)
		if !ok {
			h.t.Errorf("no sample value for %s", a.Name)
			continue
		}
		first[a.Name] = v
		if next, ok := h.sampleValue(a, 1); ok {
			second[a.Name] = next
		}
	}
	for _, pair := range attributeAliases[h.name] {
		delete(first, pair[1])
		delete(second, pair[1])
	}
	maps.Copy(first, overrides[h.name])
	for name := range overrides[h.name] {
		delete(second, name)
	}
	return first, second
}

// createSeeding creates the resource. Menus with fixed rows first get the row
// the configuration names, as real hardware would have it.
func (h *protocolHarness) createSeeding(f *fakeRouter, config attrMap) *resourceState {
	h.t.Helper()
	s, diags := h.tryApply(nil, config)
	first := problems(diags, tfprotov6.DiagnosticSeverityError)
	if first == "" {
		return s
	}
	row := map[string]string{".id": "*F1"}
	for name, v := range config {
		if v.Type().Is(str("").Type()) {
			row[strings.ReplaceAll(name, "_", "-")] = scalarOf(v)
		}
	}
	keep := map[string]string{".id": "*F1"}
	for _, k := range []string{"name", "interface", "irq", "cpu", "number"} {
		if v, ok := row[k]; ok {
			keep[k] = v
		}
	}
	f.rows[f.lastMenu] = []map[string]string{keep}
	s, diags = h.tryApply(nil, config)
	if p := problems(diags, tfprotov6.DiagnosticSeverityError); p != "" {
		h.t.Fatalf("create: %s\nbefore seeding: %s", p, first)
	}
	return s
}

// checkUpdate changes one attribute alone, which must leave all others as they
// are, and then all of them together, which must send every one of them.
func (h *protocolHarness) checkUpdate(f *fakeRouter, prior *resourceState, first, second attrMap, menu string) {
	h.t.Helper()
	inPlace := h.inPlaceChanges(prior, first, second)
	names := slices.Sorted(maps.Keys(inPlace))
	if len(names) == 0 {
		return
	}
	single := with(first, attrMap{names[0]: inPlace[names[0]]})
	if c := h.changes(prior, single); len(c) != 1 {
		h.t.Errorf("changing %s plans %v", names[0], c)
	}
	h.apply(h.apply(prior, single), first)

	before := map[string]string{}
	f.edit(menu, scalarOf(prior.attrs["id"]), func(row map[string]string) { maps.Copy(before, row) })
	all := with(first, inPlace)
	after := h.apply(prior, all)
	var stale []string
	f.edit(menu, scalarOf(prior.attrs["id"]), func(row map[string]string) {
		for _, name := range names {
			k := strings.ReplaceAll(name, "_", "-")
			if v, ok := row[k]; ok && v == before[k] {
				stale = append(stale, name)
			}
		}
	})
	if len(stale) > 0 {
		h.t.Errorf("changes to %v did not reach the router", stale)
	}
	if c := h.changes(h.read(after), all); len(c) > 0 {
		h.t.Errorf("plan after the update is not empty: %v", c)
	}
	h.apply(after, first)
}

func (h *protocolHarness) inPlaceChanges(prior *resourceState, first, second attrMap) attrMap {
	h.t.Helper()
	planned, _ := h.plan(prior, with(first, second))
	replaces := map[string]bool{}
	for _, p := range planned.RequiresReplace {
		replaces[strings.Trim(strings.TrimPrefix(p.String(), "AttributeName("), `")`)] = true
	}
	out := attrMap{}
	for name, v := range second {
		same := sameSwitch(v, first[name]) || v.Equal(first[name])
		if !replaces[name] && !same {
			out[name] = v
		}
	}
	return out
}

func (h *protocolHarness) checkImport(s *resourceState, config attrMap) {
	h.t.Helper()
	id := scalarOf(s.attrs["id"])
	if !strings.HasPrefix(id, "*") {
		return
	}
	imported := h.importID(id)
	if v := imported.attrs["router"]; !v.IsNull() {
		h.t.Errorf("router = %s after import, want null", v)
	}
	planned, _ := h.plan(imported, config)
	if len(planned.RequiresReplace) > 0 {
		h.t.Errorf("import plans a replacement: %v", planned.RequiresReplace)
	}
}

func (h *protocolHarness) checkDrift(f *fakeRouter, s *resourceState, config attrMap, menu string) {
	h.t.Helper()
	lost := map[string]string{}
	f.edit(menu, scalarOf(s.attrs["id"]), func(row map[string]string) {
		for k, v := range row {
			if k != ".id" && k != "name" && v != "false" && v != "" {
				lost[k] = v
				delete(row, k)
			}
		}
	})
	if len(lost) == 0 {
		return
	}
	drifted := h.read(s)
	if drifted != nil && len(h.changes(drifted, config)) == 0 {
		h.t.Errorf("%d properties vanished from the router and the plan is empty", len(lost))
	}
}
