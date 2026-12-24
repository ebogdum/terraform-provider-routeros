package provider

import (
	"context"
	"errors"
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
	_ resource.Resource                = &IPFirewallNATResource{}
	_ resource.ResourceWithImportState = &IPFirewallNATResource{}
)

type IPFirewallNATResource struct {
	reg *client.Registry
}

type IPFirewallNATModel struct {
	ID                      types.String `tfsdk:"id"`
	Tos                     types.String `tfsdk:"tos"`
	SocksifyService         types.String `tfsdk:"socksify_service"`
	Socks5Server            types.String `tfsdk:"socks5_server"`
	Socks5Port              types.String `tfsdk:"socks5_port"`
	RandomisePorts          types.String `tfsdk:"randomise_ports"`
	Action                  types.String `tfsdk:"action"`
	AddressList             types.String `tfsdk:"address_list"`
	AddressListTimeout      types.String `tfsdk:"address_list_timeout"`
	Bytes                   types.String `tfsdk:"bytes"`
	Chain                   types.String `tfsdk:"chain"`
	Comment                 types.String `tfsdk:"comment"`
	ConnectionBytes         types.String `tfsdk:"connection_bytes"`
	ConnectionLimit         types.String `tfsdk:"connection_limit"`
	ConnectionMark          types.String `tfsdk:"connection_mark"`
	ConnectionRate          types.String `tfsdk:"connection_rate"`
	ConnectionType          types.String `tfsdk:"connection_type"`
	Content                 types.String `tfsdk:"content"`
	Disabled                types.Bool   `tfsdk:"disabled"`
	Dscp                    types.String `tfsdk:"dscp"`
	DstAddress              types.String `tfsdk:"dst_address"`
	DstAddressList          types.String `tfsdk:"dst_address_list"`
	DstAddressType          csvSetValue  `tfsdk:"dst_address_type"`
	DstLimit                types.String `tfsdk:"dst_limit"`
	DstPort                 csvSetValue  `tfsdk:"dst_port"`
	Fragment                types.String `tfsdk:"fragment"`
	Hotspot                 types.String `tfsdk:"hotspot"`
	IcmpOptions             types.String `tfsdk:"icmp_options"`
	InBridgePort            types.String `tfsdk:"in_bridge_port"`
	InBridgePortList        types.String `tfsdk:"in_bridge_port_list"`
	InInterface             types.String `tfsdk:"in_interface"`
	InInterfaceList         types.String `tfsdk:"in_interface_list"`
	IngressPriority         types.String `tfsdk:"ingress_priority"`
	IpsecPolicy             types.String `tfsdk:"ipsec_policy"`
	Ipv4Options             types.String `tfsdk:"ipv4_options"`
	JumpTarget              types.String `tfsdk:"jump_target"`
	Layer7Protocol          types.String `tfsdk:"layer7_protocol"`
	Limit                   types.String `tfsdk:"limit"`
	Log                     types.String `tfsdk:"log"`
	LogPrefix               types.String `tfsdk:"log_prefix"`
	Nth                     types.String `tfsdk:"nth"`
	OutBridgePort           types.String `tfsdk:"out_bridge_port"`
	OutBridgePortList       types.String `tfsdk:"out_bridge_port_list"`
	OutInterface            types.String `tfsdk:"out_interface"`
	OutInterfaceList        types.String `tfsdk:"out_interface_list"`
	PacketMark              types.String `tfsdk:"packet_mark"`
	PacketSize              types.String `tfsdk:"packet_size"`
	Packets                 types.String `tfsdk:"packets"`
	PerConnectionClassifier types.String `tfsdk:"per_connection_classifier"`
	Port                    csvSetValue  `tfsdk:"port"`
	Priority                types.String `tfsdk:"priority"`
	Protocol                types.String `tfsdk:"protocol"`
	Psd                     types.String `tfsdk:"psd"`
	Random                  types.String `tfsdk:"random"`
	Realm                   types.String `tfsdk:"realm"`
	RoutingMark             types.String `tfsdk:"routing_mark"`
	SameNotByDst            types.String `tfsdk:"same_not_by_dst"`
	SrcAddress              types.String `tfsdk:"src_address"`
	SrcAddressList          types.String `tfsdk:"src_address_list"`
	SrcAddressType          csvSetValue  `tfsdk:"src_address_type"`
	SrcMACAddress           types.String `tfsdk:"src_mac_address"`
	SrcPort                 csvSetValue  `tfsdk:"src_port"`
	TCPMss                  types.String `tfsdk:"tcp_mss"`
	Time                    csvSetValue  `tfsdk:"time"`
	ToAddresses             types.String `tfsdk:"to_addresses"`
	ToPorts                 types.String `tfsdk:"to_ports"`
	Ttl                     types.String `tfsdk:"ttl"`
	Router                  types.String `tfsdk:"router"`
	Position                types.Int64  `tfsdk:"position"`
}

func NewIPFirewallNATResource() resource.Resource { return &IPFirewallNATResource{} }

func (r *IPFirewallNATResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ip_firewall_nat"
}

