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
	_ resource.Resource                = &InterfaceEthernetSwitchRuleResource{}
	_ resource.ResourceWithImportState = &InterfaceEthernetSwitchRuleResource{}
)

type InterfaceEthernetSwitchRuleResource struct {
	reg *client.Registry
}

type InterfaceEthernetSwitchRuleModel struct {
	VlanPriority    types.String `tfsdk:"vlan_priority"`
	VlanId          types.String `tfsdk:"vlan_id"`
	VlanHeader      types.String `tfsdk:"vlan_header"`
	TrafficClass    types.String `tfsdk:"traffic_class"`
	Switch          types.String `tfsdk:"switch"`
	SrcPort         types.String `tfsdk:"src_port"`
	SrcMacAddress   types.String `tfsdk:"src_mac_address"`
	SrcAddress6     types.String `tfsdk:"src_address6"`
	SrcAddress      types.String `tfsdk:"src_address"`
	RedirectToCpu   types.Bool   `tfsdk:"redirect_to_cpu"`
	Rate            types.String `tfsdk:"rate"`
	Protocol        types.String `tfsdk:"protocol"`
	Ports           csvSetValue  `tfsdk:"ports"`
	NewVlanPriority types.String `tfsdk:"new_vlan_priority"`
	NewVlanId       types.String `tfsdk:"new_vlan_id"`
	NewQosProfile   types.String `tfsdk:"new_qos_profile"`
	NewDstPorts     csvSetValue  `tfsdk:"new_dst_ports"`
	Mirror          types.Bool   `tfsdk:"mirror"`
	MacProtocol     types.String `tfsdk:"mac_protocol"`
	KeepQosFields   types.Bool   `tfsdk:"keep_qos_fields"`
	FlowLabel       types.String `tfsdk:"flow_label"`
	DstPort         types.String `tfsdk:"dst_port"`
	DstMacAddress   types.String `tfsdk:"dst_mac_address"`
	DstAddress6     types.String `tfsdk:"dst_address6"`
	DstAddress      types.String `tfsdk:"dst_address"`
	Dscp            types.String `tfsdk:"dscp"`
	Disabled        types.Bool   `tfsdk:"disabled"`
	CopyToCpu       types.Bool   `tfsdk:"copy_to_cpu"`
	Comment         types.String `tfsdk:"comment"`
	ID              types.String `tfsdk:"id"`
	Router          types.String `tfsdk:"router"`
}

func NewInterfaceEthernetSwitchRuleResource() resource.Resource {
	return &InterfaceEthernetSwitchRuleResource{}
}

func (r *InterfaceEthernetSwitchRuleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_interface_ethernet_switch_rule"
}

func (r *InterfaceEthernetSwitchRuleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *InterfaceEthernetSwitchRuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/interface/ethernet/switch/rule` menu. Needs a board with a switch chip.",
		Attributes: map[string]schema.Attribute{
			"vlan_priority": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `vlan-priority`.",
			},
			"vlan_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `vlan-id`.",
			},
			"vlan_header": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `vlan-header`.",
			},
			"traffic_class": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `traffic-class`.",
			},
			"switch": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `switch`.",
			},
			"src_port": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `src-port`.",
			},
			"src_mac_address": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `src-mac-address`.",
			},
			"src_address6": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `src-address6`.",
			},
			"src_address": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `src-address`.",
			},
			"redirect_to_cpu": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `redirect-to-cpu`.",
			},
			"rate": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `rate`.",
			},
			"protocol": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `protocol`.",
			},
			"ports": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				CustomType:  csvSetType{},
				Description: "RouterOS `ports`.",
			},
			"new_vlan_priority": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `new-vlan-priority`.",
			},
			"new_vlan_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `new-vlan-id`.",
			},
			"new_qos_profile": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `new-qos-profile`.",
			},
			"new_dst_ports": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				CustomType:  csvSetType{},
				Description: "RouterOS `new-dst-ports`.",
			},
			"mirror": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `mirror`.",
			},
			"mac_protocol": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `mac-protocol`.",
			},
			"keep_qos_fields": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `keep-qos-fields`.",
			},
			"flow_label": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `flow-label`.",
			},
			"dst_port": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dst-port`.",
			},
			"dst_mac_address": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dst-mac-address`.",
			},
			"dst_address6": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dst-address6`.",
			},
			"dst_address": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dst-address`.",
			},
			"dscp": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dscp`.",
			},
			"disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the entry is disabled.",
			},
			"copy_to_cpu": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `copy-to-cpu`.",
			},
			"comment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Free-form comment.",
			},
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *InterfaceEthernetSwitchRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan InterfaceEthernetSwitchRuleModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.VlanPriority.IsNull() || plan.VlanPriority.IsUnknown()) {
		body["vlan-priority"] = plan.VlanPriority.ValueString()
	}
	if !(plan.VlanId.IsNull() || plan.VlanId.IsUnknown()) {
		body["vlan-id"] = plan.VlanId.ValueString()
	}
	if !(plan.VlanHeader.IsNull() || plan.VlanHeader.IsUnknown()) {
		body["vlan-header"] = plan.VlanHeader.ValueString()
	}
	if !(plan.TrafficClass.IsNull() || plan.TrafficClass.IsUnknown()) {
		body["traffic-class"] = plan.TrafficClass.ValueString()
	}
	if !(plan.Switch.IsNull() || plan.Switch.IsUnknown()) {
		body["switch"] = plan.Switch.ValueString()
	}
	if !(plan.SrcPort.IsNull() || plan.SrcPort.IsUnknown()) {
		body["src-port"] = plan.SrcPort.ValueString()
	}
	if !(plan.SrcMacAddress.IsNull() || plan.SrcMacAddress.IsUnknown()) {
		body["src-mac-address"] = plan.SrcMacAddress.ValueString()
	}
	if !(plan.SrcAddress6.IsNull() || plan.SrcAddress6.IsUnknown()) {
		body["src-address6"] = plan.SrcAddress6.ValueString()
	}
	if !(plan.SrcAddress.IsNull() || plan.SrcAddress.IsUnknown()) {
		body["src-address"] = plan.SrcAddress.ValueString()
	}
	if !(plan.RedirectToCpu.IsNull() || plan.RedirectToCpu.IsUnknown()) {
		body["redirect-to-cpu"] = client.FormatBool(plan.RedirectToCpu.ValueBool())
	}
	if !(plan.Rate.IsNull() || plan.Rate.IsUnknown()) {
		body["rate"] = plan.Rate.ValueString()
	}
	if !(plan.Protocol.IsNull() || plan.Protocol.IsUnknown()) {
		body["protocol"] = plan.Protocol.ValueString()
	}
	if !(plan.Ports.IsNull() || plan.Ports.IsUnknown()) {
		body["ports"] = plan.Ports.ValueString()
	}
	if !(plan.NewVlanPriority.IsNull() || plan.NewVlanPriority.IsUnknown()) {
		body["new-vlan-priority"] = plan.NewVlanPriority.ValueString()
	}
	if !(plan.NewVlanId.IsNull() || plan.NewVlanId.IsUnknown()) {
		body["new-vlan-id"] = plan.NewVlanId.ValueString()
	}
	if !(plan.NewQosProfile.IsNull() || plan.NewQosProfile.IsUnknown()) {
		body["new-qos-profile"] = plan.NewQosProfile.ValueString()
	}
	if !(plan.NewDstPorts.IsNull() || plan.NewDstPorts.IsUnknown()) {
		body["new-dst-ports"] = plan.NewDstPorts.ValueString()
	}
	if !(plan.Mirror.IsNull() || plan.Mirror.IsUnknown()) {
		body["mirror"] = client.FormatBool(plan.Mirror.ValueBool())
	}
	if !(plan.MacProtocol.IsNull() || plan.MacProtocol.IsUnknown()) {
		body["mac-protocol"] = plan.MacProtocol.ValueString()
	}
	if !(plan.KeepQosFields.IsNull() || plan.KeepQosFields.IsUnknown()) {
		body["keep-qos-fields"] = client.FormatBool(plan.KeepQosFields.ValueBool())
	}
	if !(plan.FlowLabel.IsNull() || plan.FlowLabel.IsUnknown()) {
		body["flow-label"] = plan.FlowLabel.ValueString()
	}
	if !(plan.DstPort.IsNull() || plan.DstPort.IsUnknown()) {
		body["dst-port"] = plan.DstPort.ValueString()
	}
	if !(plan.DstMacAddress.IsNull() || plan.DstMacAddress.IsUnknown()) {
		body["dst-mac-address"] = plan.DstMacAddress.ValueString()
	}
	if !(plan.DstAddress6.IsNull() || plan.DstAddress6.IsUnknown()) {
		body["dst-address6"] = plan.DstAddress6.ValueString()
	}
	if !(plan.DstAddress.IsNull() || plan.DstAddress.IsUnknown()) {
		body["dst-address"] = plan.DstAddress.ValueString()
	}
	if !(plan.Dscp.IsNull() || plan.Dscp.IsUnknown()) {
		body["dscp"] = plan.Dscp.ValueString()
	}
	if !(plan.Disabled.IsNull() || plan.Disabled.IsUnknown()) {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !(plan.CopyToCpu.IsNull() || plan.CopyToCpu.IsUnknown()) {
		body["copy-to-cpu"] = client.FormatBool(plan.CopyToCpu.ValueBool())
	}
	if !(plan.Comment.IsNull() || plan.Comment.IsUnknown()) {
		body["comment"] = plan.Comment.ValueString()
	}
	obj, err := c.Add(ctx, "/interface/ethernet/switch/rule", body)
	if err != nil {
		resp.Diagnostics.AddError("Create /interface/ethernet/switch/rule failed", err.Error())
		return
	}
	interfaceEthernetSwitchRuleApply(ctx, obj, &plan)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *InterfaceEthernetSwitchRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state InterfaceEthernetSwitchRuleModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/interface/ethernet/switch/rule", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /interface/ethernet/switch/rule failed", err.Error())
		return
	}
	interfaceEthernetSwitchRuleApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *InterfaceEthernetSwitchRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state InterfaceEthernetSwitchRuleModel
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
	if !plan.VlanPriority.Equal(state.VlanPriority) && !plan.VlanPriority.IsUnknown() {
		body["vlan-priority"] = plan.VlanPriority.ValueString()
	}
	if !plan.VlanId.Equal(state.VlanId) && !plan.VlanId.IsUnknown() {
		body["vlan-id"] = plan.VlanId.ValueString()
	}
	if !plan.VlanHeader.Equal(state.VlanHeader) && !plan.VlanHeader.IsUnknown() {
		body["vlan-header"] = plan.VlanHeader.ValueString()
	}
	if !plan.TrafficClass.Equal(state.TrafficClass) && !plan.TrafficClass.IsUnknown() {
		body["traffic-class"] = plan.TrafficClass.ValueString()
	}
	if !plan.Switch.Equal(state.Switch) && !plan.Switch.IsUnknown() {
		body["switch"] = plan.Switch.ValueString()
	}
	if !plan.SrcPort.Equal(state.SrcPort) && !plan.SrcPort.IsUnknown() {
		body["src-port"] = plan.SrcPort.ValueString()
	}
	if !plan.SrcMacAddress.Equal(state.SrcMacAddress) && !plan.SrcMacAddress.IsUnknown() {
		body["src-mac-address"] = plan.SrcMacAddress.ValueString()
	}
	if !plan.SrcAddress6.Equal(state.SrcAddress6) && !plan.SrcAddress6.IsUnknown() {
		body["src-address6"] = plan.SrcAddress6.ValueString()
	}
	if !plan.SrcAddress.Equal(state.SrcAddress) && !plan.SrcAddress.IsUnknown() {
		body["src-address"] = plan.SrcAddress.ValueString()
	}
	if !plan.RedirectToCpu.Equal(state.RedirectToCpu) && !plan.RedirectToCpu.IsUnknown() {
		body["redirect-to-cpu"] = client.FormatBool(plan.RedirectToCpu.ValueBool())
	}
	if !plan.Rate.Equal(state.Rate) && !plan.Rate.IsUnknown() {
		body["rate"] = plan.Rate.ValueString()
	}
	if !plan.Protocol.Equal(state.Protocol) && !plan.Protocol.IsUnknown() {
		body["protocol"] = plan.Protocol.ValueString()
	}
	if !plan.Ports.Equal(state.Ports) && !plan.Ports.IsUnknown() {
		body["ports"] = plan.Ports.ValueString()
	}
	if !plan.NewVlanPriority.Equal(state.NewVlanPriority) && !plan.NewVlanPriority.IsUnknown() {
		body["new-vlan-priority"] = plan.NewVlanPriority.ValueString()
	}
	if !plan.NewVlanId.Equal(state.NewVlanId) && !plan.NewVlanId.IsUnknown() {
		body["new-vlan-id"] = plan.NewVlanId.ValueString()
	}
	if !plan.NewQosProfile.Equal(state.NewQosProfile) && !plan.NewQosProfile.IsUnknown() {
		body["new-qos-profile"] = plan.NewQosProfile.ValueString()
	}
	if !plan.NewDstPorts.Equal(state.NewDstPorts) && !plan.NewDstPorts.IsUnknown() {
		body["new-dst-ports"] = plan.NewDstPorts.ValueString()
	}
	if !plan.Mirror.Equal(state.Mirror) && !plan.Mirror.IsUnknown() {
		body["mirror"] = client.FormatBool(plan.Mirror.ValueBool())
	}
	if !plan.MacProtocol.Equal(state.MacProtocol) && !plan.MacProtocol.IsUnknown() {
		body["mac-protocol"] = plan.MacProtocol.ValueString()
	}
	if !plan.KeepQosFields.Equal(state.KeepQosFields) && !plan.KeepQosFields.IsUnknown() {
		body["keep-qos-fields"] = client.FormatBool(plan.KeepQosFields.ValueBool())
	}
	if !plan.FlowLabel.Equal(state.FlowLabel) && !plan.FlowLabel.IsUnknown() {
		body["flow-label"] = plan.FlowLabel.ValueString()
	}
	if !plan.DstPort.Equal(state.DstPort) && !plan.DstPort.IsUnknown() {
		body["dst-port"] = plan.DstPort.ValueString()
	}
	if !plan.DstMacAddress.Equal(state.DstMacAddress) && !plan.DstMacAddress.IsUnknown() {
		body["dst-mac-address"] = plan.DstMacAddress.ValueString()
	}
	if !plan.DstAddress6.Equal(state.DstAddress6) && !plan.DstAddress6.IsUnknown() {
		body["dst-address6"] = plan.DstAddress6.ValueString()
	}
	if !plan.DstAddress.Equal(state.DstAddress) && !plan.DstAddress.IsUnknown() {
		body["dst-address"] = plan.DstAddress.ValueString()
	}
	if !plan.Dscp.Equal(state.Dscp) && !plan.Dscp.IsUnknown() {
		body["dscp"] = plan.Dscp.ValueString()
	}
	if !plan.Disabled.Equal(state.Disabled) && !plan.Disabled.IsUnknown() {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !plan.CopyToCpu.Equal(state.CopyToCpu) && !plan.CopyToCpu.IsUnknown() {
		body["copy-to-cpu"] = client.FormatBool(plan.CopyToCpu.ValueBool())
	}
	if !plan.Comment.Equal(state.Comment) && !plan.Comment.IsUnknown() {
		body["comment"] = plan.Comment.ValueString()
	}
	if len(body) > 0 {
		obj, err := c.Set(ctx, "/interface/ethernet/switch/rule", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /interface/ethernet/switch/rule failed", err.Error())
			return
		}
		interfaceEthernetSwitchRuleApply(ctx, obj, &plan)
	} else {
		plan.ID = state.ID
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *InterfaceEthernetSwitchRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state InterfaceEthernetSwitchRuleModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	if err := c.Remove(ctx, "/interface/ethernet/switch/rule", state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete /interface/ethernet/switch/rule failed", err.Error())
	}
}

func (r *InterfaceEthernetSwitchRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
	rows, err := interfaceEthernetSwitchRuleLookupByNaturalKey(ctx, c, id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /interface/ethernet/switch/rule matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

// interfaceEthernetSwitchRuleLookupByNaturalKey searches for a record whose natural
// keys match id. The strategy: try every key declared in the schema overlay's
// natural_keys list (or fall back to "name") with equality matching.
func interfaceEthernetSwitchRuleLookupByNaturalKey(ctx context.Context, c *client.Client, id string) ([]client.Object, error) {
	return lookupByNaturalKey(ctx, c, "/interface/ethernet/switch/rule", id)
}

func interfaceEthernetSwitchRuleApply(ctx context.Context, obj client.Object, m *InterfaceEthernetSwitchRuleModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if v := obj["vlan-priority"]; v != "" {
		m.VlanPriority = types.StringValue(v)
	}
	if v := obj["vlan-id"]; v != "" {
		m.VlanId = types.StringValue(v)
	}
	if v := obj["vlan-header"]; v != "" {
		m.VlanHeader = types.StringValue(v)
	}
	if v := obj["traffic-class"]; v != "" {
		m.TrafficClass = types.StringValue(v)
	}
	if v := obj["switch"]; v != "" {
		m.Switch = types.StringValue(v)
	}
	if v := obj["src-port"]; v != "" {
		m.SrcPort = types.StringValue(v)
	}
	if v := obj["src-mac-address"]; v != "" {
		m.SrcMacAddress = types.StringValue(v)
	}
	if v := obj["src-address6"]; v != "" {
		m.SrcAddress6 = types.StringValue(v)
	}
	if v := obj["src-address"]; v != "" {
		m.SrcAddress = types.StringValue(v)
	}
	if b, err := client.ParseBool(obj["redirect-to-cpu"]); err == nil {
		m.RedirectToCpu = types.BoolValue(b)
	}
	if v := obj["rate"]; v != "" {
		m.Rate = types.StringValue(v)
	}
	if v := obj["protocol"]; v != "" {
		m.Protocol = types.StringValue(v)
	}
	if v := obj["ports"]; v != "" {
		m.Ports = newCSVSetValue(v)
	}
	if v := obj["new-vlan-priority"]; v != "" {
		m.NewVlanPriority = types.StringValue(v)
	}
	if v := obj["new-vlan-id"]; v != "" {
		m.NewVlanId = types.StringValue(v)
	}
	if v := obj["new-qos-profile"]; v != "" {
		m.NewQosProfile = types.StringValue(v)
	}
	if v := obj["new-dst-ports"]; v != "" {
		m.NewDstPorts = newCSVSetValue(v)
	}
	if b, err := client.ParseBool(obj["mirror"]); err == nil {
		m.Mirror = types.BoolValue(b)
	}
	if v := obj["mac-protocol"]; v != "" {
		m.MacProtocol = types.StringValue(v)
	}
	if b, err := client.ParseBool(obj["keep-qos-fields"]); err == nil {
		m.KeepQosFields = types.BoolValue(b)
	}
	if v := obj["flow-label"]; v != "" {
		m.FlowLabel = types.StringValue(v)
	}
	if v := obj["dst-port"]; v != "" {
		m.DstPort = types.StringValue(v)
	}
	if v := obj["dst-mac-address"]; v != "" {
		m.DstMacAddress = types.StringValue(v)
	}
	if v := obj["dst-address6"]; v != "" {
		m.DstAddress6 = types.StringValue(v)
	}
	if v := obj["dst-address"]; v != "" {
		m.DstAddress = types.StringValue(v)
	}
	if v := obj["dscp"]; v != "" {
		m.Dscp = types.StringValue(v)
	}
	if b, err := client.ParseBool(obj["disabled"]); err == nil {
		m.Disabled = types.BoolValue(b)
	}
	if b, err := client.ParseBool(obj["copy-to-cpu"]); err == nil {
		m.CopyToCpu = types.BoolValue(b)
	}
	if v := obj["comment"]; v != "" {
		m.Comment = types.StringValue(v)
	}
}
