package provider

import (
	"context"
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
	_ resource.Resource                = &IPDNSResource{}
	_ resource.ResourceWithImportState = &IPDNSResource{}
)

type IPDNSResource struct {
	reg *client.Registry
}

type IPDNSModel struct {
	ID                       types.String  `tfsdk:"id"`
	AddressListExtraTime     durationValue `tfsdk:"address_list_extra_time"`
	AllowRemoteRequests      types.Bool    `tfsdk:"allow_remote_requests"`
	CacheMaxTtl              durationValue `tfsdk:"cache_max_ttl"`
	CacheSize                types.Int64   `tfsdk:"cache_size"`
	CacheUsed                types.Int64   `tfsdk:"cache_used"`
	DohMaxConcurrentQueries  types.Int64   `tfsdk:"doh_max_concurrent_queries"`
	DohMaxServerConnections  types.Int64   `tfsdk:"doh_max_server_connections"`
	DohTimeout               durationValue `tfsdk:"doh_timeout"`
	DynamicServers           csvSetValue   `tfsdk:"dynamic_servers"`
	MaxConcurrentQueries     types.Int64   `tfsdk:"max_concurrent_queries"`
	MaxConcurrentTCPSessions types.Int64   `tfsdk:"max_concurrent_tcp_sessions"`
	MaxUDPPacketSize         types.Int64   `tfsdk:"max_udp_packet_size"`
	MdnsRepeatIfaces         csvSetValue   `tfsdk:"mdns_repeat_ifaces"`
	QueryServerTimeout       durationValue `tfsdk:"query_server_timeout"`
	QueryTotalTimeout        durationValue `tfsdk:"query_total_timeout"`
	Servers                  types.String  `tfsdk:"servers"`
	UseDohServer             types.String  `tfsdk:"use_doh_server"`
	VerifyDohCert            types.Bool    `tfsdk:"verify_doh_cert"`
	Vrf                      types.String  `tfsdk:"vrf"`
	Router                   types.String  `tfsdk:"router"`
}

func NewIPDNSResource() resource.Resource { return &IPDNSResource{} }

func (r *IPDNSResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ip_dns"
}