func (r *IPFirewallNATResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *IPFirewallNATResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/ip/firewall/nat` menu. `position` orders the rules of one apply. Use `routeros_rule_order` to fix the order of the whole chain. A rule that matches everything and drops or redirects it is refused unless `lockout_ack = true`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"tos": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `tos`.",
			},
			"socksify_service": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `socksify-service`.",
			},
			"socks5_server": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `socks5-server`.",
			},
			"socks5_port": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `socks5-port`.",
			},
			"randomise_ports": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `randomise-ports`.",
			},
			"action": schema.StringAttribute{
				Required:    true,
				Description: "RouterOS `action`.",
			},
			"address_list": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `address-list`.",
			},
			"address_list_timeout": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `address-list-timeout`.",
			},
			"bytes": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `bytes`.",
			},
			"chain": schema.StringAttribute{
				Required:    true,
				Description: "RouterOS `chain`.",
			},
			"comment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Free-form comment.",
			},
			"connection_bytes": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `connection-bytes`.",
			},
			"connection_limit": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `connection-limit`.",
			},
			"connection_mark": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `connection-mark`.",
			},
			"connection_rate": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `connection-rate`.",
			},
			"connection_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `connection-type`.",
			},
			"content": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `content`.",
			},
			"disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the entry is disabled.",
			},
			"dscp": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dscp`.",
			},
			"dst_address": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dst-address`.",
			},
			"dst_address_list": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dst-address-list`.",
			},
			"dst_address_type": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dst-address-type`.",
			},
			"dst_limit": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dst-limit`.",
			},
			"dst_port": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `dst-port`.",
			},
			"fragment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `fragment`.",
			},
			"hotspot": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `hotspot`.",
			},
			"icmp_options": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `icmp-options`.",
			},
			"in_bridge_port": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `in-bridge-port`.",
			},
			"in_bridge_port_list": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `in-bridge-port-list`.",
			},
			"in_interface": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `in-interface`.",
			},
			"in_interface_list": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `in-interface-list`.",
			},
			"ingress_priority": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `ingress-priority`.",
			},
			"ipsec_policy": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `ipsec-policy`.",
			},
			"ipv4_options": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `ipv4-options`.",
			},
			"jump_target": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `jump-target`.",
			},
			"layer7_protocol": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `layer7-protocol`.",
			},
			"limit": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `limit`.",
			},
			"log": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `log`.",
			},
			"log_prefix": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `log-prefix`.",
			},
			"nth": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `nth`.",
			},
			"out_bridge_port": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `out-bridge-port`.",
			},
			"out_bridge_port_list": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `out-bridge-port-list`.",
			},
			"out_interface": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `out-interface`.",
			},
			"out_interface_list": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `out-interface-list`.",
			},
			"packet_mark": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `packet-mark`.",
			},
			"packet_size": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `packet-size`.",
			},
			"packets": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `packets`.",
			},
			"per_connection_classifier": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `per-connection-classifier`.",
			},
			"port": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `port`.",
			},
			"priority": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `priority`.",
			},
			"protocol": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `protocol`.",
			},
			"psd": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `psd`.",
			},
			"random": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `random`.",
			},
			"realm": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `realm`.",
			},
			"routing_mark": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `routing-mark`.",
			},
			"same_not_by_dst": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `same-not-by-dst`.",
			},
			"src_address": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `src-address`.",
			},
			"src_address_list": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `src-address-list`.",
			},
			"src_address_type": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `src-address-type`.",
			},
			"src_mac_address": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `src-mac-address`.",
			},
			"src_port": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `src-port`.",
			},
			"tcp_mss": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `tcp-mss`.",
			},
			"time": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `time`.",
			},
			"to_addresses": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `to-addresses`.",
			},
			"to_ports": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `to-ports`.",
			},
			"ttl": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `ttl`.",
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
			"position": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Sort key among rules that also set `position` and are created or changed in the same apply. Lower goes first. Kept in Terraform state only. To fix the order of existing and new rules together, use `routeros_rule_order`.",
			},
		},
	}
}

