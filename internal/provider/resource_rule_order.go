package provider

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework/diag"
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
	_ resource.ResourceWithConfigure   = &RuleOrderResource{}
	_ resource.ResourceWithImportState = &RuleOrderResource{}
)

var menuPathRe = regexp.MustCompile(`^(/[a-z0-9][a-z0-9-]*)+$`)

// RuleOrderResource owns the relative order of a list of rules in one menu.
type RuleOrderResource struct {
	reg *client.Registry
}

type RuleOrderModel struct {
	ID       types.String `tfsdk:"id"`
	Router   types.String `tfsdk:"router"`
	Menu     types.String `tfsdk:"menu"`
	Sequence types.List   `tfsdk:"sequence"`
}

func NewRuleOrderResource() resource.Resource { return &RuleOrderResource{} }

func (r *RuleOrderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rule_order"
}

func (r *RuleOrderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *RuleOrderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Keeps the listed rules of an ordered menu, such as a firewall chain, in the given order. " +
			"Rules that are not listed are left alone. Destroying it changes nothing on the router. " +
			"Do not also set `position` or `place_before` on the listed rules.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Identifier of this ordering.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
			"menu": schema.StringAttribute{
				Required:      true,
				Description:   "Menu that holds the rules, such as `/ip/firewall/filter`.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{schemautil.RegexMatch(menuPathRe, "must be a menu path such as /ip/firewall/filter")},
			},
			"sequence": schema.ListAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "Ids of the rules, first to last.",
			},
		},
	}
}

func (r *RuleOrderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan RuleOrderModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	r.arrange(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *RuleOrderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan RuleOrderModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	r.arrange(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *RuleOrderResource) arrange(ctx context.Context, plan *RuleOrderModel, diags *diag.Diagnostics) {
	if diags.HasError() {
		return
	}
	c := pickClient(r.reg, plan.Router, diags)
	if c == nil {
		return
	}
	var ids []string
	diags.Append(plan.Sequence.ElementsAs(ctx, &ids, false)...)
	if diags.HasError() {
		return
	}
	if err := c.ArrangeInOrder(ctx, plan.Menu.ValueString(), ids); err != nil {
		diags.AddError("Ordering "+plan.Menu.ValueString()+" failed", err.Error())
		return
	}
	plan.ID = types.StringValue(stateIDFor(plan.Menu.ValueString(), plan.Router))
}

func (r *RuleOrderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if warnPending(r.reg, &resp.Diagnostics) {
		return
	}
	var state RuleOrderModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	var ids []string
	imported := state.Sequence.IsNull()
	if !imported {
		resp.Diagnostics.Append(state.Sequence.ElementsAs(ctx, &ids, false)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	rows, err := c.List(ctx, state.Menu.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read "+state.Menu.ValueString()+" failed", err.Error())
		return
	}
	current := client.OrderIn(rows, ids)
	if imported {
		current = client.StaticIDs(rows)
	}
	list, diags := types.ListValueFrom(ctx, types.StringType, current)
	resp.Diagnostics.Append(diags...)
	state.Sequence = list
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *RuleOrderResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

func (r *RuleOrderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	router, menu := parseImportID(r.reg, req.ID)
	if !menuPathRe.MatchString(menu) {
		resp.Diagnostics.AddError("Unexpected import id", "use the menu path, such as /ip/firewall/filter, or <router>::<menu path>")
		return
	}
	name := types.StringNull()
	if router != "" {
		name = types.StringValue(router)
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("router"), name)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("menu"), menu)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), stateIDFor(menu, name))...)
}
