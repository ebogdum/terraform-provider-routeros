package provider

import (
	"context"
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
	_ resource.Resource                = &ToolSnifferResource{}
	_ resource.ResourceWithImportState = &ToolSnifferResource{}
)

type ToolSnifferResource struct {
	reg *client.Registry
}

type ToolSnifferModel struct {
	ID                           types.String `tfsdk:"id"`
	FileLimit                    types.Int64  `tfsdk:"file_limit"`
	FileName                     types.String `tfsdk:"file_name"`
	FilterCpu                    types.String `tfsdk:"filter_cpu"`
	FilterDirection              types.String `tfsdk:"filter_direction"`
	FilterDstIPAddress           types.String `tfsdk:"filter_dst_ip_address"`
	FilterDstIPV6Address         types.String `tfsdk:"filter_dst_ipv6_address"`
	FilterDstMACAddress          types.String `tfsdk:"filter_dst_mac_address"`
	FilterDstPort                types.String `tfsdk:"filter_dst_port"`
	FilterInterface              types.String `tfsdk:"filter_interface"`
	FilterIPAddress              types.String `tfsdk:"filter_ip_address"`
	FilterIPProtocol             types.String `tfsdk:"filter_ip_protocol"`
	FilterIPV6Address            types.String `tfsdk:"filter_ipv6_address"`
	FilterMACAddress             types.String `tfsdk:"filter_mac_address"`
	FilterMACProtocol            types.String `tfsdk:"filter_mac_protocol"`
	FilterOperatorBetweenEntries types.String `tfsdk:"filter_operator_between_entries"`
	FilterPort                   types.String `tfsdk:"filter_port"`
	FilterSize                   types.String `tfsdk:"filter_size"`
	FilterSrcIPAddress           types.String `tfsdk:"filter_src_ip_address"`
	FilterSrcIPV6Address         types.String `tfsdk:"filter_src_ipv6_address"`
	FilterSrcMACAddress          types.String `tfsdk:"filter_src_mac_address"`
	FilterSrcPort                types.String `tfsdk:"filter_src_port"`
	FilterStream                 types.Bool   `tfsdk:"filter_stream"`
	FilterVLAN                   types.String `tfsdk:"filter_vlan"`
	MaxPacketSize                types.Int64  `tfsdk:"max_packet_size"`
	MemoryLimit                  types.Int64  `tfsdk:"memory_limit"`
	MemoryScroll                 types.Bool   `tfsdk:"memory_scroll"`
	OnlyHeaders                  types.Bool   `tfsdk:"only_headers"`
	QuickRows                    types.Int64  `tfsdk:"quick_rows"`
	QuickShowFrame               types.Bool   `tfsdk:"quick_show_frame"`
	Running                      types.Bool   `tfsdk:"running"`
	StreamingEnabled             types.Bool   `tfsdk:"streaming_enabled"`
	StreamingServer              types.String `tfsdk:"streaming_server"`
	Router                       types.String `tfsdk:"router"`
}

func NewToolSnifferResource() resource.Resource { return &ToolSnifferResource{} }

func (r *ToolSnifferResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tool_sniffer"
}

