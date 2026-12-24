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
	_ resource.Resource                = &InterfaceEthernetSwitchPortResource{}
	_ resource.ResourceWithImportState = &InterfaceEthernetSwitchPortResource{}
)

type InterfaceEthernetSwitchPortResource struct {
	reg *client.Registry
}

type InterfaceEthernetSwitchPortModel struct {
	VlanMode               types.String `tfsdk:"vlan_mode"`
	VlanHeader             types.String `tfsdk:"vlan_header"`
	StormRate              types.String `tfsdk:"storm_rate"`
	MirrorIngressTarget    types.String `tfsdk:"mirror_ingress_target"`
	MirrorIngress          types.Bool   `tfsdk:"mirror_ingress"`
	MirrorEgress           types.Bool   `tfsdk:"mirror_egress"`
	LimitUnknownUnicasts   types.Bool   `tfsdk:"limit_unknown_unicasts"`
	LimitUnknownMulticasts types.Bool   `tfsdk:"limit_unknown_multicasts"`
	LimitBroadcasts        types.Bool   `tfsdk:"limit_broadcasts"`
	L3HwOffloading         types.Bool   `tfsdk:"l3_hw_offloading"`
	IngressRate            types.String `tfsdk:"ingress_rate"`
	EgressRate             types.String `tfsdk:"egress_rate"`
	ID                     types.String `tfsdk:"id"`
	DefaultVlanID          types.String `tfsdk:"default_vlan_id"`
	Name                   types.String `tfsdk:"name"`
	Switch                 types.String `tfsdk:"switch"`
	Router                 types.String `tfsdk:"router"`
}

func NewInterfaceEthernetSwitchPortResource() resource.Resource {
	return &InterfaceEthernetSwitchPortResource{}
}

func (r *InterfaceEthernetSwitchPortResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_interface_ethernet_switch_port"
}

func (r *InterfaceEthernetSwitchPortResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *InterfaceEthernetSwitchPortResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/interface/ethernet/switch/port` menu.",
		Attributes: map[string]schema.Attribute{
			"vlan_mode": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `vlan-mode`.",
			},
			"vlan_header": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `vlan-header`.",
			},
			"storm_rate": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `storm-rate`.",
			},
			"mirror_ingress_target": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `mirror-ingress-target`.",
			},
			"mirror_ingress": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `mirror-ingress`.",
			},
			"mirror_egress": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `mirror-egress`.",
			},
			"limit_unknown_unicasts": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `limit-unknown-unicasts`.",
			},
			"limit_unknown_multicasts": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `limit-unknown-multicasts`.",
			},
			"limit_broadcasts": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `limit-broadcasts`.",
			},
			"l3_hw_offloading": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `l3-hw-offloading`.",
			},
			"ingress_rate": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `ingress-rate`.",
			},
			"egress_rate": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `egress-rate`.",
			},
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"default_vlan_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `default-vlan-id`. A number, or `auto`.",
			},
			"name": schema.StringAttribute{
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Optional:      true,
				Computed:      true,
				Description:   "RouterOS `name`.",
			},
			"switch": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `switch`.",
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *InterfaceEthernetSwitchPortResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan InterfaceEthernetSwitchPortModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.VlanMode.IsNull() || plan.VlanMode.IsUnknown()) {
		body["vlan-mode"] = plan.VlanMode.ValueString()
	}
	if !(plan.VlanHeader.IsNull() || plan.VlanHeader.IsUnknown()) {
		body["vlan-header"] = plan.VlanHeader.ValueString()
	}
	if !(plan.StormRate.IsNull() || plan.StormRate.IsUnknown()) {
		body["storm-rate"] = plan.StormRate.ValueString()
	}
	if !(plan.MirrorIngressTarget.IsNull() || plan.MirrorIngressTarget.IsUnknown()) {
		body["mirror-ingress-target"] = plan.MirrorIngressTarget.ValueString()
	}
	if !(plan.MirrorIngress.IsNull() || plan.MirrorIngress.IsUnknown()) {
		body["mirror-ingress"] = client.FormatBool(plan.MirrorIngress.ValueBool())
	}
	if !(plan.MirrorEgress.IsNull() || plan.MirrorEgress.IsUnknown()) {
		body["mirror-egress"] = client.FormatBool(plan.MirrorEgress.ValueBool())
	}
	if !(plan.LimitUnknownUnicasts.IsNull() || plan.LimitUnknownUnicasts.IsUnknown()) {
		body["limit-unknown-unicasts"] = client.FormatBool(plan.LimitUnknownUnicasts.ValueBool())
	}
	if !(plan.LimitUnknownMulticasts.IsNull() || plan.LimitUnknownMulticasts.IsUnknown()) {
		body["limit-unknown-multicasts"] = client.FormatBool(plan.LimitUnknownMulticasts.ValueBool())
	}
	if !(plan.LimitBroadcasts.IsNull() || plan.LimitBroadcasts.IsUnknown()) {
		body["limit-broadcasts"] = client.FormatBool(plan.LimitBroadcasts.ValueBool())
	}
	if !(plan.L3HwOffloading.IsNull() || plan.L3HwOffloading.IsUnknown()) {
		body["l3-hw-offloading"] = client.FormatBool(plan.L3HwOffloading.ValueBool())
	}
	if !(plan.IngressRate.IsNull() || plan.IngressRate.IsUnknown()) {
		body["ingress-rate"] = plan.IngressRate.ValueString()
	}
	if !(plan.EgressRate.IsNull() || plan.EgressRate.IsUnknown()) {
		body["egress-rate"] = plan.EgressRate.ValueString()
	}
	if !(plan.DefaultVlanID.IsNull() || plan.DefaultVlanID.IsUnknown()) {
		body["default-vlan-id"] = plan.DefaultVlanID.ValueString()
	}
	// name and switch identify the fixed row to adopt; the device rejects them
	// as write parameters, so they are used only to match, never written.
	rows, err := c.List(ctx, "/interface/ethernet/switch/port")
	if err != nil {
		resp.Diagnostics.AddError("Read /interface/ethernet/switch/port failed", err.Error())
		return
	}
	want := plan.Name.ValueString()
	var id string
	for _, row := range rows {
		if row["name"] == want || row["default-name"] == want {
			id = row[".id"]
			break
		}
	}
	if id == "" {
		resp.Diagnostics.AddError("Unknown /interface/ethernet/switch/port "+want, fmt.Sprintf("/interface/ethernet/switch/port is a fixed hardware row set; no row matches name %q. Import the interface instead of creating it.", want))
		return
	}
	obj, err := c.Set(ctx, "/interface/ethernet/switch/port", id, body)
	if err != nil {
		resp.Diagnostics.AddError("Adopt /interface/ethernet/switch/port failed", err.Error())
		return
	}
	interfaceEthernetSwitchPortApply(ctx, obj, &plan)
	plan.ID = types.StringValue(id)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *InterfaceEthernetSwitchPortResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state InterfaceEthernetSwitchPortModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/interface/ethernet/switch/port", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /interface/ethernet/switch/port failed", err.Error())
		return
	}
	interfaceEthernetSwitchPortApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *InterfaceEthernetSwitchPortResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state InterfaceEthernetSwitchPortModel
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
	if !plan.VlanMode.Equal(state.VlanMode) && !plan.VlanMode.IsUnknown() {
		body["vlan-mode"] = plan.VlanMode.ValueString()
	}
	if !plan.VlanHeader.Equal(state.VlanHeader) && !plan.VlanHeader.IsUnknown() {
		body["vlan-header"] = plan.VlanHeader.ValueString()
	}
	if !plan.StormRate.Equal(state.StormRate) && !plan.StormRate.IsUnknown() {
		body["storm-rate"] = plan.StormRate.ValueString()
	}
	if !plan.MirrorIngressTarget.Equal(state.MirrorIngressTarget) && !plan.MirrorIngressTarget.IsUnknown() {
		body["mirror-ingress-target"] = plan.MirrorIngressTarget.ValueString()
	}
	if !plan.MirrorIngress.Equal(state.MirrorIngress) && !plan.MirrorIngress.IsUnknown() {
		body["mirror-ingress"] = client.FormatBool(plan.MirrorIngress.ValueBool())
	}
	if !plan.MirrorEgress.Equal(state.MirrorEgress) && !plan.MirrorEgress.IsUnknown() {
		body["mirror-egress"] = client.FormatBool(plan.MirrorEgress.ValueBool())
	}
	if !plan.LimitUnknownUnicasts.Equal(state.LimitUnknownUnicasts) && !plan.LimitUnknownUnicasts.IsUnknown() {
		body["limit-unknown-unicasts"] = client.FormatBool(plan.LimitUnknownUnicasts.ValueBool())
	}
	if !plan.LimitUnknownMulticasts.Equal(state.LimitUnknownMulticasts) && !plan.LimitUnknownMulticasts.IsUnknown() {
		body["limit-unknown-multicasts"] = client.FormatBool(plan.LimitUnknownMulticasts.ValueBool())
	}
	if !plan.LimitBroadcasts.Equal(state.LimitBroadcasts) && !plan.LimitBroadcasts.IsUnknown() {
		body["limit-broadcasts"] = client.FormatBool(plan.LimitBroadcasts.ValueBool())
	}
	if !plan.L3HwOffloading.Equal(state.L3HwOffloading) && !plan.L3HwOffloading.IsUnknown() {
		body["l3-hw-offloading"] = client.FormatBool(plan.L3HwOffloading.ValueBool())
	}
	if !plan.IngressRate.Equal(state.IngressRate) && !plan.IngressRate.IsUnknown() {
		body["ingress-rate"] = plan.IngressRate.ValueString()
	}
	if !plan.EgressRate.Equal(state.EgressRate) && !plan.EgressRate.IsUnknown() {
		body["egress-rate"] = plan.EgressRate.ValueString()
	}
	if !plan.DefaultVlanID.Equal(state.DefaultVlanID) && !plan.DefaultVlanID.IsUnknown() {
		body["default-vlan-id"] = plan.DefaultVlanID.ValueString()
	}
	// name and switch are the row identifiers, not writable; never send them.
	var obj client.Object
	var err error
	if len(body) > 0 {
		obj, err = c.Set(ctx, "/interface/ethernet/switch/port", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /interface/ethernet/switch/port failed", err.Error())
			return
		}
	} else {
		obj, err = c.GetByID(ctx, "/interface/ethernet/switch/port", state.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Read /interface/ethernet/switch/port failed", err.Error())
			return
		}
	}
	interfaceEthernetSwitchPortApply(ctx, obj, &plan)
	plan.ID = state.ID
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *InterfaceEthernetSwitchPortResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Fixed hardware row: cannot be removed. Drop from state; the row keeps
	// its last-applied settings (adopt-only, like /ip/service).
	_ = ctx
	_ = req
	_ = resp
}

func (r *InterfaceEthernetSwitchPortResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
	rows, err := lookupByNaturalKey(ctx, c, "/interface/ethernet/switch/port", id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /interface/ethernet/switch/port matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

func interfaceEthernetSwitchPortApply(ctx context.Context, obj client.Object, m *InterfaceEthernetSwitchPortModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if v := obj["vlan-mode"]; v != "" {
		m.VlanMode = types.StringValue(v)
	}
	if v := obj["vlan-header"]; v != "" {
		m.VlanHeader = types.StringValue(v)
	}
	if v := obj["storm-rate"]; v != "" {
		m.StormRate = types.StringValue(v)
	}
	if v := obj["mirror-ingress-target"]; v != "" {
		m.MirrorIngressTarget = types.StringValue(v)
	}
	if b, err := client.ParseBool(obj["mirror-ingress"]); err == nil {
		m.MirrorIngress = types.BoolValue(b)
	}
	if b, err := client.ParseBool(obj["mirror-egress"]); err == nil {
		m.MirrorEgress = types.BoolValue(b)
	}
	if b, err := client.ParseBool(obj["limit-unknown-unicasts"]); err == nil {
		m.LimitUnknownUnicasts = types.BoolValue(b)
	}
	if b, err := client.ParseBool(obj["limit-unknown-multicasts"]); err == nil {
		m.LimitUnknownMulticasts = types.BoolValue(b)
	}
	if b, err := client.ParseBool(obj["limit-broadcasts"]); err == nil {
		m.LimitBroadcasts = types.BoolValue(b)
	}
	if b, err := client.ParseBool(obj["l3-hw-offloading"]); err == nil {
		m.L3HwOffloading = types.BoolValue(b)
	}
	if v := obj["ingress-rate"]; v != "" {
		m.IngressRate = types.StringValue(v)
	}
	if v := obj["egress-rate"]; v != "" {
		m.EgressRate = types.StringValue(v)
	}
	if v, ok := obj["default-vlan-id"]; ok {
		if v != "" {
			m.DefaultVlanID = types.StringValue(v)
		} else {
			m.DefaultVlanID = types.StringNull()
		}
	} else {
		m.DefaultVlanID = types.StringNull()
	}
	if v, ok := obj["name"]; ok && v != "" {
		m.Name = types.StringValue(v)
	} else {
		m.Name = types.StringNull()
	}
	if v, ok := obj["switch"]; ok && v != "" {
		m.Switch = types.StringValue(v)
	} else {
		m.Switch = types.StringNull()
	}
}
