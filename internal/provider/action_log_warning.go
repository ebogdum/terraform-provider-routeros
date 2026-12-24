package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

var (
	_ resource.Resource = &LogWarningResource{}
)

type LogWarningResource struct {
	reg *client.Registry
}

type LogWarningModel struct {
	ID       types.String `tfsdk:"id"`
	Trigger  types.String `tfsdk:"trigger"`
	TargetID types.String `tfsdk:"target_id"`
	Params   types.Map    `tfsdk:"params"`
	Message  types.String `tfsdk:"message"`
	Router   types.String `tfsdk:"router"`
	Output   types.List   `tfsdk:"output"`
}

func NewLogWarningResource() resource.Resource { return &LogWarningResource{} }

func (r *LogWarningResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_log_warning"
}

func (r *LogWarningResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *LogWarningResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Runs the RouterOS `/log/warning` command. Change `trigger` to run it again.",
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
			"message": schema.StringAttribute{
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Required:      true,
				Description:   "Text to write to the log.",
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

func (r *LogWarningResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan LogWarningModel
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
	if !(plan.Message.IsNull() || plan.Message.IsUnknown()) {
		body["message"] = plan.Message.ValueString()
	}
	rows, err := c.Exec(ctx, "/log/warning", "", body)
	if err != nil {
		resp.Diagnostics.AddError("Run /log/warning failed", err.Error())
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

func (r *LogWarningResource) Read(_ context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {
}
func (r *LogWarningResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
}
func (r *LogWarningResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}
