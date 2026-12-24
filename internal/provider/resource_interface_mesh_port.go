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
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
	"github.com/ebogdum/terraform-provider-routeros/internal/schemautil"
)

var (
	_ resource.Resource                = &InterfaceMeshPortResource{}
	_ resource.ResourceWithImportState = &InterfaceMeshPortResource{}
)

type InterfaceMeshPortResource struct {
	reg *client.Registry
}

type InterfaceMeshPortModel struct {
	ID            types.String `tfsdk:"id"`
	Comment       types.String `tfsdk:"comment"`
	Disabled      types.Bool   `tfsdk:"disabled"`
	DrAddress     types.String `tfsdk:"dr_address"`
	Dynamic       types.Bool   `tfsdk:"dynamic"`
	HelloInterval types.Int64  `tfsdk:"hello_interval"`
	Inactive      types.Bool   `tfsdk:"inactive"`
	Interface     types.String `tfsdk:"interface"`
	Mesh          types.String `tfsdk:"mesh"`
	PathCost      types.Int64  `tfsdk:"path_cost"`
	PortType      types.String `tfsdk:"port_type"`
	Router        types.String `tfsdk:"router"`
}

func NewInterfaceMeshPortResource() resource.Resource { return &InterfaceMeshPortResource{} }

func (r *InterfaceMeshPortResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_interface_mesh_port"
}

func (r *InterfaceMeshPortResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *InterfaceMeshPortResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/interface/mesh/port` menu. Needs an existing mesh interface.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"comment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Free-form comment.",
			},
			"disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the entry is disabled.",
			},
			"dr_address": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `dr-address`.",
			},
			"dynamic": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `dynamic`.",
			},
			"hello_interval": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `hello-interval`.",
			},
			"inactive": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `inactive`.",
			},
			"interface": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `interface`.",
			},
			"mesh": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `mesh`.",
			},
			"path_cost": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `path-cost`.",
			},
			"port_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `port-type`.",
				Validators:  []validator.String{schemautil.OneOfFold([]string{"WDS", "auto", "ethernet", "wireless"}...)},
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *InterfaceMeshPortResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan InterfaceMeshPortModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.Comment.IsNull() || plan.Comment.IsUnknown()) {
		body["comment"] = plan.Comment.ValueString()
	}
	if !(plan.Disabled.IsNull() || plan.Disabled.IsUnknown()) {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !(plan.HelloInterval.IsNull() || plan.HelloInterval.IsUnknown()) {
		body["hello-interval"] = client.FormatInt64(plan.HelloInterval.ValueInt64())
	}
	if !(plan.Interface.IsNull() || plan.Interface.IsUnknown()) {
		body["interface"] = plan.Interface.ValueString()
	}
	if !(plan.Mesh.IsNull() || plan.Mesh.IsUnknown()) {
		body["mesh"] = plan.Mesh.ValueString()
	}
	if !(plan.PathCost.IsNull() || plan.PathCost.IsUnknown()) {
		body["path-cost"] = client.FormatInt64(plan.PathCost.ValueInt64())
	}
	if !(plan.PortType.IsNull() || plan.PortType.IsUnknown()) {
		body["port-type"] = plan.PortType.ValueString()
	}
	obj, err := c.Add(ctx, "/interface/mesh/port", body)
	if err != nil {
		resp.Diagnostics.AddError("Create /interface/mesh/port failed", err.Error())
		return
	}
	interfaceMeshPortApply(ctx, obj, &plan)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *InterfaceMeshPortResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state InterfaceMeshPortModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/interface/mesh/port", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /interface/mesh/port failed", err.Error())
		return
	}
	interfaceMeshPortApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *InterfaceMeshPortResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state InterfaceMeshPortModel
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
	if !plan.Comment.Equal(state.Comment) && !plan.Comment.IsUnknown() {
		body["comment"] = plan.Comment.ValueString()
	}
	if !plan.Disabled.Equal(state.Disabled) && !plan.Disabled.IsUnknown() {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !plan.HelloInterval.Equal(state.HelloInterval) && !plan.HelloInterval.IsUnknown() {
		body["hello-interval"] = client.FormatInt64(plan.HelloInterval.ValueInt64())
	}
	if !plan.Interface.Equal(state.Interface) && !plan.Interface.IsUnknown() {
		body["interface"] = plan.Interface.ValueString()
	}
	if !plan.Mesh.Equal(state.Mesh) && !plan.Mesh.IsUnknown() {
		body["mesh"] = plan.Mesh.ValueString()
	}
	if !plan.PathCost.Equal(state.PathCost) && !plan.PathCost.IsUnknown() {
		body["path-cost"] = client.FormatInt64(plan.PathCost.ValueInt64())
	}
	if !plan.PortType.Equal(state.PortType) && !plan.PortType.IsUnknown() {
		body["port-type"] = plan.PortType.ValueString()
	}
	if len(body) > 0 {
		obj, err := c.Set(ctx, "/interface/mesh/port", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /interface/mesh/port failed", err.Error())
			return
		}
		interfaceMeshPortApply(ctx, obj, &plan)
	} else {
		plan.ID = state.ID
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *InterfaceMeshPortResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state InterfaceMeshPortModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	if err := c.Remove(ctx, "/interface/mesh/port", state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete /interface/mesh/port failed", err.Error())
	}
}

func (r *InterfaceMeshPortResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
	rows, err := interfaceMeshPortLookupByNaturalKey(ctx, c, id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /interface/mesh/port matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

// interfaceMeshPortLookupByNaturalKey searches for a record whose natural
// keys match id. The strategy: try every key declared in the schema overlay's
// natural_keys list (or fall back to "name") with equality matching.
func interfaceMeshPortLookupByNaturalKey(ctx context.Context, c *client.Client, id string) ([]client.Object, error) {
	return lookupByNaturalKey(ctx, c, "/interface/mesh/port", id)
}

func interfaceMeshPortApply(ctx context.Context, obj client.Object, m *InterfaceMeshPortModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if v, ok := obj["comment"]; ok {
		if v != "" {
			m.Comment = types.StringValue(v)
		} else {
			m.Comment = types.StringNull()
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
	if v, ok := obj["dr-address"]; ok {
		if v != "" {
			m.DrAddress = types.StringValue(v)
		} else {
			m.DrAddress = types.StringNull()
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
	if v, ok := obj["hello-interval"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.HelloInterval = types.Int64Value(n)
		} else {
			m.HelloInterval = types.Int64Null()
		}
	} else {
		m.HelloInterval = types.Int64Null()
	}
	if v, ok := obj["inactive"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Inactive = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Inactive = types.BoolValue(true)
		} else {
			m.Inactive = types.BoolNull()
		}
	}
	if v, ok := obj["interface"]; ok {
		if v != "" {
			m.Interface = types.StringValue(v)
		} else {
			m.Interface = types.StringNull()
		}
	}
	if v, ok := obj["mesh"]; ok {
		if v != "" {
			m.Mesh = types.StringValue(v)
		} else {
			m.Mesh = types.StringNull()
		}
	}
	if v, ok := obj["path-cost"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.PathCost = types.Int64Value(n)
		} else {
			m.PathCost = types.Int64Null()
		}
	} else {
		m.PathCost = types.Int64Null()
	}
	if v, ok := obj["port-type"]; ok {
		if v != "" {
			m.PortType = types.StringValue(v)
		} else {
			m.PortType = types.StringNull()
		}
	}
}
