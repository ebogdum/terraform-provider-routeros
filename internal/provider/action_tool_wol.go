package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
	"github.com/ebogdum/terraform-provider-routeros/internal/schemautil"
)

var (
	_ resource.Resource = &ToolWolResource{}
)

type ToolWolResource struct {
	reg *client.Registry
}

type ToolWolModel struct {
	ID       types.String `tfsdk:"id"`
	Trigger  types.String `tfsdk:"trigger"`
	TargetID types.String `tfsdk:"target_id"`
	Params   types.Map    `tfsdk:"params"`
	MAC      macValue     `tfsdk:"mac"`
	Router   types.String `tfsdk:"router"`
	Output   types.List   `tfsdk:"output"`
}

func NewToolWolResource() resource.Resource { return &ToolWolResource{} }

func (r *ToolWolResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tool_wol"
}

func (r *ToolWolResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *ToolWolResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Runs the RouterOS `/tool/wol` command. Change `trigger` to run it again.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Random identifier of this run.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"trigger": schema.StringAttribute{
				Optional:      true,
				Description:   "Change it to run the command again.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"target_id": schema.StringAttribute{
				Optional:      true,
				Description:   "RouterOS `.id` of the row the command works on. Commands that work on one row need it.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"params": schema.MapAttribute{
				Sensitive:     true,
				Optional:      true,
				ElementType:   types.StringType,
				PlanModifiers: []planmodifier.Map{mapplanmodifier.RequiresReplace()},
				Description:   "Parameters of the command, sent to RouterOS as they are. Keys with dots are allowed. Example: { ca = \"my-ca\", name = \"new-cert\" }.",
			},
			"mac": schema.StringAttribute{
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				CustomType:    macType{}, Required: true,
				Description: "MAC address of the host to wake.",
				Validators:  []validator.String{schemautil.IsMAC()},
			},
			"router": schema.StringAttribute{Optional: true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
			"output": schema.ListAttribute{
				Sensitive:   true,
				Computed:    true,
				ElementType: types.MapType{ElemType: types.StringType},
				Description: "Rows the command returned.",
			},
		},
	}
}

func (r *ToolWolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ToolWolModel
	if d := req.Plan.Get(ctx, &plan); d.HasError() {
		resp.Diagnostics.Append(d...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !plan.TargetID.IsNull() && !plan.TargetID.IsUnknown() && plan.TargetID.ValueString() != "" {
		body[".id"] = plan.TargetID.ValueString()
	}
	if !plan.Params.IsNull() && !plan.Params.IsUnknown() {
		extra := map[string]types.String{}
		if d := plan.Params.ElementsAs(ctx, &extra, false); d.HasError() {
			resp.Diagnostics.Append(d...)
			return
		}
		for k, v := range extra {
			if !v.IsNull() && !v.IsUnknown() {
				body[k] = v.ValueString()
			}
		}
	}
	if !(plan.MAC.IsNull() || plan.MAC.IsUnknown()) {
		body["mac"] = plan.MAC.ValueString()
	}
	rows, err := c.Exec(ctx, "/tool/wol", "", body)
	if err != nil {
		resp.Diagnostics.AddError("Run /tool/wol failed", err.Error())
		return
	}

	runID, err := newRunID()
	if err != nil {
		resp.Diagnostics.AddError("Run id failed", err.Error())
		return
	}
	plan.ID = types.StringValue(runID)
	plan.Output = actionRowsToList(ctx, rows)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ToolWolResource) Read(_ context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {}
func (r *ToolWolResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
}
func (r *ToolWolResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}
