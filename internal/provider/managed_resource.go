package provider

import (
	"context"
	"maps"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

// managedResource wraps every device-backed resource with the behaviour they
// all need: noticing properties removed on the device, planning only real
// changes, and clearing properties dropped from configuration.
type managedResource struct {
	inner resource.ResourceWithImportState
	reg   *client.Registry
}

var (
	_ resource.ResourceWithConfigure      = &managedResource{}
	_ resource.ResourceWithImportState    = &managedResource{}
	_ resource.ResourceWithModifyPlan     = &managedResource{}
	_ resource.ResourceWithValidateConfig = &managedResource{}
)

func manage(newInner func() resource.Resource) func() resource.Resource {
	return func() resource.Resource {
		inner := newInner()
		importable, ok := inner.(resource.ResourceWithImportState)
		if !ok {
			return inner
		}
		return &managedResource{inner: importable}
	}
}

func (r *managedResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	r.inner.Metadata(ctx, req, resp)
}

func (r *managedResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	r.inner.Schema(ctx, req, resp)
}

func (r *managedResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if reg, ok := req.ProviderData.(*client.Registry); ok {
		r.reg = reg
	}
	if c, ok := r.inner.(resource.ResourceWithConfigure); ok {
		c.Configure(ctx, req, resp)
	}
}

func (r *managedResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	checkAliases(r.typeName(ctx), attributesOf(req.Config.Raw, &resp.Diagnostics), &resp.Diagnostics)
	if v, ok := r.inner.(resource.ResourceWithValidateConfig); ok {
		v.ValidateConfig(ctx, req, resp)
	}
}

func (r *managedResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	r.inner.ImportState(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		return
	}
	state := attributesOf(resp.State.Raw, &resp.Diagnostics)
	dropEmptyRouter(state)
	resp.State.Raw = rebuild(resp.State.Raw, state)
}

func (r *managedResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	plan := attributesOf(req.Plan.Raw, &resp.Diagnostics)
	if checkRuleLockout(r.typeName(ctx), plan, &resp.Diagnostics); resp.Diagnostics.HasError() {
		return
	}
	r.inner.Create(ctx, req, resp)
	if resp.State.Raw.IsNull() {
		return
	}
	echoed := r.settle(ctx, req.Config, plan, &resp.State, &resp.Diagnostics)
	if echoed != nil {
		saveNames(ctx, resp.Private, privateEchoed, echoed, &resp.Diagnostics)
	}
	saveNames(ctx, resp.Private, privateConfigured, configuredNames(req.Config, &resp.Diagnostics), &resp.Diagnostics)
}

func (r *managedResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if warnPending(r.reg, &resp.Diagnostics) {
		return
	}
	prior := attributesOf(req.State.Raw, &resp.Diagnostics)
	fresh, found := r.readFresh(ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	echoedBefore, tracked := loadNames(ctx, req.Private, privateEchoed, &resp.Diagnostics)
	attrs := r.attributes(ctx)
	next := maps.Clone(fresh)
	for name, v := range fresh {
		if hasValue(v) {
			if sameSwitch(prior[name], v) {
				next[name] = prior[name]
			}
			continue
		}
		removed := echoedBefore[name] || (!tracked && v.IsKnown())
		if removed && !attrs[name].IsSensitive() && !isZeroValue(prior[name]) {
			next[name] = tftypes.NewValue(v.Type(), nil)
			continue
		}
		next[name] = prior[name]
	}
	dropEmptyRouter(next)
	resp.State.Raw = rebuild(req.State.Raw, next)
	echoed := presentNames(fresh)
	maps.Copy(echoed, echoedBefore)
	saveNames(ctx, resp.Private, privateEchoed, echoed, &resp.Diagnostics)
}

func (r *managedResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	plan := attributesOf(req.Plan.Raw, &resp.Diagnostics)
	state := attributesOf(req.State.Raw, &resp.Diagnostics)
	if checkRuleLockout(r.typeName(ctx), plan, &resp.Diagnostics); resp.Diagnostics.HasError() {
		return
	}
	cleared := r.clearDropped(ctx, req.State, plan, state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	for _, name := range cleared {
		state[name] = tftypes.NewValue(state[name].Type(), nil)
	}
	req.State.Raw = rebuild(req.State.Raw, state)
	r.inner.Update(ctx, req, resp)
	if resp.State.Raw.IsNull() {
		return
	}
	if resp.Diagnostics.HasError() {
		return
	}
	echoed := r.settle(ctx, req.Config, plan, &resp.State, &resp.Diagnostics)
	if echoed != nil {
		saveNames(ctx, resp.Private, privateEchoed, echoed, &resp.Diagnostics)
	}
	saveNames(ctx, resp.Private, privateConfigured, configuredNames(req.Config, &resp.Diagnostics), &resp.Diagnostics)
}

func (r *managedResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.inner.Delete(ctx, req, resp)
}

// readFresh reads the device into a state where everything but the identity is
// unknown, so what is still unknown afterwards is what the device left out.
func (r *managedResource) readFresh(ctx context.Context, from tfsdk.State, diags *diag.Diagnostics) (map[string]tftypes.Value, bool) {
	masked := attributesOf(from.Raw, diags)
	for name, v := range masked {
		if !isLocalAttribute(name) {
			masked[name] = tftypes.NewValue(v.Type(), tftypes.UnknownValue)
		}
	}
	state := tfsdk.State{Schema: from.Schema, Raw: rebuild(from.Raw, masked)}
	resp := &resource.ReadResponse{State: state}
	r.inner.Read(ctx, resource.ReadRequest{State: state}, resp)
	diags.Append(resp.Diagnostics...)
	if resp.Diagnostics.HasError() || resp.State.Raw.IsNull() {
		return nil, false
	}
	return attributesOf(resp.State.Raw, diags), true
}

// settle completes the state left by a write: values the plan promised are kept
// and everything the plan left open is filled from the device. It returns the
// attributes the device reported, or nil when it could not be read back.
func (r *managedResource) settle(ctx context.Context, config tfsdk.Config, plan map[string]tftypes.Value, state *tfsdk.State, diags *diag.Diagnostics) map[string]bool {
	configured := configuredNames(config, diags)
	result := attributesOf(state.Raw, diags)
	var readDiags diag.Diagnostics
	fresh, found := r.readFresh(ctx, *state, &readDiags)
	for name, v := range result {
		switch {
		case isLocalAttribute(name) && name != "id":
			continue
		case name != "id" && plan[name].IsKnown() && !configured[name]:
			result[name] = plan[name]
		case hasValue(v):
			if sameSwitch(plan[name], v) {
				result[name] = plan[name]
			}
		case found && !plan[name].IsKnown() && hasValue(fresh[name]):
			result[name] = fresh[name]
		case !v.IsKnown():
			result[name] = tftypes.NewValue(v.Type(), nil)
		}
	}
	state.Raw = rebuild(state.Raw, result)
	if !found {
		return nil
	}
	return presentNames(fresh)
}

func (r *managedResource) attributes(ctx context.Context) map[string]schema.Attribute {
	resp := &resource.SchemaResponse{}
	r.inner.Schema(ctx, resource.SchemaRequest{}, resp)
	return resp.Schema.Attributes
}

func (r *managedResource) typeName(ctx context.Context) string {
	resp := &resource.MetadataResponse{}
	r.inner.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "routeros"}, resp)
	return resp.TypeName
}

// menuOf reads the resource once and returns the menu it was read from.
func (r *managedResource) menuOf(ctx context.Context, state tfsdk.State, diags *diag.Diagnostics) string {
	var menu string
	r.readFresh(client.RecordMenu(ctx, &menu), state, diags)
	return menu
}

// clearDropped unsets on the device every property the plan turns into null.
func (r *managedResource) clearDropped(ctx context.Context, current tfsdk.State, plan, state map[string]tftypes.Value, diags *diag.Diagnostics) []string {
	var names []string
	for name, v := range plan {
		if v.IsNull() && hasValue(state[name]) && !isLocalAttribute(name) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return nil
	}
	c := pickClient(r.reg, stringAttribute(plan, "router"), diags)
	if c == nil {
		return nil
	}
	menu := r.menuOf(ctx, current, diags)
	if menu == "" || diags.HasError() {
		return nil
	}
	unsettable := unsettableAttributes(ctx, c, menu)
	names = slices.DeleteFunc(names, func(n string) bool { return unsettable[n] == "" })
	slices.SortFunc(names, protocolLast)
	wires := make([]string, len(names))
	for i, n := range names {
		wires[i] = unsettable[n]
	}
	if len(wires) == 0 {
		return nil
	}
	if err := c.Unset(ctx, menu, stringAttribute(state, "id").ValueString(), wires); err != nil {
		diags.AddError("Clearing removed attributes on "+menu+" failed", err.Error())
	}
	return names
}

// protocolLast orders names so that ports go before the protocol they need.
func protocolLast(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "protocol":
		return 1
	case b == "protocol":
		return -1
	case a < b:
		return -1
	}
	return 1
}
