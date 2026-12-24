package provider

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type attrMap = map[string]tftypes.Value

// protocolHarness drives the provider the way Terraform does.
type protocolHarness struct {
	t       *testing.T
	server  tfprotov6.ProviderServer
	name    string
	schema  *tfprotov6.Schema
	objType tftypes.Object
}

type resourceState struct {
	attrs   attrMap
	private []byte
}

var providerSchemas = sync.OnceValues(func() (*tfprotov6.GetProviderSchemaResponse, error) {
	return providerserver.NewProtocol6(New("test")())().GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
})

func newHarness(t *testing.T, name string, provider attrMap) *protocolHarness {
	t.Helper()
	server := providerserver.NewProtocol6(New("test")())()
	schemas, err := providerSchemas()
	if err != nil {
		t.Fatal(err)
	}
	h := &protocolHarness{t: t, server: server, name: name}
	conf := h.dynamic(schemas.Provider.ValueType().(tftypes.Object), provider)
	resp, err := server.ConfigureProvider(context.Background(), &tfprotov6.ConfigureProviderRequest{Config: conf})
	if err != nil {
		t.Fatal(err)
	}
	h.must("configure", resp.Diagnostics)
	h.schema = schemas.ResourceSchemas[name]
	if h.schema == nil {
		t.Fatalf("no resource %s", name)
	}
	h.objType = h.schema.ValueType().(tftypes.Object)
	return h
}

func onRouter(f *fakeRouter) attrMap {
	return attrMap{
		"host": str(f.url), "username": str("provider"), "password": str("p"),
		"max_retries": tftypes.NewValue(tftypes.Number, 0),
	}
}

func str(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }

func (h *protocolHarness) dynamic(typ tftypes.Object, attrs attrMap) *tfprotov6.DynamicValue {
	h.t.Helper()
	full := attrMap{}
	for name, at := range typ.AttributeTypes {
		full[name] = tftypes.NewValue(at, nil)
		if v, ok := attrs[name]; ok {
			full[name] = v
		}
	}
	dv, err := tfprotov6.NewDynamicValue(typ, tftypes.NewValue(typ, full))
	if err != nil {
		h.t.Fatal(err)
	}
	return &dv
}

func (h *protocolHarness) absent() *tfprotov6.DynamicValue {
	dv, err := tfprotov6.NewDynamicValue(h.objType, tftypes.NewValue(h.objType, nil))
	if err != nil {
		h.t.Fatal(err)
	}
	return &dv
}

func (h *protocolHarness) state(s *resourceState) *tfprotov6.DynamicValue {
	if s == nil {
		return h.absent()
	}
	return h.dynamic(h.objType, s.attrs)
}

func (h *protocolHarness) decode(dv *tfprotov6.DynamicValue) attrMap {
	h.t.Helper()
	v, err := dv.Unmarshal(h.objType)
	if err != nil {
		h.t.Fatal(err)
	}
	if v.IsNull() {
		return nil
	}
	out := attrMap{}
	if err := v.As(&out); err != nil {
		h.t.Fatal(err)
	}
	return out
}

func problems(diags []*tfprotov6.Diagnostic, severity tfprotov6.DiagnosticSeverity) string {
	var out []string
	for _, d := range diags {
		if d.Severity == severity {
			out = append(out, fmt.Sprintf("%s: %s (%s)", d.Summary, d.Detail, d.Attribute))
		}
	}
	return strings.Join(out, "\n")
}

func (h *protocolHarness) must(step string, diags []*tfprotov6.Diagnostic) {
	h.t.Helper()
	if p := problems(diags, tfprotov6.DiagnosticSeverityError); p != "" {
		h.t.Fatalf("%s: %s", step, p)
	}
}

func (h *protocolHarness) validate(config attrMap) []*tfprotov6.Diagnostic {
	h.t.Helper()
	resp, err := h.server.ValidateResourceConfig(context.Background(), &tfprotov6.ValidateResourceConfigRequest{
		TypeName: h.name, Config: h.dynamic(h.objType, config),
		ClientCapabilities: &tfprotov6.ValidateResourceConfigClientCapabilities{WriteOnlyAttributesAllowed: true},
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return resp.Diagnostics
}

// proposed merges configuration and prior state like Terraform core: computed
// attributes left out of the configuration keep their old value.
func (h *protocolHarness) proposed(prior *resourceState, config attrMap) attrMap {
	out := attrMap{}
	for _, a := range h.schema.Block.Attributes {
		v, set := config[a.Name]
		switch {
		case a.WriteOnly:
			out[a.Name] = tftypes.NewValue(a.Type, nil)
		case set && !v.IsNull():
			out[a.Name] = v
		case a.Computed && prior != nil:
			out[a.Name] = prior.attrs[a.Name]
		case a.Computed:
			out[a.Name] = tftypes.NewValue(a.Type, tftypes.UnknownValue)
		}
	}
	return out
}

func (h *protocolHarness) plan(prior *resourceState, config attrMap) (*tfprotov6.PlanResourceChangeResponse, attrMap) {
	h.t.Helper()
	var private []byte
	if prior != nil {
		private = prior.private
	}
	resp, err := h.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName: h.name, PriorState: h.state(prior), PriorPrivate: private,
		ProposedNewState: h.dynamic(h.objType, h.proposed(prior, config)), Config: h.dynamic(h.objType, config),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.must("plan", resp.Diagnostics)
	return resp, h.decode(resp.PlannedState)
}

func (h *protocolHarness) tryApply(prior *resourceState, config attrMap) (*resourceState, []*tfprotov6.Diagnostic) {
	h.t.Helper()
	planned, want := h.plan(prior, config)
	resp, err := h.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: h.name, PriorState: h.state(prior), PlannedState: planned.PlannedState,
		Config: h.dynamic(h.objType, config), PlannedPrivate: planned.PlannedPrivate,
	})
	if err != nil {
		h.t.Fatal(err)
	}
	attrs := h.decode(resp.NewState)
	if attrs == nil {
		return nil, resp.Diagnostics
	}
	for name, v := range want {
		if problems(resp.Diagnostics, tfprotov6.DiagnosticSeverityError) == "" && v.IsFullyKnown() && !v.Equal(attrs[name]) {
			h.t.Errorf("inconsistent result after apply: %s planned %s, got %s", name, v, attrs[name])
		}
		if !attrs[name].IsFullyKnown() {
			h.t.Errorf("%s is still unknown after apply", name)
		}
	}
	return &resourceState{attrs: attrs, private: resp.Private}, resp.Diagnostics
}

