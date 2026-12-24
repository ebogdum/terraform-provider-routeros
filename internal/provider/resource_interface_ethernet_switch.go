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
	_ resource.Resource                = &InterfaceEthernetSwitchResource{}
	_ resource.ResourceWithImportState = &InterfaceEthernetSwitchResource{}
)

type InterfaceEthernetSwitchResource struct {
	reg *client.Registry
}

type InterfaceEthernetSwitchModel struct {
	RspanIngressVlanId types.String `tfsdk:"rspan_ingress_vlan_id"`
	RspanEgressVlanId  types.String `tfsdk:"rspan_egress_vlan_id"`
	Rspan              types.Bool   `tfsdk:"rspan"`
	QosHwOffloading    types.Bool   `tfsdk:"qos_hw_offloading"`
	ID                 types.String `tfsdk:"id"`
	SwitchAllPorts     types.String `tfsdk:"switch_all_ports"`
	Name               types.String `tfsdk:"name"`
	MirrorSource       types.String `tfsdk:"mirror_source"`
	MirrorTarget       types.String `tfsdk:"mirror_target"`
	CPUFlowControl     types.String `tfsdk:"cpu_flow_control"`
	Autorestart        types.String `tfsdk:"autorestart"`
	FasttrackHw        types.String `tfsdk:"fasttrack_hw"`
	IcmpReplyOnError   types.String `tfsdk:"icmp_reply_on_error"`
	IPV6Hw             types.String `tfsdk:"ipv6_hw"`
	L3HwOffloading     types.String `tfsdk:"l3_hw_offloading"`
	Router             types.String `tfsdk:"router"`
}

func NewInterfaceEthernetSwitchResource() resource.Resource {
	return &InterfaceEthernetSwitchResource{}
}

func (r *InterfaceEthernetSwitchResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_interface_ethernet_switch"
}

func (r *InterfaceEthernetSwitchResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *InterfaceEthernetSwitchResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/interface/ethernet/switch` menu. Needs a board with a switch chip. The properties differ between chips.",
		Attributes: map[string]schema.Attribute{
			"rspan_ingress_vlan_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `rspan-ingress-vlan-id`.",
			},
			"rspan_egress_vlan_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `rspan-egress-vlan-id`.",
			},
			"rspan": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `rspan`.",
			},
			"qos_hw_offloading": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `qos-hw-offloading`.",
			},
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"switch_all_ports": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `switch-all-ports`.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Switch name as reported by RouterOS, e.g. `switch1`.",
			},
			"mirror_source": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Port whose traffic is mirrored, or `none` (the default).",
			},
			"mirror_target": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Port that receives mirrored traffic, or `none` (the default).",
			},
			"cpu_flow_control": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the switch sends pause frames to the CPU port.",
			},
			"autorestart": schema.StringAttribute{
				Computed:    true,
				Description: "Automatically restarts the l3hw driver in case of an error. Otherwise, if an error occurs, \u00a0 l3-hw-offloading \u00a0 gets disabled, and the error code is displayed in the switch settings and \u00a0 #monitor . Autorestart does not work for system failures, such as OOM (Out Of Memory).",
			},
			"fasttrack_hw": schema.StringAttribute{
				Computed:    true,
				Description: "Enables or disables FastTrack HW Offloading. Keep it enabled unless HW TCAM memory reservation is required, e.g., for dynamic switch ACL rules creation. Not all switch chips support FastTrack HW Offloading (see \u00a0 hw-supports-fasttrack ).",
			},
			"icmp_reply_on_error": schema.StringAttribute{
				Computed:    true,
				Description: "Since the hardware cannot send ICMP messages, the packet must be redirected to the CPU to send an ICMP reply in case of an error (e.g., \"Time Exceeded\", \"Fragmentation required\", etc.). Enabling icmp-reply-on-error \u00a0 helps with network diagnostics but may open potential vulnerabilities for DDoS attacks. Disabling icmp-reply-on-error silently drops the packets on the hardware level in case of an error.",
			},
			"ipv6_hw": schema.StringAttribute{
				Computed:    true,
				Description: "Enables or disables IPv6 Hardware Offloading. Since IPv6 routes occupy a lot of HW memory, enable it only if IPv6 traffic speed is significant enough to benefit from hardware routing.",
			},
			"l3_hw_offloading": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Enables or disables Layer 3 Hardware Offloading on the switch chip. Not all switch chips support L3 hardware offloading.",
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *InterfaceEthernetSwitchResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan InterfaceEthernetSwitchModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.RspanIngressVlanId.IsNull() || plan.RspanIngressVlanId.IsUnknown()) {
		body["rspan-ingress-vlan-id"] = plan.RspanIngressVlanId.ValueString()
	}
	if !(plan.RspanEgressVlanId.IsNull() || plan.RspanEgressVlanId.IsUnknown()) {
		body["rspan-egress-vlan-id"] = plan.RspanEgressVlanId.ValueString()
	}
	if !(plan.Rspan.IsNull() || plan.Rspan.IsUnknown()) {
		body["rspan"] = client.FormatBool(plan.Rspan.ValueBool())
	}
	if !(plan.QosHwOffloading.IsNull() || plan.QosHwOffloading.IsUnknown()) {
		body["qos-hw-offloading"] = client.FormatBool(plan.QosHwOffloading.ValueBool())
	}
	if !(plan.Name.IsNull() || plan.Name.IsUnknown()) {
		body["name"] = plan.Name.ValueString()
	}
	if !(plan.MirrorSource.IsNull() || plan.MirrorSource.IsUnknown()) {
		body["mirror-source"] = plan.MirrorSource.ValueString()
	}
	if !(plan.MirrorTarget.IsNull() || plan.MirrorTarget.IsUnknown()) {
		body["mirror-target"] = plan.MirrorTarget.ValueString()
	}
	if !(plan.CPUFlowControl.IsNull() || plan.CPUFlowControl.IsUnknown()) {
		body["cpu-flow-control"] = plan.CPUFlowControl.ValueString()
	}
	if !(plan.L3HwOffloading.IsNull() || plan.L3HwOffloading.IsUnknown()) {
		body["l3-hw-offloading"] = plan.L3HwOffloading.ValueString()
	}
	if !(plan.SwitchAllPorts.IsNull() || plan.SwitchAllPorts.IsUnknown()) {
		body["switch-all-ports"] = plan.SwitchAllPorts.ValueString()
	}
	rows, err := c.List(ctx, "/interface/ethernet/switch")
	if err != nil {
		resp.Diagnostics.AddError("Read /interface/ethernet/switch failed", err.Error())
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
		resp.Diagnostics.AddError("Unknown /interface/ethernet/switch "+want, fmt.Sprintf("/interface/ethernet/switch is a fixed hardware row set; no row matches name %q. Import the interface instead of creating it.", want))
		return
	}
	obj, err := c.Set(ctx, "/interface/ethernet/switch", id, body)
	if err != nil {
		resp.Diagnostics.AddError("Adopt /interface/ethernet/switch failed", err.Error())
		return
	}
	interfaceEthernetSwitchApply(ctx, obj, &plan)
	plan.ID = types.StringValue(id)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *InterfaceEthernetSwitchResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state InterfaceEthernetSwitchModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/interface/ethernet/switch", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /interface/ethernet/switch failed", err.Error())
		return
	}
	interfaceEthernetSwitchApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *InterfaceEthernetSwitchResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state InterfaceEthernetSwitchModel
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
	if !plan.RspanIngressVlanId.Equal(state.RspanIngressVlanId) && !plan.RspanIngressVlanId.IsUnknown() {
		body["rspan-ingress-vlan-id"] = plan.RspanIngressVlanId.ValueString()
	}
	if !plan.RspanEgressVlanId.Equal(state.RspanEgressVlanId) && !plan.RspanEgressVlanId.IsUnknown() {
		body["rspan-egress-vlan-id"] = plan.RspanEgressVlanId.ValueString()
	}
	if !plan.Rspan.Equal(state.Rspan) && !plan.Rspan.IsUnknown() {
		body["rspan"] = client.FormatBool(plan.Rspan.ValueBool())
	}
	if !plan.QosHwOffloading.Equal(state.QosHwOffloading) && !plan.QosHwOffloading.IsUnknown() {
		body["qos-hw-offloading"] = client.FormatBool(plan.QosHwOffloading.ValueBool())
	}
	if !plan.Name.Equal(state.Name) && !plan.Name.IsUnknown() {
		body["name"] = plan.Name.ValueString()
	}
	if !plan.MirrorSource.Equal(state.MirrorSource) && !plan.MirrorSource.IsUnknown() {
		body["mirror-source"] = plan.MirrorSource.ValueString()
	}
	if !plan.MirrorTarget.Equal(state.MirrorTarget) && !plan.MirrorTarget.IsUnknown() {
		body["mirror-target"] = plan.MirrorTarget.ValueString()
	}
	if !plan.CPUFlowControl.Equal(state.CPUFlowControl) && !plan.CPUFlowControl.IsUnknown() {
		body["cpu-flow-control"] = plan.CPUFlowControl.ValueString()
	}
	if !plan.L3HwOffloading.Equal(state.L3HwOffloading) && !plan.L3HwOffloading.IsUnknown() {
		body["l3-hw-offloading"] = plan.L3HwOffloading.ValueString()
	}
	if !plan.SwitchAllPorts.Equal(state.SwitchAllPorts) && !plan.SwitchAllPorts.IsUnknown() {
		body["switch-all-ports"] = plan.SwitchAllPorts.ValueString()
	}
	if len(body) > 0 {
		obj, err := c.Set(ctx, "/interface/ethernet/switch", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /interface/ethernet/switch failed", err.Error())
			return
		}
		interfaceEthernetSwitchApply(ctx, obj, &plan)
	} else {
		plan.ID = state.ID
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *InterfaceEthernetSwitchResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Fixed hardware row: cannot be removed. Drop from state; the row keeps
	// its last-applied settings (adopt-only, like /ip/service).
	_ = ctx
	_ = req
	_ = resp
}

func (r *InterfaceEthernetSwitchResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
	rows, err := interfaceEthernetSwitchLookupByNaturalKey(ctx, c, id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /interface/ethernet/switch matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

// interfaceEthernetSwitchLookupByNaturalKey searches for a record whose natural
// keys match id. The strategy: try every key declared in the schema overlay's
// natural_keys list (or fall back to "name") with equality matching.
func interfaceEthernetSwitchLookupByNaturalKey(ctx context.Context, c *client.Client, id string) ([]client.Object, error) {
	return lookupByNaturalKey(ctx, c, "/interface/ethernet/switch", id)
}

func interfaceEthernetSwitchApply(ctx context.Context, obj client.Object, m *InterfaceEthernetSwitchModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if v := obj["rspan-ingress-vlan-id"]; v != "" {
		m.RspanIngressVlanId = types.StringValue(v)
	}
	if v := obj["rspan-egress-vlan-id"]; v != "" {
		m.RspanEgressVlanId = types.StringValue(v)
	}
	if b, err := client.ParseBool(obj["rspan"]); err == nil {
		m.Rspan = types.BoolValue(b)
	}
	if b, err := client.ParseBool(obj["qos-hw-offloading"]); err == nil {
		m.QosHwOffloading = types.BoolValue(b)
	}
	if v, ok := obj["switch-all-ports"]; ok && v != "" {
		m.SwitchAllPorts = types.StringValue(v)
	} else {
		m.SwitchAllPorts = types.StringNull()
	}
	if v, ok := obj["name"]; ok {
		if v != "" {
			m.Name = types.StringValue(v)
		} else {
			m.Name = types.StringNull()
		}
	}
	if v, ok := obj["mirror-source"]; ok {
		if v != "" {
			m.MirrorSource = types.StringValue(v)
		} else {
			m.MirrorSource = types.StringNull()
		}
	}
	if v, ok := obj["mirror-target"]; ok {
		if v != "" {
			m.MirrorTarget = types.StringValue(v)
		} else {
			m.MirrorTarget = types.StringNull()
		}
	}
	if v, ok := obj["cpu-flow-control"]; ok {
		if v != "" {
			m.CPUFlowControl = types.StringValue(v)
		} else {
			m.CPUFlowControl = types.StringNull()
		}
	}
	if v, ok := obj["autorestart"]; ok {
		if v != "" {
			m.Autorestart = types.StringValue(v)
		} else {
			m.Autorestart = types.StringNull()
		}
	}
	if v, ok := obj["fasttrack-hw"]; ok {
		if v != "" {
			m.FasttrackHw = types.StringValue(v)
		} else {
			m.FasttrackHw = types.StringNull()
		}
	}
	if v, ok := obj["icmp-reply-on-error"]; ok {
		if v != "" {
			m.IcmpReplyOnError = types.StringValue(v)
		} else {
			m.IcmpReplyOnError = types.StringNull()
		}
	}
	if v, ok := obj["ipv6-hw"]; ok {
		if v != "" {
			m.IPV6Hw = types.StringValue(v)
		} else {
			m.IPV6Hw = types.StringNull()
		}
	}
	if v, ok := obj["l3-hw-offloading"]; ok {
		if v != "" {
			m.L3HwOffloading = types.StringValue(v)
		} else {
			m.L3HwOffloading = types.StringNull()
		}
	}
}