func (r *ToolSnifferResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *ToolSnifferResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/tool/sniffer` menu.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Menu path, prefixed by the router name when `router` is set.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"file_limit": schema.Int64Attribute{Optional: true, Computed: true,
				Description: "RouterOS `file-limit`.",
			},
			"file_name": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `file-name`.",
			},
			"filter_cpu": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-cpu`.",
			},
			"filter_direction": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-direction`.",
			},
			"filter_dst_ip_address": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-dst-ip-address`.",
			},
			"filter_dst_ipv6_address": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-dst-ipv6-address`.",
			},
			"filter_dst_mac_address": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-dst-mac-address`.",
			},
			"filter_dst_port": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-dst-port`.",
			},
			"filter_interface": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-interface`.",
			},
			"filter_ip_address": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-ip-address`.",
			},
			"filter_ip_protocol": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-ip-protocol`.",
			},
			"filter_ipv6_address": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-ipv6-address`.",
			},
			"filter_mac_address": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-mac-address`.",
			},
			"filter_mac_protocol": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-mac-protocol`.",
			},
			"filter_operator_between_entries": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-operator-between-entries`.",
			},
			"filter_port": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-port`.",
			},
			"filter_size": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-size`.",
			},
			"filter_src_ip_address": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-src-ip-address`.",
			},
			"filter_src_ipv6_address": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-src-ipv6-address`.",
			},
			"filter_src_mac_address": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-src-mac-address`.",
			},
			"filter_src_port": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-src-port`.",
			},
			"filter_stream": schema.BoolAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-stream`.",
			},
			"filter_vlan": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `filter-vlan`.",
			},
			"max_packet_size": schema.Int64Attribute{Optional: true, Computed: true,
				Description: "RouterOS `max-packet-size`.",
			},
			"memory_limit": schema.Int64Attribute{Optional: true, Computed: true,
				Description: "RouterOS `memory-limit`.",
			},
			"memory_scroll": schema.BoolAttribute{Optional: true, Computed: true,
				Description: "RouterOS `memory-scroll`.",
			},
			"only_headers": schema.BoolAttribute{Optional: true, Computed: true,
				Description: "RouterOS `only-headers`.",
			},
			"quick_rows": schema.Int64Attribute{Optional: true, Computed: true,
				Description: "RouterOS `quick-rows`.",
			},
			"quick_show_frame": schema.BoolAttribute{Optional: true, Computed: true,
				Description: "RouterOS `quick-show-frame`.",
			},
			"running": schema.BoolAttribute{Computed: true,
				Description: "RouterOS `running`.",
			},
			"streaming_enabled": schema.BoolAttribute{Optional: true, Computed: true,
				Description: "RouterOS `streaming-enabled`.",
			},
			"streaming_server": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `streaming-server`.",
			},
			"router": schema.StringAttribute{Optional: true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *ToolSnifferResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ToolSnifferModel
	if d := req.Plan.Get(ctx, &plan); d.HasError() {
		resp.Diagnostics.Append(d...)
		return
	}
	toolSnifferUpsert(ctx, r.reg, &plan, nil, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ToolSnifferResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ToolSnifferModel
	if d := req.Plan.Get(ctx, &plan); d.HasError() {
		resp.Diagnostics.Append(d...)
		return
	}
	var state ToolSnifferModel
	if d := req.State.Get(ctx, &state); d.HasError() {
		resp.Diagnostics.Append(d...)
		return
	}
	toolSnifferUpsert(ctx, r.reg, &plan, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ToolSnifferResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ToolSnifferModel
	if d := req.State.Get(ctx, &state); d.HasError() {
		resp.Diagnostics.Append(d...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetSingleton(ctx, "/tool/sniffer")
	if err != nil {
		resp.Diagnostics.AddError("Read /tool/sniffer failed", err.Error())
		return
	}
	toolSnifferApply(ctx, obj, &state)
	state.ID = types.StringValue(stateIDFor("/tool/sniffer", state.Router))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ToolSnifferResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
	// Singleton menus aren't removable; just drop the state.
}

func (r *ToolSnifferResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: "<router>" or empty for default.
	routerName := req.ID
	if routerName == "/tool/sniffer" {
		routerName = ""
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("router"), types.StringValue(routerName))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(stateIDFor("/tool/sniffer", types.StringValue(routerName))))...)
}

func toolSnifferUpsert(ctx context.Context, reg *client.Registry, plan, state *ToolSnifferModel, diags *diagBuf) {
	c := pickClient(reg, plan.Router, diags)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.FileLimit.IsNull() || plan.FileLimit.IsUnknown()) && (state == nil || !plan.FileLimit.Equal(state.FileLimit)) {
		body["file-limit"] = client.FormatInt64(plan.FileLimit.ValueInt64())
	}
	if !(plan.FileName.IsNull() || plan.FileName.IsUnknown()) && (state == nil || !plan.FileName.Equal(state.FileName)) {
		body["file-name"] = plan.FileName.ValueString()
	}
	if !(plan.FilterCpu.IsNull() || plan.FilterCpu.IsUnknown()) && (state == nil || !plan.FilterCpu.Equal(state.FilterCpu)) {
		body["filter-cpu"] = plan.FilterCpu.ValueString()
	}
	if !(plan.FilterDirection.IsNull() || plan.FilterDirection.IsUnknown()) && (state == nil || !plan.FilterDirection.Equal(state.FilterDirection)) {
		body["filter-direction"] = plan.FilterDirection.ValueString()
	}
	if !(plan.FilterDstIPAddress.IsNull() || plan.FilterDstIPAddress.IsUnknown()) && (state == nil || !plan.FilterDstIPAddress.Equal(state.FilterDstIPAddress)) {
		body["filter-dst-ip-address"] = plan.FilterDstIPAddress.ValueString()
	}
	if !(plan.FilterDstIPV6Address.IsNull() || plan.FilterDstIPV6Address.IsUnknown()) && (state == nil || !plan.FilterDstIPV6Address.Equal(state.FilterDstIPV6Address)) {
		body["filter-dst-ipv6-address"] = plan.FilterDstIPV6Address.ValueString()
	}
	if !(plan.FilterDstMACAddress.IsNull() || plan.FilterDstMACAddress.IsUnknown()) && (state == nil || !plan.FilterDstMACAddress.Equal(state.FilterDstMACAddress)) {
		body["filter-dst-mac-address"] = plan.FilterDstMACAddress.ValueString()
	}
	if !(plan.FilterDstPort.IsNull() || plan.FilterDstPort.IsUnknown()) && (state == nil || !plan.FilterDstPort.Equal(state.FilterDstPort)) {
		body["filter-dst-port"] = plan.FilterDstPort.ValueString()
	}
	if !(plan.FilterInterface.IsNull() || plan.FilterInterface.IsUnknown()) && (state == nil || !plan.FilterInterface.Equal(state.FilterInterface)) {
		body["filter-interface"] = plan.FilterInterface.ValueString()
	}
	if !(plan.FilterIPAddress.IsNull() || plan.FilterIPAddress.IsUnknown()) && (state == nil || !plan.FilterIPAddress.Equal(state.FilterIPAddress)) {
		body["filter-ip-address"] = plan.FilterIPAddress.ValueString()
	}
	if !(plan.FilterIPProtocol.IsNull() || plan.FilterIPProtocol.IsUnknown()) && (state == nil || !plan.FilterIPProtocol.Equal(state.FilterIPProtocol)) {
		body["filter-ip-protocol"] = plan.FilterIPProtocol.ValueString()
	}
	if !(plan.FilterIPV6Address.IsNull() || plan.FilterIPV6Address.IsUnknown()) && (state == nil || !plan.FilterIPV6Address.Equal(state.FilterIPV6Address)) {
		body["filter-ipv6-address"] = plan.FilterIPV6Address.ValueString()
	}
	if !(plan.FilterMACAddress.IsNull() || plan.FilterMACAddress.IsUnknown()) && (state == nil || !plan.FilterMACAddress.Equal(state.FilterMACAddress)) {
		body["filter-mac-address"] = plan.FilterMACAddress.ValueString()
	}
	if !(plan.FilterMACProtocol.IsNull() || plan.FilterMACProtocol.IsUnknown()) && (state == nil || !plan.FilterMACProtocol.Equal(state.FilterMACProtocol)) {
		body["filter-mac-protocol"] = plan.FilterMACProtocol.ValueString()
	}
	if !(plan.FilterOperatorBetweenEntries.IsNull() || plan.FilterOperatorBetweenEntries.IsUnknown()) && (state == nil || !plan.FilterOperatorBetweenEntries.Equal(state.FilterOperatorBetweenEntries)) {
		body["filter-operator-between-entries"] = plan.FilterOperatorBetweenEntries.ValueString()
	}
	if !(plan.FilterPort.IsNull() || plan.FilterPort.IsUnknown()) && (state == nil || !plan.FilterPort.Equal(state.FilterPort)) {
		body["filter-port"] = plan.FilterPort.ValueString()
	}
	if !(plan.FilterSize.IsNull() || plan.FilterSize.IsUnknown()) && (state == nil || !plan.FilterSize.Equal(state.FilterSize)) {
		body["filter-size"] = plan.FilterSize.ValueString()
	}
	if !(plan.FilterSrcIPAddress.IsNull() || plan.FilterSrcIPAddress.IsUnknown()) && (state == nil || !plan.FilterSrcIPAddress.Equal(state.FilterSrcIPAddress)) {
		body["filter-src-ip-address"] = plan.FilterSrcIPAddress.ValueString()
	}
	if !(plan.FilterSrcIPV6Address.IsNull() || plan.FilterSrcIPV6Address.IsUnknown()) && (state == nil || !plan.FilterSrcIPV6Address.Equal(state.FilterSrcIPV6Address)) {
		body["filter-src-ipv6-address"] = plan.FilterSrcIPV6Address.ValueString()
	}
	if !(plan.FilterSrcMACAddress.IsNull() || plan.FilterSrcMACAddress.IsUnknown()) && (state == nil || !plan.FilterSrcMACAddress.Equal(state.FilterSrcMACAddress)) {
		body["filter-src-mac-address"] = plan.FilterSrcMACAddress.ValueString()
	}
	if !(plan.FilterSrcPort.IsNull() || plan.FilterSrcPort.IsUnknown()) && (state == nil || !plan.FilterSrcPort.Equal(state.FilterSrcPort)) {
		body["filter-src-port"] = plan.FilterSrcPort.ValueString()
	}
	if !(plan.FilterStream.IsNull() || plan.FilterStream.IsUnknown()) && (state == nil || !plan.FilterStream.Equal(state.FilterStream)) {
		body["filter-stream"] = client.FormatBool(plan.FilterStream.ValueBool())
	}
	if !(plan.FilterVLAN.IsNull() || plan.FilterVLAN.IsUnknown()) && (state == nil || !plan.FilterVLAN.Equal(state.FilterVLAN)) {
		body["filter-vlan"] = plan.FilterVLAN.ValueString()
	}
	if !(plan.MaxPacketSize.IsNull() || plan.MaxPacketSize.IsUnknown()) && (state == nil || !plan.MaxPacketSize.Equal(state.MaxPacketSize)) {
		body["max-packet-size"] = client.FormatInt64(plan.MaxPacketSize.ValueInt64())
	}
	if !(plan.MemoryLimit.IsNull() || plan.MemoryLimit.IsUnknown()) && (state == nil || !plan.MemoryLimit.Equal(state.MemoryLimit)) {
		body["memory-limit"] = client.FormatInt64(plan.MemoryLimit.ValueInt64())
	}
	if !(plan.MemoryScroll.IsNull() || plan.MemoryScroll.IsUnknown()) && (state == nil || !plan.MemoryScroll.Equal(state.MemoryScroll)) {
		body["memory-scroll"] = client.FormatBool(plan.MemoryScroll.ValueBool())
	}
	if !(plan.OnlyHeaders.IsNull() || plan.OnlyHeaders.IsUnknown()) && (state == nil || !plan.OnlyHeaders.Equal(state.OnlyHeaders)) {
		body["only-headers"] = client.FormatBool(plan.OnlyHeaders.ValueBool())
	}
	if !(plan.QuickRows.IsNull() || plan.QuickRows.IsUnknown()) && (state == nil || !plan.QuickRows.Equal(state.QuickRows)) {
		body["quick-rows"] = client.FormatInt64(plan.QuickRows.ValueInt64())
	}
	if !(plan.QuickShowFrame.IsNull() || plan.QuickShowFrame.IsUnknown()) && (state == nil || !plan.QuickShowFrame.Equal(state.QuickShowFrame)) {
		body["quick-show-frame"] = client.FormatBool(plan.QuickShowFrame.ValueBool())
	}
	if !(plan.StreamingEnabled.IsNull() || plan.StreamingEnabled.IsUnknown()) && (state == nil || !plan.StreamingEnabled.Equal(state.StreamingEnabled)) {
		body["streaming-enabled"] = client.FormatBool(plan.StreamingEnabled.ValueBool())
	}
	if !(plan.StreamingServer.IsNull() || plan.StreamingServer.IsUnknown()) && (state == nil || !plan.StreamingServer.Equal(state.StreamingServer)) {
		body["streaming-server"] = plan.StreamingServer.ValueString()
	}
	obj, err := c.SetSingleton(ctx, "/tool/sniffer", body)
	if err != nil {
		diags.AddError("Upsert /tool/sniffer failed", err.Error())
		return
	}
	toolSnifferApply(ctx, obj, plan)
	plan.ID = types.StringValue(stateIDFor("/tool/sniffer", plan.Router))
}

func toolSnifferApply(ctx context.Context, obj client.Object, m *ToolSnifferModel) {
	_ = ctx
	if v, ok := obj["file-limit"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.FileLimit = types.Int64Value(n)
		} else {
			m.FileLimit = types.Int64Null()
		}
	}
	if v, ok := obj["file-name"]; ok {
		if v != "" {
			m.FileName = types.StringValue(v)
		} else {
			m.FileName = types.StringNull()
		}
	}
	if v, ok := obj["filter-cpu"]; ok {
		if v != "" {
			m.FilterCpu = types.StringValue(v)
		} else {
			m.FilterCpu = types.StringNull()
		}
	}
	if v, ok := obj["filter-direction"]; ok {
		if v != "" {
			m.FilterDirection = types.StringValue(v)
		} else {
			m.FilterDirection = types.StringNull()
		}
	}
	if v, ok := obj["filter-dst-ip-address"]; ok {
		if v != "" {
			m.FilterDstIPAddress = types.StringValue(v)
		} else {
			m.FilterDstIPAddress = types.StringNull()
		}
	}
	if v, ok := obj["filter-dst-ipv6-address"]; ok {
		if v != "" {
			m.FilterDstIPV6Address = types.StringValue(v)
		} else {
			m.FilterDstIPV6Address = types.StringNull()
		}
	}
	if v, ok := obj["filter-dst-mac-address"]; ok {
		if v != "" {
			m.FilterDstMACAddress = types.StringValue(v)
		} else {
			m.FilterDstMACAddress = types.StringNull()
		}
	}
	if v, ok := obj["filter-dst-port"]; ok {
		if v != "" {
			m.FilterDstPort = types.StringValue(v)
		} else {
			m.FilterDstPort = types.StringNull()
		}
	}
	if v, ok := obj["filter-interface"]; ok {
		if v != "" {
			m.FilterInterface = types.StringValue(v)
		} else {
			m.FilterInterface = types.StringNull()
		}
	}
	if v, ok := obj["filter-ip-address"]; ok {
		if v != "" {
			m.FilterIPAddress = types.StringValue(v)
		} else {
			m.FilterIPAddress = types.StringNull()
		}
	}
	if v, ok := obj["filter-ip-protocol"]; ok {
		if v != "" {
			m.FilterIPProtocol = types.StringValue(v)
		} else {
			m.FilterIPProtocol = types.StringNull()
		}
	}
	if v, ok := obj["filter-ipv6-address"]; ok {
		if v != "" {
			m.FilterIPV6Address = types.StringValue(v)
		} else {
			m.FilterIPV6Address = types.StringNull()
		}
	}
	if v, ok := obj["filter-mac-address"]; ok {
		if v != "" {
			m.FilterMACAddress = types.StringValue(v)
		} else {
			m.FilterMACAddress = types.StringNull()
		}
	}
	if v, ok := obj["filter-mac-protocol"]; ok {
		if v != "" {
			m.FilterMACProtocol = types.StringValue(v)
		} else {
			m.FilterMACProtocol = types.StringNull()
		}
	}
	if v, ok := obj["filter-operator-between-entries"]; ok {
		if v != "" {
			m.FilterOperatorBetweenEntries = types.StringValue(v)
		} else {
			m.FilterOperatorBetweenEntries = types.StringNull()
		}
	}
	if v, ok := obj["filter-port"]; ok {
		if v != "" {
			m.FilterPort = types.StringValue(v)
		} else {
			m.FilterPort = types.StringNull()
		}
	}
	if v, ok := obj["filter-size"]; ok {
		if v != "" {
			m.FilterSize = types.StringValue(v)
		} else {
			m.FilterSize = types.StringNull()
		}
	}
	if v, ok := obj["filter-src-ip-address"]; ok {
		if v != "" {
			m.FilterSrcIPAddress = types.StringValue(v)
		} else {
			m.FilterSrcIPAddress = types.StringNull()
		}
	}
	if v, ok := obj["filter-src-ipv6-address"]; ok {
		if v != "" {
			m.FilterSrcIPV6Address = types.StringValue(v)
		} else {
			m.FilterSrcIPV6Address = types.StringNull()
		}
	}
	if v, ok := obj["filter-src-mac-address"]; ok {
		if v != "" {
			m.FilterSrcMACAddress = types.StringValue(v)
		} else {
			m.FilterSrcMACAddress = types.StringNull()
		}
	}
	if v, ok := obj["filter-src-port"]; ok {
		if v != "" {
			m.FilterSrcPort = types.StringValue(v)
		} else {
			m.FilterSrcPort = types.StringNull()
		}
	}
	if v, ok := obj["filter-stream"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.FilterStream = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.FilterStream = types.BoolValue(true)
		} else {
			m.FilterStream = types.BoolNull()
		}
	}
	if v, ok := obj["filter-vlan"]; ok {
		if v != "" {
			m.FilterVLAN = types.StringValue(v)
		} else {
			m.FilterVLAN = types.StringNull()
		}
	}
	if v, ok := obj["max-packet-size"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.MaxPacketSize = types.Int64Value(n)
		} else {
			m.MaxPacketSize = types.Int64Null()
		}
	}
	if v, ok := obj["memory-limit"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.MemoryLimit = types.Int64Value(n)
		} else {
			m.MemoryLimit = types.Int64Null()
		}
	}
	if v, ok := obj["memory-scroll"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.MemoryScroll = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.MemoryScroll = types.BoolValue(true)
		} else {
			m.MemoryScroll = types.BoolNull()
		}
	}
	if v, ok := obj["only-headers"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.OnlyHeaders = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.OnlyHeaders = types.BoolValue(true)
		} else {
			m.OnlyHeaders = types.BoolNull()
		}
	}
	if v, ok := obj["quick-rows"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.QuickRows = types.Int64Value(n)
		} else {
			m.QuickRows = types.Int64Null()
		}
	}
	if v, ok := obj["quick-show-frame"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.QuickShowFrame = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.QuickShowFrame = types.BoolValue(true)
		} else {
			m.QuickShowFrame = types.BoolNull()
		}
	}
	if v, ok := obj["running"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Running = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Running = types.BoolValue(true)
		} else {
			m.Running = types.BoolNull()
		}
	}
	if v, ok := obj["streaming-enabled"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.StreamingEnabled = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.StreamingEnabled = types.BoolValue(true)
		} else {
			m.StreamingEnabled = types.BoolNull()
		}
	}
	if v, ok := obj["streaming-server"]; ok {
		if v != "" {
			m.StreamingServer = types.StringValue(v)
		} else {
			m.StreamingServer = types.StringNull()
		}
	}
}