func (h *protocolHarness) apply(prior *resourceState, config attrMap) *resourceState {
	h.t.Helper()
	s, diags := h.tryApply(prior, config)
	h.must("apply", diags)
	return s
}

func (h *protocolHarness) destroy(s *resourceState) {
	h.t.Helper()
	resp, err := h.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: h.name, PriorState: h.state(s), PlannedState: h.absent(), Config: h.absent(), PlannedPrivate: s.private,
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.must("destroy", resp.Diagnostics)
}

func (h *protocolHarness) read(s *resourceState) *resourceState {
	h.t.Helper()
	resp, err := h.server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{
		TypeName: h.name, CurrentState: h.state(s), Private: s.private,
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.must("read", resp.Diagnostics)
	attrs := h.decode(resp.NewState)
	if attrs == nil {
		return nil
	}
	return &resourceState{attrs: attrs, private: resp.Private}
}

func (h *protocolHarness) importID(id string) *resourceState {
	h.t.Helper()
	resp, err := h.server.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{TypeName: h.name, ID: id})
	if err != nil {
		h.t.Fatal(err)
	}
	h.must("import", resp.Diagnostics)
	got := resp.ImportedResources[0]
	return h.read(&resourceState{attrs: h.decode(got.State), private: got.Private})
}

func (h *protocolHarness) changes(prior *resourceState, config attrMap) []string {
	h.t.Helper()
	resp, planned := h.plan(prior, config)
	var out []string
	settable := map[string]bool{}
	for _, a := range h.schema.Block.Attributes {
		settable[a.Name] = a.Optional || a.Required
	}
	for name, v := range planned {
		if settable[name] && !v.Equal(prior.attrs[name]) {
			out = append(out, fmt.Sprintf("%s: %s -> %s", name, prior.attrs[name], v))
		}
	}
	for _, p := range resp.RequiresReplace {
		out = append(out, "replace because of "+p.String())
	}
	return out
}

var oneOfRe = regexp.MustCompile(`\[([^\]]+)\]`)

// sampleValue finds the skip-th value the attribute's own validators accept.
func (h *protocolHarness) sampleValue(a *tfprotov6.SchemaAttribute, skip int) (tftypes.Value, bool) {
	h.t.Helper()
	for _, v := range h.candidates(a) {
		var rejected bool
		for _, d := range h.validate(attrMap{a.Name: v}) {
			aboutThis := d.Attribute != nil && strings.Contains(d.Attribute.String(), `"`+a.Name+`"`)
			rejected = rejected || (aboutThis && d.Severity == tfprotov6.DiagnosticSeverityError)
		}
		if rejected {
			continue
		}
		if skip == 0 {
			return v, true
		}
		skip--
	}
	return tftypes.Value{}, false
}

func (h *protocolHarness) candidates(a *tfprotov6.SchemaAttribute) []tftypes.Value {
	switch {
	case a.Type.Is(tftypes.Bool):
		return []tftypes.Value{tftypes.NewValue(a.Type, true), tftypes.NewValue(a.Type, false)}
	case a.Type.Is(tftypes.Number):
		return []tftypes.Value{tftypes.NewValue(a.Type, 11), tftypes.NewValue(a.Type, 12)}
	case a.Type.Is(tftypes.String):
		words := []string{"value1", "value2", "11", "12", "10.0.0.1", "10.0.0.2", "10.1.0.0/24", "10.2.0.0/24",
			"02:00:00:00:00:01", "02:00:00:00:00:02", "11s", "12s", "11:00:00", "12:00:00", "*AA", "*AB"}
		for _, d := range h.validate(attrMap{a.Name: str("\x00")}) {
			for _, m := range oneOfRe.FindAllStringSubmatch(d.Detail, -1) {
				words = append(words, strings.Fields(m[1])...)
			}
		}
		out := make([]tftypes.Value, len(words))
		for i, w := range words {
			out[i] = str(w)
		}
		return out
	}
	elem := a.Type
	if !elem.Is(tftypes.Set{}) && !elem.Is(tftypes.List{}) {
		return nil
	}
	return []tftypes.Value{
		tftypes.NewValue(elem, []tftypes.Value{str("read")}),
		tftypes.NewValue(elem, []tftypes.Value{str("read"), str("write")}),
	}
}

func with(base, extra attrMap) attrMap {
	out := maps.Clone(base)
	maps.Copy(out, extra)
	return out
}
