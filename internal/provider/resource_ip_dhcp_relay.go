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
	_ resource.Resource                = &IPDHCPRelayResource{}
	_ resource.ResourceWithImportState = &IPDHCPRelayResource{}
)

type IPDHCPRelayResource struct {
	reg *client.Registry
}

type IPDHCPRelayModel struct {
	ID                     types.String  `tfsdk:"id"`
	LocalAddressAsSrcIp    types.String  `tfsdk:"local_address_as_src_ip"`
	AddRelayInfo           types.Bool    `tfsdk:"add_relay_info"`
	DelayThreshold         durationValue `tfsdk:"delay_threshold"`
	DHCPServer             types.String  `tfsdk:"dhcp_server"`
	DHCPServerVrf          types.String  `tfsdk:"dhcp_server_vrf"`
	Disabled               types.Bool    `tfsdk:"disabled"`
	Interface              types.String  `tfsdk:"interface"`
	Invalid                types.Bool    `tfsdk:"invalid"`
	LocalAddress           types.String  `tfsdk:"local_address"`
	LocalAddressAsSourceIP types.Bool    `tfsdk:"local_address_as_source_ip"`
	Name                   types.String  `tfsdk:"name"`
	RelayInfoRemoteID      types.String  `tfsdk:"relay_info_remote_id"`
	ResetCounters          types.String  `tfsdk:"reset_counters"`
	Router                 types.String  `tfsdk:"router"`
}

func NewIPDHCPRelayResource() resource.Resource { return &IPDHCPRelayResource{} }

func (r *IPDHCPRelayResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ip_dhcp_relay"
}

