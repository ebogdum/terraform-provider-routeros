package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

var (
	_ resource.Resource                = &InterfaceBridgeVLANResource{}
	_ resource.ResourceWithImportState = &InterfaceBridgeVLANResource{}
)

type InterfaceBridgeVLANResource struct {
	reg *client.Registry
}

type InterfaceBridgeVLANModel struct {
	ID              types.String `tfsdk:"id"`
	Bridge          types.String `tfsdk:"bridge"`
	Comment         types.String `tfsdk:"comment"`
	CurrentTagged   csvSetValue  `tfsdk:"current_tagged"`
	CurrentUntagged csvSetValue  `tfsdk:"current_untagged"`
	Disabled        types.Bool   `tfsdk:"disabled"`
	Dynamic         types.Bool   `tfsdk:"dynamic"`
	MvrpAttributes  types.String `tfsdk:"mvrp_attributes"`
	MvrpForbidden   csvSetValue  `tfsdk:"mvrp_forbidden"`
	Tagged          csvSetValue  `tfsdk:"tagged"`
	Untagged        csvSetValue  `tfsdk:"untagged"`
	VLANIds         csvSetValue  `tfsdk:"vlan_ids"`
	Router          types.String `tfsdk:"router"`
}

func NewInterfaceBridgeVLANResource() resource.Resource { return &InterfaceBridgeVLANResource{} }

func (r *InterfaceBridgeVLANResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_interface_bridge_vlan"
}

func (r *InterfaceBridgeVLANResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *InterfaceBridgeVLANResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/interface/bridge/vlan` menu.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"bridge": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `bridge`.",
			},
			"comment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Free-form comment.",
			},
			"current_tagged": schema.StringAttribute{
				CustomType:  csvSetType{},
				Computed:    true,
				Description: "RouterOS `current-tagged`.",
			},
			"current_untagged": schema.StringAttribute{
				CustomType:  csvSetType{},
				Computed:    true,
				Description: "RouterOS `current-untagged`.",
			},
			"disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the entry is disabled.",
			},
			"dynamic": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `dynamic`.",
			},
			"mvrp_attributes": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `mvrp-attributes`.",
			},
			"mvrp_forbidden": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `mvrp-forbidden`.",
			},
			"tagged": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `tagged`.",
			},
			"untagged": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `untagged`.",
			},
			"vlan_ids": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `vlan-ids`.",
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *InterfaceBridgeVLANResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan InterfaceBridgeVLANModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.Bridge.IsNull() || plan.Bridge.IsUnknown()) {
		body["bridge"] = plan.Bridge.ValueString()
	}
	if !(plan.Comment.IsNull() || plan.Comment.IsUnknown()) {
		body["comment"] = plan.Comment.ValueString()
	}
	if !(plan.Disabled.IsNull() || plan.Disabled.IsUnknown()) {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !(plan.MvrpForbidden.IsNull() || plan.MvrpForbidden.IsUnknown()) {
		body["mvrp-forbidden"] = plan.MvrpForbidden.ValueString()
	}
	if !(plan.Tagged.IsNull() || plan.Tagged.IsUnknown()) {
		body["tagged"] = plan.Tagged.ValueString()
	}
	if !(plan.Untagged.IsNull() || plan.Untagged.IsUnknown()) {
		body["untagged"] = plan.Untagged.ValueString()
	}
	if !(plan.VLANIds.IsNull() || plan.VLANIds.IsUnknown()) {
		body["vlan-ids"] = plan.VLANIds.ValueString()
	}
	obj, err := c.Add(ctx, "/interface/bridge/vlan", body)
	if err != nil {
		resp.Diagnostics.AddError("Create /interface/bridge/vlan failed", err.Error())
		return
	}
	interfaceBridgeVLANApply(ctx, obj, &plan)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *InterfaceBridgeVLANResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state InterfaceBridgeVLANModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/interface/bridge/vlan", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /interface/bridge/vlan failed", err.Error())
		return
	}
	interfaceBridgeVLANApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *InterfaceBridgeVLANResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state InterfaceBridgeVLANModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !plan.Bridge.Equal(state.Bridge) && !plan.Bridge.IsUnknown() {
		body["bridge"] = plan.Bridge.ValueString()
	}
	if !plan.Comment.Equal(state.Comment) && !plan.Comment.IsUnknown() {
		body["comment"] = plan.Comment.ValueString()
	}
	if !plan.Disabled.Equal(state.Disabled) && !plan.Disabled.IsUnknown() {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !plan.MvrpForbidden.Equal(state.MvrpForbidden) && !plan.MvrpForbidden.IsUnknown() {
		body["mvrp-forbidden"] = plan.MvrpForbidden.ValueString()
	}
	if !plan.Tagged.Equal(state.Tagged) && !plan.Tagged.IsUnknown() {
		body["tagged"] = plan.Tagged.ValueString()
	}
	if !plan.Untagged.Equal(state.Untagged) && !plan.Untagged.IsUnknown() {
		body["untagged"] = plan.Untagged.ValueString()
	}
	if !plan.VLANIds.Equal(state.VLANIds) && !plan.VLANIds.IsUnknown() {
		body["vlan-ids"] = plan.VLANIds.ValueString()
	}
	if len(body) > 0 {
		obj, err := c.Set(ctx, "/interface/bridge/vlan", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /interface/bridge/vlan failed", err.Error())
			return
		}
		interfaceBridgeVLANApply(ctx, obj, &plan)
	} else {
		plan.ID = state.ID
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *InterfaceBridgeVLANResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state InterfaceBridgeVLANModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	if err := c.Remove(ctx, "/interface/bridge/vlan", state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete /interface/bridge/vlan failed", err.Error())
	}
}

func (r *InterfaceBridgeVLANResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import formats accepted:
	//   *<id>                            -> bare RouterOS .id on the default router
	//   <router>/*<id>                   -> .id on the named router
	//   <router>/<naturalkey>            -> resolved via List + filter
	//   <naturalkey>                     -> resolved on the default router
	routerName, id := parseImportID(r.reg, req.ID)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("router"), types.StringValue(routerName))...)
	if strings.HasPrefix(id, "*") {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		return
	}
	c := pickClient(r.reg, types.StringValue(routerName), &resp.Diagnostics)
	if c == nil {
		return
	}
	rows, err := interfaceBridgeVLANLookupByNaturalKey(ctx, c, id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /interface/bridge/vlan matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

// interfaceBridgeVLANLookupByNaturalKey searches for a record whose natural
// keys match id. The strategy: try every key declared in the schema overlay's
// natural_keys list (or fall back to "name") with equality matching.
func interfaceBridgeVLANLookupByNaturalKey(ctx context.Context, c *client.Client, id string) ([]client.Object, error) {
	return lookupByNaturalKey(ctx, c, "/interface/bridge/vlan", id)
}

func interfaceBridgeVLANApply(ctx context.Context, obj client.Object, m *InterfaceBridgeVLANModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if v, ok := obj["bridge"]; ok {
		if v != "" {
			m.Bridge = types.StringValue(v)
		} else {
			m.Bridge = types.StringNull()
		}
	}
	if v, ok := obj["comment"]; ok {
		if v != "" {
			m.Comment = types.StringValue(v)
		} else {
			m.Comment = types.StringNull()
		}
	}
	if v, ok := obj["current-tagged"]; ok {
		if v != "" {
			m.CurrentTagged = newCSVSetValue(v)
		} else {
			m.CurrentTagged = newCSVSetNull()
		}
	}
	if v, ok := obj["current-untagged"]; ok {
		if v != "" {
			m.CurrentUntagged = newCSVSetValue(v)
		} else {
			m.CurrentUntagged = newCSVSetNull()
		}
	}
	if v, ok := obj["disabled"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Disabled = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Disabled = types.BoolValue(true)
		} else {
			m.Disabled = types.BoolNull()
		}
	}
	if v, ok := obj["dynamic"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Dynamic = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Dynamic = types.BoolValue(true)
		} else {
			m.Dynamic = types.BoolNull()
		}
	}
	if v, ok := obj["mvrp-attributes"]; ok {
		if v != "" {
			m.MvrpAttributes = types.StringValue(v)
		} else {
			m.MvrpAttributes = types.StringNull()
		}
	}
	if v, ok := obj["mvrp-forbidden"]; ok {
		if v != "" {
			m.MvrpForbidden = newCSVSetValue(v)
		} else {
			m.MvrpForbidden = newCSVSetNull()
		}
	}
	if v, ok := obj["tagged"]; ok {
		if v != "" {
			m.Tagged = newCSVSetValue(v)
		} else {
			m.Tagged = newCSVSetNull()
		}
	}
	if v, ok := obj["untagged"]; ok {
		if v != "" {
			m.Untagged = newCSVSetValue(v)
		} else {
			m.Untagged = newCSVSetNull()
		}
	}
	if v, ok := obj["vlan-ids"]; ok {
		if v != "" {
			m.VLANIds = newCSVSetValue(v)
		} else {
			m.VLANIds = newCSVSetNull()
		}
	}
}