func (r *IPDNSResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *IPDNSResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/ip/dns` menu.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Menu path, prefixed by the router name when `router` is set.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"address_list_extra_time": schema.StringAttribute{
				CustomType: durationType{}, Optional: true, Computed: true,
				Description: "RouterOS `address-list-extra-time`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"allow_remote_requests": schema.BoolAttribute{Optional: true, Computed: true,
				Description: "RouterOS `allow-remote-requests`.",
			},
			"cache_max_ttl": schema.StringAttribute{
				CustomType: durationType{}, Optional: true, Computed: true,
				Description: "RouterOS `cache-max-ttl`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"cache_size": schema.Int64Attribute{Optional: true, Computed: true,
				Description: "RouterOS `cache-size`.",
			},
			"cache_used": schema.Int64Attribute{Computed: true,
				Description: "RouterOS `cache-used`.",
			},
			"doh_max_concurrent_queries": schema.Int64Attribute{Optional: true, Computed: true,
				Description: "RouterOS `doh-max-concurrent-queries`.",
			},
			"doh_max_server_connections": schema.Int64Attribute{Optional: true, Computed: true,
				Description: "RouterOS `doh-max-server-connections`.",
			},
			"doh_timeout": schema.StringAttribute{
				CustomType: durationType{}, Optional: true, Computed: true,
				Description: "RouterOS `doh-timeout`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"dynamic_servers": schema.StringAttribute{
				CustomType:  csvSetType{},
				Computed:    true,
				Description: "RouterOS `dynamic-servers`.",
				Validators:  []validator.String{schemautil.IsIP()},
			},
			"max_concurrent_queries": schema.Int64Attribute{Optional: true, Computed: true,
				Description: "RouterOS `max-concurrent-queries`.",
			},
			"max_concurrent_tcp_sessions": schema.Int64Attribute{Optional: true, Computed: true,
				Description: "RouterOS `max-concurrent-tcp-sessions`.",
			},
			"max_udp_packet_size": schema.Int64Attribute{Optional: true, Computed: true,
				Description: "RouterOS `max-udp-packet-size`.",
			},
			"mdns_repeat_ifaces": schema.StringAttribute{
				CustomType: csvSetType{},
				Optional:   true, Computed: true,
				Description: "RouterOS `mdns-repeat-ifaces`.",
			},
			"query_server_timeout": schema.StringAttribute{
				CustomType: durationType{}, Optional: true, Computed: true,
				Description: "RouterOS `query-server-timeout`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"query_total_timeout": schema.StringAttribute{
				CustomType: durationType{}, Optional: true, Computed: true,
				Description: "RouterOS `query-total-timeout`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"servers": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `servers`.",
			},
			"use_doh_server": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `use-doh-server`.",
			},
			"verify_doh_cert": schema.BoolAttribute{Optional: true, Computed: true,
				Description: "RouterOS `verify-doh-cert`.",
			},
			"vrf": schema.StringAttribute{Optional: true, Computed: true,
				Description: "RouterOS `vrf`.",
			},
			"router": schema.StringAttribute{Optional: true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *IPDNSResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan IPDNSModel
	if d := req.Plan.Get(ctx, &plan); d.HasError() {
		resp.Diagnostics.Append(d...)
		return
	}
	iPDNSUpsert(ctx, r.reg, &plan, nil, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IPDNSResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan IPDNSModel
	if d := req.Plan.Get(ctx, &plan); d.HasError() {
		resp.Diagnostics.Append(d...)
		return
	}
	var state IPDNSModel
	if d := req.State.Get(ctx, &state); d.HasError() {
		resp.Diagnostics.Append(d...)
		return
	}
	iPDNSUpsert(ctx, r.reg, &plan, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IPDNSResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state IPDNSModel
	if d := req.State.Get(ctx, &state); d.HasError() {
		resp.Diagnostics.Append(d...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetSingleton(ctx, "/ip/dns")
	if err != nil {
		resp.Diagnostics.AddError("Read /ip/dns failed", err.Error())
		return
	}
	iPDNSApply(ctx, obj, &state)
	state.ID = types.StringValue(stateIDFor("/ip/dns", state.Router))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *IPDNSResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
	// Singleton menus aren't removable; just drop the state.
}

func (r *IPDNSResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: "<router>" or empty for default.
	routerName := req.ID
	if routerName == "/ip/dns" {
		routerName = ""
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("router"), types.StringValue(routerName))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(stateIDFor("/ip/dns", types.StringValue(routerName))))...)
}

func iPDNSUpsert(ctx context.Context, reg *client.Registry, plan, state *IPDNSModel, diags *diagBuf) {
	c := pickClient(reg, plan.Router, diags)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.AddressListExtraTime.IsNull() || plan.AddressListExtraTime.IsUnknown()) && (state == nil || !plan.AddressListExtraTime.Equal(state.AddressListExtraTime)) {
		body["address-list-extra-time"] = plan.AddressListExtraTime.ValueString()
	}
	if !(plan.AllowRemoteRequests.IsNull() || plan.AllowRemoteRequests.IsUnknown()) && (state == nil || !plan.AllowRemoteRequests.Equal(state.AllowRemoteRequests)) {
		body["allow-remote-requests"] = client.FormatBool(plan.AllowRemoteRequests.ValueBool())
	}
	if !(plan.CacheMaxTtl.IsNull() || plan.CacheMaxTtl.IsUnknown()) && (state == nil || !plan.CacheMaxTtl.Equal(state.CacheMaxTtl)) {
		body["cache-max-ttl"] = plan.CacheMaxTtl.ValueString()
	}
	if !(plan.CacheSize.IsNull() || plan.CacheSize.IsUnknown()) && (state == nil || !plan.CacheSize.Equal(state.CacheSize)) {
		body["cache-size"] = client.FormatInt64(plan.CacheSize.ValueInt64())
	}
	if !(plan.DohMaxConcurrentQueries.IsNull() || plan.DohMaxConcurrentQueries.IsUnknown()) && (state == nil || !plan.DohMaxConcurrentQueries.Equal(state.DohMaxConcurrentQueries)) {
		body["doh-max-concurrent-queries"] = client.FormatInt64(plan.DohMaxConcurrentQueries.ValueInt64())
	}
	if !(plan.DohMaxServerConnections.IsNull() || plan.DohMaxServerConnections.IsUnknown()) && (state == nil || !plan.DohMaxServerConnections.Equal(state.DohMaxServerConnections)) {
		body["doh-max-server-connections"] = client.FormatInt64(plan.DohMaxServerConnections.ValueInt64())
	}
	if !(plan.DohTimeout.IsNull() || plan.DohTimeout.IsUnknown()) && (state == nil || !plan.DohTimeout.Equal(state.DohTimeout)) {
		body["doh-timeout"] = plan.DohTimeout.ValueString()
	}
	if !(plan.MaxConcurrentQueries.IsNull() || plan.MaxConcurrentQueries.IsUnknown()) && (state == nil || !plan.MaxConcurrentQueries.Equal(state.MaxConcurrentQueries)) {
		body["max-concurrent-queries"] = client.FormatInt64(plan.MaxConcurrentQueries.ValueInt64())
	}
	if !(plan.MaxConcurrentTCPSessions.IsNull() || plan.MaxConcurrentTCPSessions.IsUnknown()) && (state == nil || !plan.MaxConcurrentTCPSessions.Equal(state.MaxConcurrentTCPSessions)) {
		body["max-concurrent-tcp-sessions"] = client.FormatInt64(plan.MaxConcurrentTCPSessions.ValueInt64())
	}
	if !(plan.MaxUDPPacketSize.IsNull() || plan.MaxUDPPacketSize.IsUnknown()) && (state == nil || !plan.MaxUDPPacketSize.Equal(state.MaxUDPPacketSize)) {
		body["max-udp-packet-size"] = client.FormatInt64(plan.MaxUDPPacketSize.ValueInt64())
	}
	if !(plan.MdnsRepeatIfaces.IsNull() || plan.MdnsRepeatIfaces.IsUnknown()) && (state == nil || !plan.MdnsRepeatIfaces.Equal(state.MdnsRepeatIfaces)) {
		body["mdns-repeat-ifaces"] = plan.MdnsRepeatIfaces.ValueString()
	}
	if !(plan.QueryServerTimeout.IsNull() || plan.QueryServerTimeout.IsUnknown()) && (state == nil || !plan.QueryServerTimeout.Equal(state.QueryServerTimeout)) {
		body["query-server-timeout"] = plan.QueryServerTimeout.ValueString()
	}
	if !(plan.QueryTotalTimeout.IsNull() || plan.QueryTotalTimeout.IsUnknown()) && (state == nil || !plan.QueryTotalTimeout.Equal(state.QueryTotalTimeout)) {
		body["query-total-timeout"] = plan.QueryTotalTimeout.ValueString()
	}
	if !(plan.Servers.IsNull() || plan.Servers.IsUnknown()) && (state == nil || !plan.Servers.Equal(state.Servers)) {
		body["servers"] = plan.Servers.ValueString()
	}
	if !(plan.UseDohServer.IsNull() || plan.UseDohServer.IsUnknown()) && (state == nil || !plan.UseDohServer.Equal(state.UseDohServer)) {
		body["use-doh-server"] = plan.UseDohServer.ValueString()
	}
	if !(plan.VerifyDohCert.IsNull() || plan.VerifyDohCert.IsUnknown()) && (state == nil || !plan.VerifyDohCert.Equal(state.VerifyDohCert)) {
		body["verify-doh-cert"] = client.FormatBool(plan.VerifyDohCert.ValueBool())
	}
	if !(plan.Vrf.IsNull() || plan.Vrf.IsUnknown()) && (state == nil || !plan.Vrf.Equal(state.Vrf)) {
		body["vrf"] = plan.Vrf.ValueString()
	}
	obj, err := c.SetSingleton(ctx, "/ip/dns", body)
	if err != nil {
		diags.AddError("Upsert /ip/dns failed", err.Error())
		return
	}
	iPDNSApply(ctx, obj, plan)
	plan.ID = types.StringValue(stateIDFor("/ip/dns", plan.Router))
}

func iPDNSApply(ctx context.Context, obj client.Object, m *IPDNSModel) {
	_ = ctx
	if v, ok := obj["address-list-extra-time"]; ok {
		if v != "" {
			m.AddressListExtraTime = newDurationValue(v)
		} else {
			m.AddressListExtraTime = newDurationNull()
		}
	}
	if v, ok := obj["allow-remote-requests"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.AllowRemoteRequests = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.AllowRemoteRequests = types.BoolValue(true)
		} else {
			m.AllowRemoteRequests = types.BoolNull()
		}
	}
	if v, ok := obj["cache-max-ttl"]; ok {
		if v != "" {
			m.CacheMaxTtl = newDurationValue(v)
		} else {
			m.CacheMaxTtl = newDurationNull()
		}
	}
	if v, ok := obj["cache-size"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.CacheSize = types.Int64Value(n)
		} else {
			m.CacheSize = types.Int64Null()
		}
	}
	if v, ok := obj["cache-used"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.CacheUsed = types.Int64Value(n)
		} else {
			m.CacheUsed = types.Int64Null()
		}
	}
	if v, ok := obj["doh-max-concurrent-queries"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.DohMaxConcurrentQueries = types.Int64Value(n)
		} else {
			m.DohMaxConcurrentQueries = types.Int64Null()
		}
	}
	if v, ok := obj["doh-max-server-connections"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.DohMaxServerConnections = types.Int64Value(n)
		} else {
			m.DohMaxServerConnections = types.Int64Null()
		}
	}
	if v, ok := obj["doh-timeout"]; ok {
		if v != "" {
			m.DohTimeout = newDurationValue(v)
		} else {
			m.DohTimeout = newDurationNull()
		}
	}
	if v, ok := obj["dynamic-servers"]; ok {
		if v != "" {
			m.DynamicServers = newCSVSetValue(v)
		} else {
			m.DynamicServers = newCSVSetNull()
		}
	}
	if v, ok := obj["max-concurrent-queries"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.MaxConcurrentQueries = types.Int64Value(n)
		} else {
			m.MaxConcurrentQueries = types.Int64Null()
		}
	}
	if v, ok := obj["max-concurrent-tcp-sessions"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.MaxConcurrentTCPSessions = types.Int64Value(n)
		} else {
			m.MaxConcurrentTCPSessions = types.Int64Null()
		}
	}
	if v, ok := obj["max-udp-packet-size"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.MaxUDPPacketSize = types.Int64Value(n)
		} else {
			m.MaxUDPPacketSize = types.Int64Null()
		}
	}
	if v, ok := obj["mdns-repeat-ifaces"]; ok {
		if v != "" {
			m.MdnsRepeatIfaces = newCSVSetValue(v)
		} else {
			m.MdnsRepeatIfaces = newCSVSetNull()
		}
	}
	if v, ok := obj["query-server-timeout"]; ok {
		if v != "" {
			m.QueryServerTimeout = newDurationValue(v)
		} else {
			m.QueryServerTimeout = newDurationNull()
		}
	}
	if v, ok := obj["query-total-timeout"]; ok {
		if v != "" {
			m.QueryTotalTimeout = newDurationValue(v)
		} else {
			m.QueryTotalTimeout = newDurationNull()
		}
	}
	if v, ok := obj["servers"]; ok {
		if v != "" {
			m.Servers = types.StringValue(v)
		} else {
			m.Servers = types.StringNull()
		}
	}
	if v, ok := obj["use-doh-server"]; ok {
		if v != "" {
			m.UseDohServer = types.StringValue(v)
		} else {
			m.UseDohServer = types.StringNull()
		}
	}
	if v, ok := obj["verify-doh-cert"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.VerifyDohCert = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.VerifyDohCert = types.BoolValue(true)
		} else {
			m.VerifyDohCert = types.BoolNull()
		}
	}
	if v, ok := obj["vrf"]; ok {
		if v != "" {
			m.Vrf = types.StringValue(v)
		} else {
			m.Vrf = types.StringNull()
		}
	}
}