func (r *IPDHCPRelayResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *IPDHCPRelayResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/ip/dhcp-relay` menu.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"local_address_as_src_ip": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `local-address-as-src-ip`.",
			},
			"add_relay_info": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `add-relay-info`.",
			},
			"delay_threshold": schema.StringAttribute{
				CustomType:  durationType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `delay-threshold`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"dhcp_server": schema.StringAttribute{
				Required:    true,
				Description: "RouterOS `dhcp-server`.",
			},
			"dhcp_server_vrf": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dhcp-server-vrf`.",
			},
			"disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the entry is disabled.",
			},
			"interface": schema.StringAttribute{
				Required:    true,
				Description: "RouterOS `interface`.",
			},
			"invalid": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `invalid`.",
			},
			"local_address": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `local-address`.",
				Validators:  []validator.String{schemautil.IsIP()},
			},
			"local_address_as_source_ip": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `local-address-as-source-ip`.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "RouterOS `name`.",
			},
			"relay_info_remote_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `relay-info-remote-id`.",
			},
			"reset_counters": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `reset-counters`.",
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *IPDHCPRelayResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan IPDHCPRelayModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.AddRelayInfo.IsNull() || plan.AddRelayInfo.IsUnknown()) {
		body["add-relay-info"] = client.FormatBool(plan.AddRelayInfo.ValueBool())
	}
	if !(plan.DelayThreshold.IsNull() || plan.DelayThreshold.IsUnknown()) {
		body["delay-threshold"] = plan.DelayThreshold.ValueString()
	}
	if !(plan.DHCPServer.IsNull() || plan.DHCPServer.IsUnknown()) {
		body["dhcp-server"] = plan.DHCPServer.ValueString()
	}
	if !(plan.DHCPServerVrf.IsNull() || plan.DHCPServerVrf.IsUnknown()) {
		body["dhcp-server-vrf"] = plan.DHCPServerVrf.ValueString()
	}
	if !(plan.Disabled.IsNull() || plan.Disabled.IsUnknown()) {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !(plan.Interface.IsNull() || plan.Interface.IsUnknown()) {
		body["interface"] = plan.Interface.ValueString()
	}
	if !(plan.LocalAddress.IsNull() || plan.LocalAddress.IsUnknown()) {
		body["local-address"] = plan.LocalAddress.ValueString()
	}
	if !(plan.Name.IsNull() || plan.Name.IsUnknown()) {
		body["name"] = plan.Name.ValueString()
	}
	if !(plan.RelayInfoRemoteID.IsNull() || plan.RelayInfoRemoteID.IsUnknown()) {
		body["relay-info-remote-id"] = plan.RelayInfoRemoteID.ValueString()
	}
	if !(plan.LocalAddressAsSrcIp.IsNull() || plan.LocalAddressAsSrcIp.IsUnknown()) {
		body["local-address-as-src-ip"] = plan.LocalAddressAsSrcIp.ValueString()
	}
	obj, err := c.Add(ctx, "/ip/dhcp-relay", body)
	if err != nil {
		resp.Diagnostics.AddError("Create /ip/dhcp-relay failed", err.Error())
		return
	}
	iPDHCPRelayApply(ctx, obj, &plan)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IPDHCPRelayResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state IPDHCPRelayModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/ip/dhcp-relay", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /ip/dhcp-relay failed", err.Error())
		return
	}
	iPDHCPRelayApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *IPDHCPRelayResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state IPDHCPRelayModel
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
	if !plan.AddRelayInfo.Equal(state.AddRelayInfo) && !plan.AddRelayInfo.IsUnknown() {
		body["add-relay-info"] = client.FormatBool(plan.AddRelayInfo.ValueBool())
	}
	if !plan.DelayThreshold.Equal(state.DelayThreshold) && !plan.DelayThreshold.IsUnknown() {
		body["delay-threshold"] = plan.DelayThreshold.ValueString()
	}
	if !plan.DHCPServer.Equal(state.DHCPServer) && !plan.DHCPServer.IsUnknown() {
		body["dhcp-server"] = plan.DHCPServer.ValueString()
	}
	if !plan.DHCPServerVrf.Equal(state.DHCPServerVrf) && !plan.DHCPServerVrf.IsUnknown() {
		body["dhcp-server-vrf"] = plan.DHCPServerVrf.ValueString()
	}
	if !plan.Disabled.Equal(state.Disabled) && !plan.Disabled.IsUnknown() {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !plan.Interface.Equal(state.Interface) && !plan.Interface.IsUnknown() {
		body["interface"] = plan.Interface.ValueString()
	}
	if !plan.LocalAddress.Equal(state.LocalAddress) && !plan.LocalAddress.IsUnknown() {
		body["local-address"] = plan.LocalAddress.ValueString()
	}
	if !plan.Name.Equal(state.Name) && !plan.Name.IsUnknown() {
		body["name"] = plan.Name.ValueString()
	}
	if !plan.RelayInfoRemoteID.Equal(state.RelayInfoRemoteID) && !plan.RelayInfoRemoteID.IsUnknown() {
		body["relay-info-remote-id"] = plan.RelayInfoRemoteID.ValueString()
	}
	if !plan.LocalAddressAsSrcIp.Equal(state.LocalAddressAsSrcIp) && !plan.LocalAddressAsSrcIp.IsUnknown() {
		body["local-address-as-src-ip"] = plan.LocalAddressAsSrcIp.ValueString()
	}
	if len(body) > 0 {
		obj, err := c.Set(ctx, "/ip/dhcp-relay", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /ip/dhcp-relay failed", err.Error())
			return
		}
		iPDHCPRelayApply(ctx, obj, &plan)
	} else {
		plan.ID = state.ID
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IPDHCPRelayResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state IPDHCPRelayModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	if err := c.Remove(ctx, "/ip/dhcp-relay", state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete /ip/dhcp-relay failed", err.Error())
	}
}

func (r *IPDHCPRelayResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
	rows, err := iPDHCPRelayLookupByNaturalKey(ctx, c, id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /ip/dhcp-relay matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

// iPDHCPRelayLookupByNaturalKey searches for a record whose natural
// keys match id. The strategy: try every key declared in the schema overlay's
// natural_keys list (or fall back to "name") with equality matching.
func iPDHCPRelayLookupByNaturalKey(ctx context.Context, c *client.Client, id string) ([]client.Object, error) {
	return lookupByNaturalKey(ctx, c, "/ip/dhcp-relay", id)
}

func iPDHCPRelayApply(ctx context.Context, obj client.Object, m *IPDHCPRelayModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if v, ok := obj["local-address-as-src-ip"]; ok && v != "" {
		m.LocalAddressAsSrcIp = types.StringValue(v)
	} else {
		m.LocalAddressAsSrcIp = types.StringNull()
	}
	if v, ok := obj["add-relay-info"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.AddRelayInfo = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.AddRelayInfo = types.BoolValue(true)
		} else {
			m.AddRelayInfo = types.BoolNull()
		}
	}
	if v, ok := obj["delay-threshold"]; ok {
		if v != "" {
			m.DelayThreshold = newDurationValue(v)
		} else {
			m.DelayThreshold = newDurationNull()
		}
	}
	if v, ok := obj["dhcp-server"]; ok {
		if v != "" {
			m.DHCPServer = types.StringValue(v)
		} else {
			m.DHCPServer = types.StringNull()
		}
	}
	if v, ok := obj["dhcp-server-vrf"]; ok {
		if v != "" {
			m.DHCPServerVrf = types.StringValue(v)
		} else {
			m.DHCPServerVrf = types.StringNull()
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
	if v, ok := obj["interface"]; ok {
		if v != "" {
			m.Interface = types.StringValue(v)
		} else {
			m.Interface = types.StringNull()
		}
	}
	if v, ok := obj["invalid"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Invalid = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Invalid = types.BoolValue(true)
		} else {
			m.Invalid = types.BoolNull()
		}
	}
	if v, ok := obj["local-address"]; ok {
		if v != "" {
			m.LocalAddress = types.StringValue(v)
		} else {
			m.LocalAddress = types.StringNull()
		}
	}
	if v, ok := obj["local-address-as-source-ip"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.LocalAddressAsSourceIP = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.LocalAddressAsSourceIP = types.BoolValue(true)
		} else {
			m.LocalAddressAsSourceIP = types.BoolNull()
		}
	}
	if v, ok := obj["name"]; ok {
		if v != "" {
			m.Name = types.StringValue(v)
		} else {
			m.Name = types.StringNull()
		}
	}
	if v, ok := obj["relay-info-remote-id"]; ok {
		if v != "" {
			m.RelayInfoRemoteID = types.StringValue(v)
		} else {
			m.RelayInfoRemoteID = types.StringNull()
		}
	}
	if v, ok := obj["reset-counters"]; ok {
		if v != "" {
			m.ResetCounters = types.StringValue(v)
		} else {
			m.ResetCounters = types.StringNull()
		}
	}
}
