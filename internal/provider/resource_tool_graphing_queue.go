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
	_ resource.Resource                = &ToolGraphingQueueResource{}
	_ resource.ResourceWithImportState = &ToolGraphingQueueResource{}
)

type ToolGraphingQueueResource struct {
	reg *client.Registry
}

type ToolGraphingQueueModel struct {
	StoreOnDisk  types.Bool   `tfsdk:"store_on_disk"`
	SimpleQueue  types.String `tfsdk:"simple_queue"`
	Comment      types.String `tfsdk:"comment"`
	AllowTarget  types.Bool   `tfsdk:"allow_target"`
	AllowAddress types.String `tfsdk:"allow_address"`
	ID           types.String `tfsdk:"id"`
	Disabled     types.Bool   `tfsdk:"disabled"`
	Router       types.String `tfsdk:"router"`
}

func NewToolGraphingQueueResource() resource.Resource { return &ToolGraphingQueueResource{} }

func (r *ToolGraphingQueueResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tool_graphing_queue"
}

func (r *ToolGraphingQueueResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *ToolGraphingQueueResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/tool/graphing/queue` menu. Only one rule per queue and allowed address is possible.",
		Attributes: map[string]schema.Attribute{
			"store_on_disk": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `store-on-disk`.",
			},
			"simple_queue": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `simple-queue`.",
			},
			"comment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Free-form comment.",
			},
			"allow_target": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `allow-target`.",
			},
			"allow_address": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `allow-address`.",
			},
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the entry is disabled.",
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *ToolGraphingQueueResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ToolGraphingQueueModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.StoreOnDisk.IsNull() || plan.StoreOnDisk.IsUnknown()) {
		body["store-on-disk"] = client.FormatBool(plan.StoreOnDisk.ValueBool())
	}
	if !(plan.SimpleQueue.IsNull() || plan.SimpleQueue.IsUnknown()) {
		body["simple-queue"] = plan.SimpleQueue.ValueString()
	}
	if !(plan.Comment.IsNull() || plan.Comment.IsUnknown()) {
		body["comment"] = plan.Comment.ValueString()
	}
	if !(plan.AllowTarget.IsNull() || plan.AllowTarget.IsUnknown()) {
		body["allow-target"] = client.FormatBool(plan.AllowTarget.ValueBool())
	}
	if !(plan.AllowAddress.IsNull() || plan.AllowAddress.IsUnknown()) {
		body["allow-address"] = plan.AllowAddress.ValueString()
	}
	if !(plan.Disabled.IsNull() || plan.Disabled.IsUnknown()) {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	obj, err := c.Add(ctx, "/tool/graphing/queue", body)
	if err != nil {
		resp.Diagnostics.AddError("Create /tool/graphing/queue failed", err.Error())
		return
	}
	toolGraphingQueueApply(ctx, obj, &plan)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ToolGraphingQueueResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ToolGraphingQueueModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/tool/graphing/queue", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /tool/graphing/queue failed", err.Error())
		return
	}
	toolGraphingQueueApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ToolGraphingQueueResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ToolGraphingQueueModel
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
	if !plan.StoreOnDisk.Equal(state.StoreOnDisk) && !plan.StoreOnDisk.IsUnknown() {
		body["store-on-disk"] = client.FormatBool(plan.StoreOnDisk.ValueBool())
	}
	if !plan.SimpleQueue.Equal(state.SimpleQueue) && !plan.SimpleQueue.IsUnknown() {
		body["simple-queue"] = plan.SimpleQueue.ValueString()
	}
	if !plan.Comment.Equal(state.Comment) && !plan.Comment.IsUnknown() {
		body["comment"] = plan.Comment.ValueString()
	}
	if !plan.AllowTarget.Equal(state.AllowTarget) && !plan.AllowTarget.IsUnknown() {
		body["allow-target"] = client.FormatBool(plan.AllowTarget.ValueBool())
	}
	if !plan.AllowAddress.Equal(state.AllowAddress) && !plan.AllowAddress.IsUnknown() {
		body["allow-address"] = plan.AllowAddress.ValueString()
	}
	if !plan.Disabled.Equal(state.Disabled) && !plan.Disabled.IsUnknown() {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if len(body) > 0 {
		obj, err := c.Set(ctx, "/tool/graphing/queue", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /tool/graphing/queue failed", err.Error())
			return
		}
		toolGraphingQueueApply(ctx, obj, &plan)
	} else {
		plan.ID = state.ID
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ToolGraphingQueueResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ToolGraphingQueueModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	if err := c.Remove(ctx, "/tool/graphing/queue", state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete /tool/graphing/queue failed", err.Error())
	}
}

func (r *ToolGraphingQueueResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
	rows, err := toolGraphingQueueLookupByNaturalKey(ctx, c, id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /tool/graphing/queue matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

// toolGraphingQueueLookupByNaturalKey searches for a record whose natural
// keys match id. The strategy: try every key declared in the schema overlay's
// natural_keys list (or fall back to "name") with equality matching.
func toolGraphingQueueLookupByNaturalKey(ctx context.Context, c *client.Client, id string) ([]client.Object, error) {
	return lookupByNaturalKey(ctx, c, "/tool/graphing/queue", id)
}

func toolGraphingQueueApply(ctx context.Context, obj client.Object, m *ToolGraphingQueueModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if b, err := client.ParseBool(obj["store-on-disk"]); err == nil {
		m.StoreOnDisk = types.BoolValue(b)
	}
	if v := obj["simple-queue"]; v != "" {
		m.SimpleQueue = types.StringValue(v)
	}
	if v := obj["comment"]; v != "" {
		m.Comment = types.StringValue(v)
	}
	if b, err := client.ParseBool(obj["allow-target"]); err == nil {
		m.AllowTarget = types.BoolValue(b)
	}
	if v := obj["allow-address"]; v != "" {
		m.AllowAddress = types.StringValue(v)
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
}
