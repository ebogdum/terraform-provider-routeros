package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// ModifyPlan keeps an update plan down to what will really change.
func (r *managedResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if m, ok := r.inner.(resource.ResourceWithModifyPlan); ok {
		m.ModifyPlan(ctx, req, resp)
	}
	if resp.Diagnostics.HasError() || req.State.Raw.IsNull() || resp.Plan.Raw.IsNull() {
		return
	}
	attrs := r.attributes(ctx)
	config := attributesOf(req.Config.Raw, &resp.Diagnostics)
	state := attributesOf(req.State.Raw, &resp.Diagnostics)
	plan := attributesOf(resp.Plan.Raw, &resp.Diagnostics)
	dropped := r.droppedAttributes(ctx, req, attrs, config, state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	changed := false
	for name, a := range attrs {
		plan[name] = plannedValue(ctx, a, config[name], state[name], plan[name])
		if dropped[name] {
			plan[name] = tftypes.NewValue(plan[name].Type(), nil)
		}
		if plan[name].IsKnown() && !plan[name].Equal(state[name]) {
			changed = true
		}
		if !plan[name].IsKnown() && !config[name].IsKnown() {
			changed = true
		}
	}
	if !changed {
		plan = state
	}
	resp.Plan.Raw = rebuild(resp.Plan.Raw, plan)
}

func plannedValue(ctx context.Context, a schema.Attribute, config, state, plan tftypes.Value) tftypes.Value {
	if config.IsNull() {
		if a.IsOptional() && a.IsComputed() && !plan.IsKnown() {
			return state
		}
		return plan
	}
	if config.IsKnown() && sameMeaning(ctx, a.GetType(), config, state) {
		return state
	}
	return plan
}

// sameMeaning reports whether two spellings denote one value, such as "a,b" and
// "b,a" in an unordered list.
func sameMeaning(ctx context.Context, t attr.Type, a, b tftypes.Value) bool {
	if a.Equal(b) || sameSwitch(a, b) {
		return true
	}
	if !hasValue(a) || !hasValue(b) {
		return false
	}
	av, aerr := t.ValueFromTerraform(ctx, a)
	bv, berr := t.ValueFromTerraform(ctx, b)
	if aerr != nil || berr != nil {
		return false
	}
	prior, ok := bv.(basetypes.StringValuableWithSemanticEquals)
	next, ok2 := av.(basetypes.StringValuable)
	if !ok || !ok2 {
		return false
	}
	same, diags := prior.StringSemanticEquals(ctx, next)
	return same && !diags.HasError()
}

// droppedAttributes finds attributes the last apply configured, that are gone
// from configuration now, and that RouterOS is able to clear.
func (r *managedResource) droppedAttributes(ctx context.Context, req resource.ModifyPlanRequest, attrs map[string]schema.Attribute, config, state map[string]tftypes.Value, diags *diag.Diagnostics) map[string]bool {
	before, _ := loadNames(ctx, req.Private, privateConfigured, diags)
	out := map[string]bool{}
	for name := range before {
		if a, ok := attrs[name]; !ok || !a.IsOptional() || !a.IsComputed() {
			continue
		}
		if config[name].IsNull() && hasValue(state[name]) && !isZeroValue(state[name]) {
			out[name] = true
		}
	}
	if len(out) == 0 || r.reg == nil || r.reg.Pending() || !strings.HasPrefix(stringAttribute(state, "id").ValueString(), "*") {
		return nil
	}
	c := pickClient(r.reg, stringAttribute(state, "router"), diags)
	if c == nil {
		return nil
	}
	menu := r.menuOf(ctx, req.State, diags)
	if menu == "" || diags.HasError() {
		return nil
	}
	unsettable := unsettableAttributes(ctx, c, menu)
	for name := range out {
		if name != "comment" && unsettable[name] == "" {
			delete(out, name)
		}
	}
	return out
}