func (r *IPFirewallNATResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan IPFirewallNATModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.Action.IsNull() || plan.Action.IsUnknown()) {
		body["action"] = plan.Action.ValueString()
	}
	if !(plan.AddressList.IsNull() || plan.AddressList.IsUnknown()) {
		body["address-list"] = plan.AddressList.ValueString()
	}
	if !(plan.AddressListTimeout.IsNull() || plan.AddressListTimeout.IsUnknown()) {
		body["address-list-timeout"] = plan.AddressListTimeout.ValueString()
	}
	if !(plan.Chain.IsNull() || plan.Chain.IsUnknown()) {
		body["chain"] = plan.Chain.ValueString()
	}
	if !(plan.Comment.IsNull() || plan.Comment.IsUnknown()) {
		body["comment"] = plan.Comment.ValueString()
	}
	if !(plan.ConnectionBytes.IsNull() || plan.ConnectionBytes.IsUnknown()) {
		body["connection-bytes"] = plan.ConnectionBytes.ValueString()
	}
	if !(plan.ConnectionLimit.IsNull() || plan.ConnectionLimit.IsUnknown()) {
		body["connection-limit"] = plan.ConnectionLimit.ValueString()
	}
	if !(plan.ConnectionMark.IsNull() || plan.ConnectionMark.IsUnknown()) {
		body["connection-mark"] = plan.ConnectionMark.ValueString()
	}
	if !(plan.ConnectionRate.IsNull() || plan.ConnectionRate.IsUnknown()) {
		body["connection-rate"] = plan.ConnectionRate.ValueString()
	}
	if !(plan.ConnectionType.IsNull() || plan.ConnectionType.IsUnknown()) {
		body["connection-type"] = plan.ConnectionType.ValueString()
	}
	if !(plan.Content.IsNull() || plan.Content.IsUnknown()) {
		body["content"] = plan.Content.ValueString()
	}
	if !(plan.Disabled.IsNull() || plan.Disabled.IsUnknown()) {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !(plan.Dscp.IsNull() || plan.Dscp.IsUnknown()) {
		body["dscp"] = plan.Dscp.ValueString()
	}
	if !(plan.DstAddress.IsNull() || plan.DstAddress.IsUnknown()) {
		body["dst-address"] = plan.DstAddress.ValueString()
	}
	if !(plan.DstAddressList.IsNull() || plan.DstAddressList.IsUnknown()) {
		body["dst-address-list"] = plan.DstAddressList.ValueString()
	}
	if !(plan.DstAddressType.IsNull() || plan.DstAddressType.IsUnknown()) {
		body["dst-address-type"] = plan.DstAddressType.ValueString()
	}
	if !(plan.DstLimit.IsNull() || plan.DstLimit.IsUnknown()) {
		body["dst-limit"] = plan.DstLimit.ValueString()
	}
	if !(plan.DstPort.IsNull() || plan.DstPort.IsUnknown()) {
		body["dst-port"] = plan.DstPort.ValueString()
	}
	if !(plan.Fragment.IsNull() || plan.Fragment.IsUnknown()) {
		body["fragment"] = plan.Fragment.ValueString()
	}
	if !(plan.Hotspot.IsNull() || plan.Hotspot.IsUnknown()) {
		body["hotspot"] = plan.Hotspot.ValueString()
	}
	if !(plan.IcmpOptions.IsNull() || plan.IcmpOptions.IsUnknown()) {
		body["icmp-options"] = plan.IcmpOptions.ValueString()
	}
	if !(plan.InBridgePort.IsNull() || plan.InBridgePort.IsUnknown()) {
		body["in-bridge-port"] = plan.InBridgePort.ValueString()
	}
	if !(plan.InBridgePortList.IsNull() || plan.InBridgePortList.IsUnknown()) {
		body["in-bridge-port-list"] = plan.InBridgePortList.ValueString()
	}
	if !(plan.InInterface.IsNull() || plan.InInterface.IsUnknown()) {
		body["in-interface"] = plan.InInterface.ValueString()
	}
	if !(plan.InInterfaceList.IsNull() || plan.InInterfaceList.IsUnknown()) {
		body["in-interface-list"] = plan.InInterfaceList.ValueString()
	}
	if !(plan.IngressPriority.IsNull() || plan.IngressPriority.IsUnknown()) {
		body["ingress-priority"] = plan.IngressPriority.ValueString()
	}
	if !(plan.IpsecPolicy.IsNull() || plan.IpsecPolicy.IsUnknown()) {
		body["ipsec-policy"] = plan.IpsecPolicy.ValueString()
	}
	if !(plan.Ipv4Options.IsNull() || plan.Ipv4Options.IsUnknown()) {
		body["ipv4-options"] = plan.Ipv4Options.ValueString()
	}
	if !(plan.JumpTarget.IsNull() || plan.JumpTarget.IsUnknown()) {
		body["jump-target"] = plan.JumpTarget.ValueString()
	}
	if !(plan.Layer7Protocol.IsNull() || plan.Layer7Protocol.IsUnknown()) {
		body["layer7-protocol"] = plan.Layer7Protocol.ValueString()
	}
	if !(plan.Limit.IsNull() || plan.Limit.IsUnknown()) {
		body["limit"] = plan.Limit.ValueString()
	}
	if !(plan.Log.IsNull() || plan.Log.IsUnknown()) {
		body["log"] = plan.Log.ValueString()
	}
	if !(plan.LogPrefix.IsNull() || plan.LogPrefix.IsUnknown()) {
		body["log-prefix"] = plan.LogPrefix.ValueString()
	}
	if !(plan.Nth.IsNull() || plan.Nth.IsUnknown()) {
		body["nth"] = plan.Nth.ValueString()
	}
	if !(plan.OutBridgePort.IsNull() || plan.OutBridgePort.IsUnknown()) {
		body["out-bridge-port"] = plan.OutBridgePort.ValueString()
	}
	if !(plan.OutBridgePortList.IsNull() || plan.OutBridgePortList.IsUnknown()) {
		body["out-bridge-port-list"] = plan.OutBridgePortList.ValueString()
	}
	if !(plan.OutInterface.IsNull() || plan.OutInterface.IsUnknown()) {
		body["out-interface"] = plan.OutInterface.ValueString()
	}
	if !(plan.OutInterfaceList.IsNull() || plan.OutInterfaceList.IsUnknown()) {
		body["out-interface-list"] = plan.OutInterfaceList.ValueString()
	}
	if !(plan.PacketMark.IsNull() || plan.PacketMark.IsUnknown()) {
		body["packet-mark"] = plan.PacketMark.ValueString()
	}
	if !(plan.PacketSize.IsNull() || plan.PacketSize.IsUnknown()) {
		body["packet-size"] = plan.PacketSize.ValueString()
	}
	if !(plan.PerConnectionClassifier.IsNull() || plan.PerConnectionClassifier.IsUnknown()) {
		body["per-connection-classifier"] = plan.PerConnectionClassifier.ValueString()
	}
	if !(plan.Port.IsNull() || plan.Port.IsUnknown()) {
		body["port"] = plan.Port.ValueString()
	}
	if !(plan.Priority.IsNull() || plan.Priority.IsUnknown()) {
		body["priority"] = plan.Priority.ValueString()
	}
	if !(plan.Protocol.IsNull() || plan.Protocol.IsUnknown()) {
		body["protocol"] = plan.Protocol.ValueString()
	}
	if !(plan.Psd.IsNull() || plan.Psd.IsUnknown()) {
		body["psd"] = plan.Psd.ValueString()
	}
	if !(plan.Random.IsNull() || plan.Random.IsUnknown()) {
		body["random"] = plan.Random.ValueString()
	}
	if !(plan.Realm.IsNull() || plan.Realm.IsUnknown()) {
		body["realm"] = plan.Realm.ValueString()
	}
	if !(plan.RoutingMark.IsNull() || plan.RoutingMark.IsUnknown()) {
		body["routing-mark"] = plan.RoutingMark.ValueString()
	}
	if !(plan.SameNotByDst.IsNull() || plan.SameNotByDst.IsUnknown()) {
		body["same-not-by-dst"] = plan.SameNotByDst.ValueString()
	}
	if !(plan.SrcAddress.IsNull() || plan.SrcAddress.IsUnknown()) {
		body["src-address"] = plan.SrcAddress.ValueString()
	}
	if !(plan.SrcAddressList.IsNull() || plan.SrcAddressList.IsUnknown()) {
		body["src-address-list"] = plan.SrcAddressList.ValueString()
	}
	if !(plan.SrcAddressType.IsNull() || plan.SrcAddressType.IsUnknown()) {
		body["src-address-type"] = plan.SrcAddressType.ValueString()
	}
	if !(plan.SrcMACAddress.IsNull() || plan.SrcMACAddress.IsUnknown()) {
		body["src-mac-address"] = plan.SrcMACAddress.ValueString()
	}
	if !(plan.SrcPort.IsNull() || plan.SrcPort.IsUnknown()) {
		body["src-port"] = plan.SrcPort.ValueString()
	}
	if !(plan.TCPMss.IsNull() || plan.TCPMss.IsUnknown()) {
		body["tcp-mss"] = plan.TCPMss.ValueString()
	}
	if !(plan.Time.IsNull() || plan.Time.IsUnknown()) {
		body["time"] = plan.Time.ValueString()
	}
	if !(plan.ToAddresses.IsNull() || plan.ToAddresses.IsUnknown()) {
		body["to-addresses"] = plan.ToAddresses.ValueString()
	}
	if !(plan.ToPorts.IsNull() || plan.ToPorts.IsUnknown()) {
		body["to-ports"] = plan.ToPorts.ValueString()
	}
	if !(plan.Ttl.IsNull() || plan.Ttl.IsUnknown()) {
		body["ttl"] = plan.Ttl.ValueString()
	}
	if !(plan.RandomisePorts.IsNull() || plan.RandomisePorts.IsUnknown()) {
		body["randomise-ports"] = plan.RandomisePorts.ValueString()
	}
	if !(plan.Socks5Port.IsNull() || plan.Socks5Port.IsUnknown()) {
		body["socks5-port"] = plan.Socks5Port.ValueString()
	}
	if !(plan.Socks5Server.IsNull() || plan.Socks5Server.IsUnknown()) {
		body["socks5-server"] = plan.Socks5Server.ValueString()
	}
	if !(plan.SocksifyService.IsNull() || plan.SocksifyService.IsUnknown()) {
		body["socksify-service"] = plan.SocksifyService.ValueString()
	}
	if !(plan.Tos.IsNull() || plan.Tos.IsUnknown()) {
		body["tos"] = plan.Tos.ValueString()
	}
	obj, err := c.Add(ctx, "/ip/firewall/nat", body)
	if err != nil {
		resp.Diagnostics.AddError("Create /ip/firewall/nat failed", err.Error())
		return
	}
	if !plan.Position.IsNull() && !plan.Position.IsUnknown() {
		r.reg.RegisterOrdered(plan.Router.ValueString(), "/ip/firewall/nat", obj[".id"], plan.Position.ValueInt64())
		snap := r.reg.OrderedSnapshot(plan.Router.ValueString(), "/ip/firewall/nat")
		if err := c.PlaceOrdered(ctx, "/ip/firewall/nat", obj[".id"], plan.Position.ValueInt64(), snap); errors.Is(err, client.ErrNoOrderedPeers) {
			warnUnplaced(&resp.Diagnostics, "/ip/firewall/nat", plan.Position.ValueInt64())
		} else if err != nil {
			// Resource exists on the device; write minimal state so Terraform
			// tracks it (and a future apply can repair the order or delete it)
			// instead of creating a duplicate.
			iPFirewallNATApply(ctx, obj, &plan)
			nullifyUnknownAttrs(&plan)
			plan.Position = types.Int64Null()
			resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
			resp.Diagnostics.AddError("Order /ip/firewall/nat failed", err.Error())
			return
		}
		reread, rerr := c.GetByID(ctx, "/ip/firewall/nat", obj[".id"])
		if rerr != nil {
			iPFirewallNATApply(ctx, obj, &plan)
			nullifyUnknownAttrs(&plan)
			resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
			resp.Diagnostics.AddError("Re-read after order failed", rerr.Error())
			return
		}
		obj = reread
	}
	iPFirewallNATApply(ctx, obj, &plan)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IPFirewallNATResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state IPFirewallNATModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/ip/firewall/nat", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /ip/firewall/nat failed", err.Error())
		return
	}
	iPFirewallNATApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *IPFirewallNATResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state IPFirewallNATModel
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
	if !plan.Action.Equal(state.Action) && !plan.Action.IsUnknown() {
		body["action"] = plan.Action.ValueString()
	}
	if !plan.AddressList.Equal(state.AddressList) && !plan.AddressList.IsUnknown() {
		body["address-list"] = plan.AddressList.ValueString()
	}
	if !plan.AddressListTimeout.Equal(state.AddressListTimeout) && !plan.AddressListTimeout.IsUnknown() {
		body["address-list-timeout"] = plan.AddressListTimeout.ValueString()
	}
	if !plan.Chain.Equal(state.Chain) && !plan.Chain.IsUnknown() {
		body["chain"] = plan.Chain.ValueString()
	}
	if !plan.Comment.Equal(state.Comment) && !plan.Comment.IsUnknown() {
		body["comment"] = plan.Comment.ValueString()
	}
	if !plan.ConnectionBytes.Equal(state.ConnectionBytes) && !plan.ConnectionBytes.IsUnknown() {
		body["connection-bytes"] = plan.ConnectionBytes.ValueString()
	}
	if !plan.ConnectionLimit.Equal(state.ConnectionLimit) && !plan.ConnectionLimit.IsUnknown() {
		body["connection-limit"] = plan.ConnectionLimit.ValueString()
	}
	if !plan.ConnectionMark.Equal(state.ConnectionMark) && !plan.ConnectionMark.IsUnknown() {
		body["connection-mark"] = plan.ConnectionMark.ValueString()
	}
	if !plan.ConnectionRate.Equal(state.ConnectionRate) && !plan.ConnectionRate.IsUnknown() {
		body["connection-rate"] = plan.ConnectionRate.ValueString()
	}
	if !plan.ConnectionType.Equal(state.ConnectionType) && !plan.ConnectionType.IsUnknown() {
		body["connection-type"] = plan.ConnectionType.ValueString()
	}
	if !plan.Content.Equal(state.Content) && !plan.Content.IsUnknown() {
		body["content"] = plan.Content.ValueString()
	}
	if !plan.Disabled.Equal(state.Disabled) && !plan.Disabled.IsUnknown() {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !plan.Dscp.Equal(state.Dscp) && !plan.Dscp.IsUnknown() {
		body["dscp"] = plan.Dscp.ValueString()
	}
	if !plan.DstAddress.Equal(state.DstAddress) && !plan.DstAddress.IsUnknown() {
		body["dst-address"] = plan.DstAddress.ValueString()
	}
	if !plan.DstAddressList.Equal(state.DstAddressList) && !plan.DstAddressList.IsUnknown() {
		body["dst-address-list"] = plan.DstAddressList.ValueString()
	}
	if !plan.DstAddressType.Equal(state.DstAddressType) && !plan.DstAddressType.IsUnknown() {
		body["dst-address-type"] = plan.DstAddressType.ValueString()
	}
	if !plan.DstLimit.Equal(state.DstLimit) && !plan.DstLimit.IsUnknown() {
		body["dst-limit"] = plan.DstLimit.ValueString()
	}
	if !plan.DstPort.Equal(state.DstPort) && !plan.DstPort.IsUnknown() {
		body["dst-port"] = plan.DstPort.ValueString()
	}
	if !plan.Fragment.Equal(state.Fragment) && !plan.Fragment.IsUnknown() {
		body["fragment"] = plan.Fragment.ValueString()
	}
	if !plan.Hotspot.Equal(state.Hotspot) && !plan.Hotspot.IsUnknown() {
		body["hotspot"] = plan.Hotspot.ValueString()
	}
	if !plan.IcmpOptions.Equal(state.IcmpOptions) && !plan.IcmpOptions.IsUnknown() {
		body["icmp-options"] = plan.IcmpOptions.ValueString()
	}
	if !plan.InBridgePort.Equal(state.InBridgePort) && !plan.InBridgePort.IsUnknown() {
		body["in-bridge-port"] = plan.InBridgePort.ValueString()
	}
	if !plan.InBridgePortList.Equal(state.InBridgePortList) && !plan.InBridgePortList.IsUnknown() {
		body["in-bridge-port-list"] = plan.InBridgePortList.ValueString()
	}
	if !plan.InInterface.Equal(state.InInterface) && !plan.InInterface.IsUnknown() {
		body["in-interface"] = plan.InInterface.ValueString()
	}
	if !plan.InInterfaceList.Equal(state.InInterfaceList) && !plan.InInterfaceList.IsUnknown() {
		body["in-interface-list"] = plan.InInterfaceList.ValueString()
	}
	if !plan.IngressPriority.Equal(state.IngressPriority) && !plan.IngressPriority.IsUnknown() {
		body["ingress-priority"] = plan.IngressPriority.ValueString()
	}
	if !plan.IpsecPolicy.Equal(state.IpsecPolicy) && !plan.IpsecPolicy.IsUnknown() {
		body["ipsec-policy"] = plan.IpsecPolicy.ValueString()
	}
	if !plan.Ipv4Options.Equal(state.Ipv4Options) && !plan.Ipv4Options.IsUnknown() {
		body["ipv4-options"] = plan.Ipv4Options.ValueString()
	}
	if !plan.JumpTarget.Equal(state.JumpTarget) && !plan.JumpTarget.IsUnknown() {
		body["jump-target"] = plan.JumpTarget.ValueString()
	}
	if !plan.Layer7Protocol.Equal(state.Layer7Protocol) && !plan.Layer7Protocol.IsUnknown() {
		body["layer7-protocol"] = plan.Layer7Protocol.ValueString()
	}
	if !plan.Limit.Equal(state.Limit) && !plan.Limit.IsUnknown() {
		body["limit"] = plan.Limit.ValueString()
	}
	if !plan.Log.Equal(state.Log) && !plan.Log.IsUnknown() {
		body["log"] = plan.Log.ValueString()
	}
	if !plan.LogPrefix.Equal(state.LogPrefix) && !plan.LogPrefix.IsUnknown() {
		body["log-prefix"] = plan.LogPrefix.ValueString()
	}
	if !plan.Nth.Equal(state.Nth) && !plan.Nth.IsUnknown() {
		body["nth"] = plan.Nth.ValueString()
	}
	if !plan.OutBridgePort.Equal(state.OutBridgePort) && !plan.OutBridgePort.IsUnknown() {
		body["out-bridge-port"] = plan.OutBridgePort.ValueString()
	}
	if !plan.OutBridgePortList.Equal(state.OutBridgePortList) && !plan.OutBridgePortList.IsUnknown() {
		body["out-bridge-port-list"] = plan.OutBridgePortList.ValueString()
	}
	if !plan.OutInterface.Equal(state.OutInterface) && !plan.OutInterface.IsUnknown() {
		body["out-interface"] = plan.OutInterface.ValueString()
	}
	if !plan.OutInterfaceList.Equal(state.OutInterfaceList) && !plan.OutInterfaceList.IsUnknown() {
		body["out-interface-list"] = plan.OutInterfaceList.ValueString()
	}
	if !plan.PacketMark.Equal(state.PacketMark) && !plan.PacketMark.IsUnknown() {
		body["packet-mark"] = plan.PacketMark.ValueString()
	}
	if !plan.PacketSize.Equal(state.PacketSize) && !plan.PacketSize.IsUnknown() {
		body["packet-size"] = plan.PacketSize.ValueString()
	}
	if !plan.PerConnectionClassifier.Equal(state.PerConnectionClassifier) && !plan.PerConnectionClassifier.IsUnknown() {
		body["per-connection-classifier"] = plan.PerConnectionClassifier.ValueString()
	}
	if !plan.Port.Equal(state.Port) && !plan.Port.IsUnknown() {
		body["port"] = plan.Port.ValueString()
	}
	if !plan.Priority.Equal(state.Priority) && !plan.Priority.IsUnknown() {
		body["priority"] = plan.Priority.ValueString()
	}
	if !plan.Protocol.Equal(state.Protocol) && !plan.Protocol.IsUnknown() {
		body["protocol"] = plan.Protocol.ValueString()
	}
	if !plan.Psd.Equal(state.Psd) && !plan.Psd.IsUnknown() {
		body["psd"] = plan.Psd.ValueString()
	}
	if !plan.Random.Equal(state.Random) && !plan.Random.IsUnknown() {
		body["random"] = plan.Random.ValueString()
	}
	if !plan.Realm.Equal(state.Realm) && !plan.Realm.IsUnknown() {
		body["realm"] = plan.Realm.ValueString()
	}
	if !plan.RoutingMark.Equal(state.RoutingMark) && !plan.RoutingMark.IsUnknown() {
		body["routing-mark"] = plan.RoutingMark.ValueString()
	}
	if !plan.SameNotByDst.Equal(state.SameNotByDst) && !plan.SameNotByDst.IsUnknown() {
		body["same-not-by-dst"] = plan.SameNotByDst.ValueString()
	}
	if !plan.SrcAddress.Equal(state.SrcAddress) && !plan.SrcAddress.IsUnknown() {
		body["src-address"] = plan.SrcAddress.ValueString()
	}
	if !plan.SrcAddressList.Equal(state.SrcAddressList) && !plan.SrcAddressList.IsUnknown() {
		body["src-address-list"] = plan.SrcAddressList.ValueString()
	}
	if !plan.SrcAddressType.Equal(state.SrcAddressType) && !plan.SrcAddressType.IsUnknown() {
		body["src-address-type"] = plan.SrcAddressType.ValueString()
	}
	if !plan.SrcMACAddress.Equal(state.SrcMACAddress) && !plan.SrcMACAddress.IsUnknown() {
		body["src-mac-address"] = plan.SrcMACAddress.ValueString()
	}
	if !plan.SrcPort.Equal(state.SrcPort) && !plan.SrcPort.IsUnknown() {
		body["src-port"] = plan.SrcPort.ValueString()
	}
	if !plan.TCPMss.Equal(state.TCPMss) && !plan.TCPMss.IsUnknown() {
		body["tcp-mss"] = plan.TCPMss.ValueString()
	}
	if !plan.Time.Equal(state.Time) && !plan.Time.IsUnknown() {
		body["time"] = plan.Time.ValueString()
	}
	if !plan.ToAddresses.Equal(state.ToAddresses) && !plan.ToAddresses.IsUnknown() {
		body["to-addresses"] = plan.ToAddresses.ValueString()
	}
	if !plan.ToPorts.Equal(state.ToPorts) && !plan.ToPorts.IsUnknown() {
		body["to-ports"] = plan.ToPorts.ValueString()
	}
	if !plan.Ttl.Equal(state.Ttl) && !plan.Ttl.IsUnknown() {
		body["ttl"] = plan.Ttl.ValueString()
	}
	if !plan.RandomisePorts.Equal(state.RandomisePorts) && !plan.RandomisePorts.IsUnknown() {
		body["randomise-ports"] = plan.RandomisePorts.ValueString()
	}
	if !plan.Socks5Port.Equal(state.Socks5Port) && !plan.Socks5Port.IsUnknown() {
		body["socks5-port"] = plan.Socks5Port.ValueString()
	}
	if !plan.Socks5Server.Equal(state.Socks5Server) && !plan.Socks5Server.IsUnknown() {
		body["socks5-server"] = plan.Socks5Server.ValueString()
	}
	if !plan.SocksifyService.Equal(state.SocksifyService) && !plan.SocksifyService.IsUnknown() {
		body["socksify-service"] = plan.SocksifyService.ValueString()
	}
	if !plan.Tos.Equal(state.Tos) && !plan.Tos.IsUnknown() {
		body["tos"] = plan.Tos.ValueString()
	}
	if !plan.Comment.Equal(state.Comment) && !plan.Comment.IsUnknown() {
		body["comment"] = plan.Comment.ValueString()
	}
	if len(body) > 0 {
		obj, err := c.Set(ctx, "/ip/firewall/nat", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /ip/firewall/nat failed", err.Error())
			return
		}
		iPFirewallNATApply(ctx, obj, &plan)
	} else {
		plan.ID = state.ID
	}
	if !plan.Position.IsNull() && !plan.Position.IsUnknown() {
		r.reg.RegisterOrdered(plan.Router.ValueString(), "/ip/firewall/nat", plan.ID.ValueString(), plan.Position.ValueInt64())
		if !plan.Position.Equal(state.Position) {
			snap := r.reg.OrderedSnapshot(plan.Router.ValueString(), "/ip/firewall/nat")
			if err := c.PlaceOrdered(ctx, "/ip/firewall/nat", plan.ID.ValueString(), plan.Position.ValueInt64(), snap); errors.Is(err, client.ErrNoOrderedPeers) {
				warnUnplaced(&resp.Diagnostics, "/ip/firewall/nat", plan.Position.ValueInt64())
			} else if err != nil {
				plan.Position = state.Position
				nullifyUnknownAttrs(&plan)
				resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
				resp.Diagnostics.AddError("Order /ip/firewall/nat failed", err.Error())
				return
			}
		}
	} else {
		r.reg.UnregisterOrdered(plan.Router.ValueString(), "/ip/firewall/nat", plan.ID.ValueString())
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IPFirewallNATResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state IPFirewallNATModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	if err := c.Remove(ctx, "/ip/firewall/nat", state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete /ip/firewall/nat failed", err.Error())
	}
	r.reg.UnregisterOrdered(state.Router.ValueString(), "/ip/firewall/nat", state.ID.ValueString())
}

func (r *IPFirewallNATResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
	rows, err := iPFirewallNATLookupByNaturalKey(ctx, c, id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /ip/firewall/nat matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

// iPFirewallNATLookupByNaturalKey searches for a record whose natural
// keys match id. The strategy: try every key declared in the schema overlay's
// natural_keys list (or fall back to "name") with equality matching.
func iPFirewallNATLookupByNaturalKey(ctx context.Context, c *client.Client, id string) ([]client.Object, error) {
	return lookupByNaturalKey(ctx, c, "/ip/firewall/nat", id)
}

func iPFirewallNATApply(ctx context.Context, obj client.Object, m *IPFirewallNATModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if v, ok := obj["tos"]; ok && v != "" {
		m.Tos = types.StringValue(v)
	} else {
		m.Tos = types.StringNull()
	}
	if v, ok := obj["socksify-service"]; ok && v != "" {
		m.SocksifyService = types.StringValue(v)
	} else {
		m.SocksifyService = types.StringNull()
	}
	if v, ok := obj["socks5-server"]; ok && v != "" {
		m.Socks5Server = types.StringValue(v)
	} else {
		m.Socks5Server = types.StringNull()
	}
	if v, ok := obj["socks5-port"]; ok && v != "" {
		m.Socks5Port = types.StringValue(v)
	} else {
		m.Socks5Port = types.StringNull()
	}
	if v, ok := obj["randomise-ports"]; ok && v != "" {
		m.RandomisePorts = types.StringValue(v)
	} else {
		m.RandomisePorts = types.StringNull()
	}
	if m.Position.IsUnknown() {
		m.Position = types.Int64Null()
	}
	if v, ok := obj["action"]; ok {
		if v != "" {
			m.Action = types.StringValue(v)
		} else {
			m.Action = types.StringNull()
		}
	}
	if v, ok := obj["address-list"]; ok {
		if v != "" {
			m.AddressList = types.StringValue(v)
		} else {
			m.AddressList = types.StringNull()
		}
	}
	if v, ok := obj["address-list-timeout"]; ok {
		if v != "" {
			m.AddressListTimeout = types.StringValue(v)
		} else {
			m.AddressListTimeout = types.StringNull()
		}
	}
	if v, ok := obj["bytes"]; ok {
		if v != "" {
			m.Bytes = types.StringValue(v)
		} else {
			m.Bytes = types.StringNull()
		}
	}
	if v, ok := obj["chain"]; ok {
		if v != "" {
			m.Chain = types.StringValue(v)
		} else {
			m.Chain = types.StringNull()
		}
	}
	if v, ok := obj["comment"]; ok {
		if v != "" {
			m.Comment = types.StringValue(v)
		} else {
			m.Comment = types.StringNull()
		}
	}
	if v, ok := obj["connection-bytes"]; ok {
		if v != "" {
			m.ConnectionBytes = types.StringValue(v)
		} else {
			m.ConnectionBytes = types.StringNull()
		}
	}
	if v, ok := obj["connection-limit"]; ok {
		if v != "" {
			m.ConnectionLimit = types.StringValue(v)
		} else {
			m.ConnectionLimit = types.StringNull()
		}
	}
	if v, ok := obj["connection-mark"]; ok {
		if v != "" {
			m.ConnectionMark = types.StringValue(v)
		} else {
			m.ConnectionMark = types.StringNull()
		}
	}
	if v, ok := obj["connection-rate"]; ok {
		if v != "" {
			m.ConnectionRate = types.StringValue(v)
		} else {
			m.ConnectionRate = types.StringNull()
		}
	}
	if v, ok := obj["connection-type"]; ok {
		if v != "" {
			m.ConnectionType = types.StringValue(v)
		} else {
			m.ConnectionType = types.StringNull()
		}
	}
	if v, ok := obj["content"]; ok {
		if v != "" {
			m.Content = types.StringValue(v)
		} else {
			m.Content = types.StringNull()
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
	if v, ok := obj["dscp"]; ok {
		if v != "" {
			m.Dscp = types.StringValue(v)
		} else {
			m.Dscp = types.StringNull()
		}
	}
	if v, ok := obj["dst-address"]; ok {
		if v != "" {
			m.DstAddress = types.StringValue(v)
		} else {
			m.DstAddress = types.StringNull()
		}
	}
	if v, ok := obj["dst-address-list"]; ok {
		if v != "" {
			m.DstAddressList = types.StringValue(v)
		} else {
			m.DstAddressList = types.StringNull()
		}
	}
	if v, ok := obj["dst-address-type"]; ok {
		if v != "" {
			m.DstAddressType = newCSVSetValue(v)
		} else {
			m.DstAddressType = newCSVSetNull()
		}
	}
	if v, ok := obj["dst-limit"]; ok {
		if v != "" {
			m.DstLimit = types.StringValue(v)
		} else {
			m.DstLimit = types.StringNull()
		}
	}
	if v, ok := obj["dst-port"]; ok {
		if v != "" {
			m.DstPort = newCSVSetValue(v)
		} else {
			m.DstPort = newCSVSetNull()
		}
	}
	if v, ok := obj["fragment"]; ok {
		if v != "" {
			m.Fragment = types.StringValue(v)
		} else {
			m.Fragment = types.StringNull()
		}
	}
	if v, ok := obj["hotspot"]; ok {
		if v != "" {
			m.Hotspot = types.StringValue(v)
		} else {
			m.Hotspot = types.StringNull()
		}
	}
	if v, ok := obj["icmp-options"]; ok {
		if v != "" {
			m.IcmpOptions = types.StringValue(v)
		} else {
			m.IcmpOptions = types.StringNull()
		}
	}
	if v, ok := obj["in-bridge-port"]; ok {
		if v != "" {
			m.InBridgePort = types.StringValue(v)
		} else {
			m.InBridgePort = types.StringNull()
		}
	}
	if v, ok := obj["in-bridge-port-list"]; ok {
		if v != "" {
			m.InBridgePortList = types.StringValue(v)
		} else {
			m.InBridgePortList = types.StringNull()
		}
	}
	if v, ok := obj["in-interface"]; ok {
		if v != "" {
			m.InInterface = types.StringValue(v)
		} else {
			m.InInterface = types.StringNull()
		}
	}
	if v, ok := obj["in-interface-list"]; ok {
		if v != "" {
			m.InInterfaceList = types.StringValue(v)
		} else {
			m.InInterfaceList = types.StringNull()
		}
	}
	if v, ok := obj["ingress-priority"]; ok {
		if v != "" {
			m.IngressPriority = types.StringValue(v)
		} else {
			m.IngressPriority = types.StringNull()
		}
	}
	if v, ok := obj["ipsec-policy"]; ok {
		if v != "" {
			m.IpsecPolicy = types.StringValue(v)
		} else {
			m.IpsecPolicy = types.StringNull()
		}
	}
	if v, ok := obj["ipv4-options"]; ok {
		if v != "" {
			m.Ipv4Options = types.StringValue(v)
		} else {
			m.Ipv4Options = types.StringNull()
		}
	}
	if v, ok := obj["jump-target"]; ok {
		if v != "" {
			m.JumpTarget = types.StringValue(v)
		} else {
			m.JumpTarget = types.StringNull()
		}
	}
	if v, ok := obj["layer7-protocol"]; ok {
		if v != "" {
			m.Layer7Protocol = types.StringValue(v)
		} else {
			m.Layer7Protocol = types.StringNull()
		}
	}
	if v, ok := obj["limit"]; ok {
		if v != "" {
			m.Limit = types.StringValue(v)
		} else {
			m.Limit = types.StringNull()
		}
	}
	if v, ok := obj["log"]; ok {
		if v != "" {
			m.Log = types.StringValue(v)
		} else {
			m.Log = types.StringNull()
		}
	}
	if v, ok := obj["log-prefix"]; ok {
		if v != "" {
			m.LogPrefix = types.StringValue(v)
		} else {
			m.LogPrefix = types.StringNull()
		}
	}
	if v, ok := obj["nth"]; ok {
		if v != "" {
			m.Nth = types.StringValue(v)
		} else {
			m.Nth = types.StringNull()
		}
	}
	if v, ok := obj["out-bridge-port"]; ok {
		if v != "" {
			m.OutBridgePort = types.StringValue(v)
		} else {
			m.OutBridgePort = types.StringNull()
		}
	}
	if v, ok := obj["out-bridge-port-list"]; ok {
		if v != "" {
			m.OutBridgePortList = types.StringValue(v)
		} else {
			m.OutBridgePortList = types.StringNull()
		}
	}
	if v, ok := obj["out-interface"]; ok {
		if v != "" {
			m.OutInterface = types.StringValue(v)
		} else {
			m.OutInterface = types.StringNull()
		}
	}
	if v, ok := obj["out-interface-list"]; ok {
		if v != "" {
			m.OutInterfaceList = types.StringValue(v)
		} else {
			m.OutInterfaceList = types.StringNull()
		}
	}
	if v, ok := obj["packet-mark"]; ok {
		if v != "" {
			m.PacketMark = types.StringValue(v)
		} else {
			m.PacketMark = types.StringNull()
		}
	}
	if v, ok := obj["packet-size"]; ok {
		if v != "" {
			m.PacketSize = types.StringValue(v)
		} else {
			m.PacketSize = types.StringNull()
		}
	}
	if v, ok := obj["packets"]; ok {
		if v != "" {
			m.Packets = types.StringValue(v)
		} else {
			m.Packets = types.StringNull()
		}
	}
	if v, ok := obj["per-connection-classifier"]; ok {
		if v != "" {
			m.PerConnectionClassifier = types.StringValue(v)
		} else {
			m.PerConnectionClassifier = types.StringNull()
		}
	}
	if v, ok := obj["port"]; ok {
		if v != "" {
			m.Port = newCSVSetValue(v)
		} else {
			m.Port = newCSVSetNull()
		}
	}
	if v, ok := obj["priority"]; ok {
		if v != "" {
			m.Priority = types.StringValue(v)
		} else {
			m.Priority = types.StringNull()
		}
	}
	if v, ok := obj["protocol"]; ok {
		if v != "" {
			m.Protocol = types.StringValue(v)
		} else {
			m.Protocol = types.StringNull()
		}
	}
	if v, ok := obj["psd"]; ok {
		if v != "" {
			m.Psd = types.StringValue(v)
		} else {
			m.Psd = types.StringNull()
		}
	}
	if v, ok := obj["random"]; ok {
		if v != "" {
			m.Random = types.StringValue(v)
		} else {
			m.Random = types.StringNull()
		}
	}
	if v, ok := obj["realm"]; ok {
		if v != "" {
			m.Realm = types.StringValue(v)
		} else {
			m.Realm = types.StringNull()
		}
	}
	if v, ok := obj["routing-mark"]; ok {
		if v != "" {
			m.RoutingMark = types.StringValue(v)
		} else {
			m.RoutingMark = types.StringNull()
		}
	}
	if v, ok := obj["same-not-by-dst"]; ok {
		if v != "" {
			m.SameNotByDst = types.StringValue(v)
		} else {
			m.SameNotByDst = types.StringNull()
		}
	}
	if v, ok := obj["src-address"]; ok {
		if v != "" {
			m.SrcAddress = types.StringValue(v)
		} else {
			m.SrcAddress = types.StringNull()
		}
	}
	if v, ok := obj["src-address-list"]; ok {
		if v != "" {
			m.SrcAddressList = types.StringValue(v)
		} else {
			m.SrcAddressList = types.StringNull()
		}
	}
	if v, ok := obj["src-address-type"]; ok {
		if v != "" {
			m.SrcAddressType = newCSVSetValue(v)
		} else {
			m.SrcAddressType = newCSVSetNull()
		}
	}
	if v, ok := obj["src-mac-address"]; ok {
		if v != "" {
			m.SrcMACAddress = types.StringValue(v)
		} else {
			m.SrcMACAddress = types.StringNull()
		}
	}
	if v, ok := obj["src-port"]; ok {
		if v != "" {
			m.SrcPort = newCSVSetValue(v)
		} else {
			m.SrcPort = newCSVSetNull()
		}
	}
	if v, ok := obj["tcp-mss"]; ok {
		if v != "" {
			m.TCPMss = types.StringValue(v)
		} else {
			m.TCPMss = types.StringNull()
		}
	}
	if v, ok := obj["time"]; ok {
		if v != "" {
			m.Time = newCSVSetValue(v)
		} else {
			m.Time = newCSVSetNull()
		}
	} else {
		m.Time = newCSVSetNull()
	}
	if v, ok := obj["to-addresses"]; ok {
		if v != "" {
			m.ToAddresses = types.StringValue(v)
		} else {
			m.ToAddresses = types.StringNull()
		}
	}
	if v, ok := obj["to-ports"]; ok {
		if v != "" {
			m.ToPorts = types.StringValue(v)
		} else {
			m.ToPorts = types.StringNull()
		}
	}
	if v, ok := obj["ttl"]; ok {
		if v != "" {
			m.Ttl = types.StringValue(v)
		} else {
			m.Ttl = types.StringNull()
		}
	}
}
