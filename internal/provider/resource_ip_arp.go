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
	_ resource.Resource                = &IPARPResource{}
	_ resource.ResourceWithImportState = &IPARPResource{}
)

type IPARPResource struct {
	reg *client.Registry
}

type IPARPModel struct {
	ID         types.String `tfsdk:"id"`
	Address    types.String `tfsdk:"address"`
	BridgePort types.String `tfsdk:"bridge_port"`
	Comment    types.String `tfsdk:"comment"`
	Complete   types.Bool   `tfsdk:"complete"`
	DHCP       types.Bool   `tfsdk:"dhcp"`
	Disabled   types.Bool   `tfsdk:"disabled"`
	Dynamic    types.Bool   `tfsdk:"dynamic"`
	HostName   types.String `tfsdk:"host_name"`
	Interface  types.String `tfsdk:"interface"`
	Invalid    types.Bool   `tfsdk:"invalid"`
	IPAddress  types.String `tfsdk:"ip_address"`
	MACAddress macValue     `tfsdk:"mac_address"`
	MACPing    types.String `tfsdk:"mac_ping"`
	MACTelnet  types.String `tfsdk:"mac_telnet"`
	MakeStatic types.String `tfsdk:"make_static"`
	Ping       types.String `tfsdk:"ping"`
	Published  types.Bool   `tfsdk:"published"`
	Status     types.String `tfsdk:"status"`
	Telnet     types.String `tfsdk:"telnet"`
	Torch      types.String `tfsdk:"torch"`
	Vrf        types.String `tfsdk:"vrf"`
	Router     types.String `tfsdk:"router"`
}

func NewIPARPResource() resource.Resource { return &IPARPResource{} }

func (r *IPARPResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ip_arp"
}

