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
	_ resource.Resource                = &IPHotspotUserProfileResource{}
	_ resource.ResourceWithImportState = &IPHotspotUserProfileResource{}
)

type IPHotspotUserProfileResource struct {
	reg *client.Registry
}

type IPHotspotUserProfileModel struct {
	ID                types.String  `tfsdk:"id"`
	AddMACCookie      types.Bool    `tfsdk:"add_mac_cookie"`
	AddressList       csvSetValue   `tfsdk:"address_list"`
	Default           types.Bool    `tfsdk:"default"`
	IdleTimeout       types.String  `tfsdk:"idle_timeout"`
	KeepaliveTimeout  durationValue `tfsdk:"keepalive_timeout"`
	MACCookieTimeout  durationValue `tfsdk:"mac_cookie_timeout"`
	Name              types.String  `tfsdk:"name"`
	SharedUsers       types.String  `tfsdk:"shared_users"`
	StatusAutorefresh durationValue `tfsdk:"status_autorefresh"`
	TransparentProxy  types.Bool    `tfsdk:"transparent_proxy"`
	Router            types.String  `tfsdk:"router"`
}

func NewIPHotspotUserProfileResource() resource.Resource { return &IPHotspotUserProfileResource{} }

func (r *IPHotspotUserProfileResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ip_hotspot_user_profile"
}

