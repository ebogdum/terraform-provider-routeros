package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

type menuShape int

const (
	settingsMenu menuShape = iota
	fixedRowsMenu
	collectionMenu
)

type menuAttribute struct {
	wire     string
	isBool   bool
	reserved bool
}

// menuResource manages a menu whose attributes map one to one to RouterOS
// properties. Each instance is described by a small table instead of a file.
type menuResource struct {
	reg         *client.Registry
	typeName    string
	menu        string
	shape       menuShape
	description string
	attrs       []menuAttribute
}

func (a menuAttribute) name() string {
	n := strings.NewReplacer("-", "_", ".", "_").Replace(a.wire)
	if n[0] >= '0' && n[0] <= '9' {
		return "x" + n
	}
	return n
}

func (r *menuResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + r.typeName
}

func (r *menuResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *menuResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := map[string]schema.Attribute{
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
	}
	for _, a := range r.attrs {
		attrs[a.name()] = r.attribute(a)
	}
	resp.Schema = schema.Schema{Description: r.description, Attributes: attrs}
}

func (r *menuResource) attribute(a menuAttribute) schema.Attribute {
	desc := "RouterOS `" + a.wire + "`."
	if a.isBool {
		return schema.BoolAttribute{Optional: true, Computed: true, Description: desc}
	}
	if !a.reserved {
		return schema.StringAttribute{Optional: true, Computed: true, Description: desc}
	}
	s := schema.StringAttribute{Required: true, Description: desc}
	if r.shape == fixedRowsMenu {
		s.Description = "Existing row to manage, such as `ether1`. Changing it manages another row."
		s.PlanModifiers = []planmodifier.String{stringplanmodifier.RequiresReplace()}
	}
	return s
}

func (r *menuResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	router := attributeString(ctx, req.Plan, "router", &resp.Diagnostics)
	c := pickClient(r.reg, router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := r.body(ctx, req.Plan, nil, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	obj, err := r.write(ctx, c, "", body)
	if err != nil {
		resp.Diagnostics.AddError("Create "+r.menu+" failed", err.Error())
		return
	}
	resp.State.Raw = req.Plan.Raw
	r.store(ctx, obj, router, &resp.State, &resp.Diagnostics)
}

func (r *menuResource) write(ctx context.Context, c *client.Client, id string, body client.Object) (client.Object, error) {
	if r.shape == settingsMenu {
		return c.SetSingleton(ctx, r.menu, body)
	}
	if id != "" {
		return c.Set(ctx, r.menu, id, body)
	}
	if r.shape == collectionMenu {
		return c.Add(ctx, r.menu, body)
	}
	return adoptRow(ctx, c, r.menu, body)
}

func (r *menuResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	router := attributeString(ctx, req.State, "router", &resp.Diagnostics)
	id := attributeString(ctx, req.State, "id", &resp.Diagnostics)
	c := pickClient(r.reg, router, &resp.Diagnostics)
	if c == nil {
		return
	}
	var obj client.Object
	var err error
	if r.shape == settingsMenu {
		obj, err = c.GetSingleton(ctx, r.menu)
	} else {
		obj, err = c.GetByID(ctx, r.menu, id.ValueString())
	}
	if client.IsNotFound(err) && r.shape != settingsMenu {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read "+r.menu+" failed", err.Error())
		return
	}
	r.store(ctx, obj, router, &resp.State, &resp.Diagnostics)
}

func (r *menuResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	router := attributeString(ctx, req.Plan, "router", &resp.Diagnostics)
	id := attributeString(ctx, req.State, "id", &resp.Diagnostics)
	c := pickClient(r.reg, router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := r.body(ctx, req.Plan, &req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	obj, err := r.write(ctx, c, id.ValueString(), body)
	if err != nil {
		resp.Diagnostics.AddError("Update "+r.menu+" failed", err.Error())
		return
	}
	resp.State.Raw = req.Plan.Raw
	r.store(ctx, obj, router, &resp.State, &resp.Diagnostics)
}

func (r *menuResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.shape != collectionMenu {
		return
	}
	c := pickClient(r.reg, attributeString(ctx, req.State, "router", &resp.Diagnostics), &resp.Diagnostics)
	if c == nil {
		return
	}
	id := attributeString(ctx, req.State, "id", &resp.Diagnostics)
	if err := c.Remove(ctx, r.menu, id.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete "+r.menu+" failed", err.Error())
	}
}

func (r *menuResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	router, id := parseImportID(r.reg, req.ID)
	if r.shape == settingsMenu {
		if id != r.menu {
			router = id
		}
		id = stateIDFor(r.menu, types.StringValue(router))
	}
	if r.shape != settingsMenu && !strings.HasPrefix(id, "*") {
		id = r.lookup(ctx, router, id, &resp.Diagnostics)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("router"), router)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

func (r *menuResource) lookup(ctx context.Context, router, key string, diags *diag.Diagnostics) string {
	c := pickClient(r.reg, types.StringValue(router), diags)
	if c == nil {
		return ""
	}
	rows, err := lookupByNaturalKey(ctx, c, r.menu, key)
	switch {
	case err != nil:
		diags.AddError("Import lookup failed", err.Error())
	case len(rows) == 0:
		diags.AddError("Import not found", fmt.Sprintf("no %s matches %q", r.menu, key))
	case len(rows) > 1:
		diags.AddError("Import is ambiguous", ambiguousImport(key, rows))
	default:
		return rows[0][".id"]
	}
	return ""
}

func (r *menuResource) body(ctx context.Context, plan tfsdk.Plan, state *tfsdk.State, diags *diag.Diagnostics) client.Object {
	planned := attributesOf(plan.Raw, diags)
	body := client.Object{}
	for _, a := range r.attrs {
		v := planned[a.name()]
		if !hasValue(v) {
			continue
		}
		if state != nil && attributesOf(state.Raw, diags)[a.name()].Equal(v) {
			continue
		}
		body[a.wire] = scalarOf(v)
	}
	return body
}

func (r *menuResource) store(ctx context.Context, obj client.Object, router types.String, state *tfsdk.State, diags *diag.Diagnostics) {
	id := obj[".id"]
	if r.shape == settingsMenu {
		id = stateIDFor(r.menu, router)
	}
	diags.Append(state.SetAttribute(ctx, path.Root("id"), id)...)
	for _, a := range r.attrs {
		v, ok := obj[a.wire]
		if !ok {
			continue
		}
		if !a.isBool {
			diags.Append(state.SetAttribute(ctx, path.Root(a.name()), v)...)
			continue
		}
		b, err := client.ParseBool(v)
		if err != nil {
			diags.AddError("Unexpected value for "+a.wire, err.Error())
			continue
		}
		diags.Append(state.SetAttribute(ctx, path.Root(a.name()), b)...)
	}
}

type attributeGetter interface {
	GetAttribute(ctx context.Context, p path.Path, target any) diag.Diagnostics
}

func attributeString(ctx context.Context, from attributeGetter, name string, diags *diag.Diagnostics) types.String {
	var v types.String
	diags.Append(from.GetAttribute(ctx, path.Root(name), &v)...)
	return v
}