func (r *IPARPResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *IPARPResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/ip/arp` menu.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"address": schema.StringAttribute{
				Required:    true,
				Description: "RouterOS `address`.",
				Validators:  []validator.String{schemautil.IsIP()},
			},
			"bridge_port": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `bridge-port`.",
			},
			"comment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Free-form comment.",
			},
			"complete": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `complete`.",
			},
			"dhcp": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `dhcp`.",
			},
			"disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the entry is disabled.",
			},
			"dynamic": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `dynamic`.",
			},
			"host_name": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `host-name`.",
			},
			"interface": schema.StringAttribute{
				Required:    true,
				Description: "RouterOS `interface`.",
			},
			"invalid": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `invalid`.",
			},
			"ip_address": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `ip-address`.",
				Validators:  []validator.String{schemautil.IsIP()},
			},
			"mac_address": schema.StringAttribute{
				CustomType:  macType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `mac-address`.",
				Validators:  []validator.String{schemautil.IsMAC()},
			},
			"mac_ping": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `mac-ping`.",
			},
			"mac_telnet": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `mac-telnet`.",
			},
			"make_static": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `make-static`.",
			},
			"ping": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `ping`.",
			},
			"published": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `published`.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `status`.",
			},
			"telnet": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `telnet`.",
			},
			"torch": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `torch`.",
			},
			"vrf": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `vrf`.",
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *IPARPResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan IPARPModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.Address.IsNull() || plan.Address.IsUnknown()) {
		body["address"] = plan.Address.ValueString()
	}
	if !(plan.Comment.IsNull() || plan.Comment.IsUnknown()) {
		body["comment"] = plan.Comment.ValueString()
	}
	if !(plan.Disabled.IsNull() || plan.Disabled.IsUnknown()) {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !(plan.Interface.IsNull() || plan.Interface.IsUnknown()) {
		body["interface"] = plan.Interface.ValueString()
	}
	if !(plan.MACAddress.IsNull() || plan.MACAddress.IsUnknown()) {
		body["mac-address"] = plan.MACAddress.ValueString()
	}
	if !(plan.Published.IsNull() || plan.Published.IsUnknown()) {
		body["published"] = client.FormatBool(plan.Published.ValueBool())
	}
	obj, err := c.Add(ctx, "/ip/arp", body)
	if err != nil {
		resp.Diagnostics.AddError("Create /ip/arp failed", err.Error())
		return
	}
	iPARPApply(ctx, obj, &plan)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IPARPResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state IPARPModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/ip/arp", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /ip/arp failed", err.Error())
		return
	}
	iPARPApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *IPARPResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state IPARPModel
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
	if !plan.Address.Equal(state.Address) && !plan.Address.IsUnknown() {
		body["address"] = plan.Address.ValueString()
	}
	if !plan.Comment.Equal(state.Comment) && !plan.Comment.IsUnknown() {
		body["comment"] = plan.Comment.ValueString()
	}
	if !plan.Disabled.Equal(state.Disabled) && !plan.Disabled.IsUnknown() {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !plan.Interface.Equal(state.Interface) && !plan.Interface.IsUnknown() {
		body["interface"] = plan.Interface.ValueString()
	}
	if !plan.MACAddress.Equal(state.MACAddress) && !plan.MACAddress.IsUnknown() {
		body["mac-address"] = plan.MACAddress.ValueString()
	}
	if !plan.Published.Equal(state.Published) && !plan.Published.IsUnknown() {
		body["published"] = client.FormatBool(plan.Published.ValueBool())
	}
	if len(body) > 0 {
		obj, err := c.Set(ctx, "/ip/arp", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /ip/arp failed", err.Error())
			return
		}
		iPARPApply(ctx, obj, &plan)
	} else {
		plan.ID = state.ID
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IPARPResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state IPARPModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	if err := c.Remove(ctx, "/ip/arp", state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete /ip/arp failed", err.Error())
	}
}

func (r *IPARPResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
	rows, err := iPARPLookupByNaturalKey(ctx, c, id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /ip/arp matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

// iPARPLookupByNaturalKey searches for a record whose natural
// keys match id. The strategy: try every key declared in the schema overlay's
// natural_keys list (or fall back to "name") with equality matching.
func iPARPLookupByNaturalKey(ctx context.Context, c *client.Client, id string) ([]client.Object, error) {
	return lookupByNaturalKey(ctx, c, "/ip/arp", id)
}

func iPARPApply(ctx context.Context, obj client.Object, m *IPARPModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if v, ok := obj["address"]; ok {
		if v != "" {
			m.Address = types.StringValue(v)
		} else {
			m.Address = types.StringNull()
		}
	}
	if v, ok := obj["bridge-port"]; ok {
		if v != "" {
			m.BridgePort = types.StringValue(v)
		} else {
			m.BridgePort = types.StringNull()
		}
	}
	if v, ok := obj["comment"]; ok {
		if v != "" {
			m.Comment = types.StringValue(v)
		} else {
			m.Comment = types.StringNull()
		}
	}
	if v, ok := obj["complete"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Complete = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Complete = types.BoolValue(true)
		} else {
			m.Complete = types.BoolNull()
		}
	}
	if v, ok := obj["dhcp"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.DHCP = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.DHCP = types.BoolValue(true)
		} else {
			m.DHCP = types.BoolNull()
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
	if v, ok := obj["dynamic"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Dynamic = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Dynamic = types.BoolValue(true)
		} else {
			m.Dynamic = types.BoolNull()
		}
	}
	if v, ok := obj["host-name"]; ok {
		if v != "" {
			m.HostName = types.StringValue(v)
		} else {
			m.HostName = types.StringNull()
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
	if v, ok := obj["ip-address"]; ok {
		if v != "" {
			m.IPAddress = types.StringValue(v)
		} else {
			m.IPAddress = types.StringNull()
		}
	}
	if v, ok := obj["mac-address"]; ok {
		if v != "" {
			m.MACAddress = newMACValue(v)
		} else {
			m.MACAddress = newMACNull()
		}
	}
	if v, ok := obj["mac-ping"]; ok {
		if v != "" {
			m.MACPing = types.StringValue(v)
		} else {
			m.MACPing = types.StringNull()
		}
	}
	if v, ok := obj["mac-telnet"]; ok {
		if v != "" {
			m.MACTelnet = types.StringValue(v)
		} else {
			m.MACTelnet = types.StringNull()
		}
	}
	if v, ok := obj["make-static"]; ok {
		if v != "" {
			m.MakeStatic = types.StringValue(v)
		} else {
			m.MakeStatic = types.StringNull()
		}
	}
	if v, ok := obj["ping"]; ok {
		if v != "" {
			m.Ping = types.StringValue(v)
		} else {
			m.Ping = types.StringNull()
		}
	}
	if v, ok := obj["published"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Published = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Published = types.BoolValue(true)
		} else {
			m.Published = types.BoolNull()
		}
	}
	if v, ok := obj["status"]; ok {
		if v != "" {
			m.Status = types.StringValue(v)
		} else {
			m.Status = types.StringNull()
		}
	}
	if v, ok := obj["telnet"]; ok {
		if v != "" {
			m.Telnet = types.StringValue(v)
		} else {
			m.Telnet = types.StringNull()
		}
	}
	if v, ok := obj["torch"]; ok {
		if v != "" {
			m.Torch = types.StringValue(v)
		} else {
			m.Torch = types.StringNull()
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