func (r *IPHotspotUserProfileResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *IPHotspotUserProfileResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/ip/hotspot/user/profile` menu.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"add_mac_cookie": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `add-mac-cookie`.",
			},
			"address_list": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `address-list`.",
			},
			"default": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `default`.",
			},
			"idle_timeout": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `idle-timeout`.",
			},
			"keepalive_timeout": schema.StringAttribute{
				CustomType:  durationType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `keepalive-timeout`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"mac_cookie_timeout": schema.StringAttribute{
				CustomType:  durationType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `mac-cookie-timeout`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `name`.",
			},
			"shared_users": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "A number, or `unlimited`.",
			},
			"status_autorefresh": schema.StringAttribute{
				CustomType:  durationType{},
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `status-autorefresh`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"transparent_proxy": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `transparent-proxy`.",
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *IPHotspotUserProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan IPHotspotUserProfileModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.AddMACCookie.IsNull() || plan.AddMACCookie.IsUnknown()) {
		body["add-mac-cookie"] = client.FormatBool(plan.AddMACCookie.ValueBool())
	}
	if !(plan.AddressList.IsNull() || plan.AddressList.IsUnknown()) {
		body["address-list"] = plan.AddressList.ValueString()
	}
	if !(plan.IdleTimeout.IsNull() || plan.IdleTimeout.IsUnknown()) {
		body["idle-timeout"] = plan.IdleTimeout.ValueString()
	}
	if !(plan.KeepaliveTimeout.IsNull() || plan.KeepaliveTimeout.IsUnknown()) {
		body["keepalive-timeout"] = plan.KeepaliveTimeout.ValueString()
	}
	if !(plan.MACCookieTimeout.IsNull() || plan.MACCookieTimeout.IsUnknown()) {
		body["mac-cookie-timeout"] = plan.MACCookieTimeout.ValueString()
	}
	if !(plan.Name.IsNull() || plan.Name.IsUnknown()) {
		body["name"] = plan.Name.ValueString()
	}
	if !(plan.SharedUsers.IsNull() || plan.SharedUsers.IsUnknown()) {
		body["shared-users"] = plan.SharedUsers.ValueString()
	}
	if !(plan.StatusAutorefresh.IsNull() || plan.StatusAutorefresh.IsUnknown()) {
		body["status-autorefresh"] = plan.StatusAutorefresh.ValueString()
	}
	if !(plan.TransparentProxy.IsNull() || plan.TransparentProxy.IsUnknown()) {
		body["transparent-proxy"] = client.FormatBool(plan.TransparentProxy.ValueBool())
	}
	obj, err := c.Add(ctx, "/ip/hotspot/user/profile", body)
	if err != nil {
		resp.Diagnostics.AddError("Create /ip/hotspot/user/profile failed", err.Error())
		return
	}
	iPHotspotUserProfileApply(ctx, obj, &plan)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IPHotspotUserProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state IPHotspotUserProfileModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/ip/hotspot/user/profile", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /ip/hotspot/user/profile failed", err.Error())
		return
	}
	iPHotspotUserProfileApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *IPHotspotUserProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state IPHotspotUserProfileModel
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
	if !plan.AddMACCookie.Equal(state.AddMACCookie) && !plan.AddMACCookie.IsUnknown() {
		body["add-mac-cookie"] = client.FormatBool(plan.AddMACCookie.ValueBool())
	}
	if !plan.AddressList.Equal(state.AddressList) && !plan.AddressList.IsUnknown() {
		body["address-list"] = plan.AddressList.ValueString()
	}
	if !plan.IdleTimeout.Equal(state.IdleTimeout) && !plan.IdleTimeout.IsUnknown() {
		body["idle-timeout"] = plan.IdleTimeout.ValueString()
	}
	if !plan.KeepaliveTimeout.Equal(state.KeepaliveTimeout) && !plan.KeepaliveTimeout.IsUnknown() {
		body["keepalive-timeout"] = plan.KeepaliveTimeout.ValueString()
	}
	if !plan.MACCookieTimeout.Equal(state.MACCookieTimeout) && !plan.MACCookieTimeout.IsUnknown() {
		body["mac-cookie-timeout"] = plan.MACCookieTimeout.ValueString()
	}
	if !plan.Name.Equal(state.Name) && !plan.Name.IsUnknown() {
		body["name"] = plan.Name.ValueString()
	}
	if !plan.SharedUsers.Equal(state.SharedUsers) && !plan.SharedUsers.IsUnknown() {
		body["shared-users"] = plan.SharedUsers.ValueString()
	}
	if !plan.StatusAutorefresh.Equal(state.StatusAutorefresh) && !plan.StatusAutorefresh.IsUnknown() {
		body["status-autorefresh"] = plan.StatusAutorefresh.ValueString()
	}
	if !plan.TransparentProxy.Equal(state.TransparentProxy) && !plan.TransparentProxy.IsUnknown() {
		body["transparent-proxy"] = client.FormatBool(plan.TransparentProxy.ValueBool())
	}
	if len(body) > 0 {
		obj, err := c.Set(ctx, "/ip/hotspot/user/profile", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /ip/hotspot/user/profile failed", err.Error())
			return
		}
		iPHotspotUserProfileApply(ctx, obj, &plan)
	} else {
		plan.ID = state.ID
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *IPHotspotUserProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state IPHotspotUserProfileModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	if err := c.Remove(ctx, "/ip/hotspot/user/profile", state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete /ip/hotspot/user/profile failed", err.Error())
	}
}

func (r *IPHotspotUserProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
	rows, err := iPHotspotUserProfileLookupByNaturalKey(ctx, c, id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /ip/hotspot/user/profile matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

// iPHotspotUserProfileLookupByNaturalKey searches for a record whose natural
// keys match id. The strategy: try every key declared in the schema overlay's
// natural_keys list (or fall back to "name") with equality matching.
func iPHotspotUserProfileLookupByNaturalKey(ctx context.Context, c *client.Client, id string) ([]client.Object, error) {
	return lookupByNaturalKey(ctx, c, "/ip/hotspot/user/profile", id)
}

func iPHotspotUserProfileApply(ctx context.Context, obj client.Object, m *IPHotspotUserProfileModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if v, ok := obj["add-mac-cookie"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.AddMACCookie = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.AddMACCookie = types.BoolValue(true)
		} else {
			m.AddMACCookie = types.BoolNull()
		}
	}
	if v, ok := obj["address-list"]; ok {
		if v != "" {
			m.AddressList = newCSVSetValue(v)
		} else {
			m.AddressList = newCSVSetNull()
		}
	}
	if v, ok := obj["default"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Default = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Default = types.BoolValue(true)
		} else {
			m.Default = types.BoolNull()
		}
	}
	if v, ok := obj["idle-timeout"]; ok {
		if v != "" {
			m.IdleTimeout = types.StringValue(v)
		} else {
			m.IdleTimeout = types.StringNull()
		}
	}
	if v, ok := obj["keepalive-timeout"]; ok {
		if v != "" {
			m.KeepaliveTimeout = newDurationValue(v)
		} else {
			m.KeepaliveTimeout = newDurationNull()
		}
	}
	if v, ok := obj["mac-cookie-timeout"]; ok {
		if v != "" {
			m.MACCookieTimeout = newDurationValue(v)
		} else {
			m.MACCookieTimeout = newDurationNull()
		}
	}
	if v, ok := obj["name"]; ok {
		if v != "" {
			m.Name = types.StringValue(v)
		} else {
			m.Name = types.StringNull()
		}
	}
	if v, ok := obj["shared-users"]; ok {
		if v != "" {
			m.SharedUsers = types.StringValue(v)
		} else {
			m.SharedUsers = types.StringNull()
		}
	}
	if v, ok := obj["status-autorefresh"]; ok {
		if v != "" {
			m.StatusAutorefresh = newDurationValue(v)
		} else {
			m.StatusAutorefresh = newDurationNull()
		}
	}
	if v, ok := obj["transparent-proxy"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.TransparentProxy = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.TransparentProxy = types.BoolValue(true)
		} else {
			m.TransparentProxy = types.BoolNull()
		}
	}
}
