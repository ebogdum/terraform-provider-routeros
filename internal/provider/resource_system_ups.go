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
	_ resource.Resource                = &SystemUpsResource{}
	_ resource.ResourceWithImportState = &SystemUpsResource{}
)

type SystemUpsResource struct {
	reg *client.Registry
}

type SystemUpsModel struct {
	ID                    types.String  `tfsdk:"id"`
	AlarmSetting          types.String  `tfsdk:"alarm_setting"`
	BatteryCharge         types.Int64   `tfsdk:"battery_charge"`
	BatteryVoltage        types.String  `tfsdk:"battery_voltage"`
	Beep                  types.String  `tfsdk:"beep"`
	CheckCapabilities     types.String  `tfsdk:"check_capabilities"`
	Comment               types.String  `tfsdk:"comment"`
	Disabled              types.Bool    `tfsdk:"disabled"`
	Frequency             types.Int64   `tfsdk:"frequency"`
	Invalid               types.Bool    `tfsdk:"invalid"`
	LineVoltage           types.String  `tfsdk:"line_voltage"`
	Load                  types.Int64   `tfsdk:"load"`
	LowBattery            types.Bool    `tfsdk:"low_battery"`
	ManufactureDate       types.String  `tfsdk:"manufacture_date"`
	MinRuntime            types.String  `tfsdk:"min_runtime"`
	Model                 types.String  `tfsdk:"model"`
	Name                  types.String  `tfsdk:"name"`
	NominalBatteryVoltage types.Int64   `tfsdk:"nominal_battery_voltage"`
	OfflineAfter          durationValue `tfsdk:"offline_after"`
	OfflineTime           types.String  `tfsdk:"offline_time"`
	OnBattery             types.Bool    `tfsdk:"on_battery"`
	OnLine                types.Bool    `tfsdk:"on_line"`
	OuputVoltage          types.String  `tfsdk:"ouput_voltage"`
	Overload              types.Bool    `tfsdk:"overload"`
	Port                  csvSetValue   `tfsdk:"port"`
	ReplaceBattery        types.Bool    `tfsdk:"replace_battery"`
	RunTimeLeft           durationValue `tfsdk:"run_time_left"`
	SerialNumber          types.String  `tfsdk:"serial_number"`
	SmartBoost            types.Bool    `tfsdk:"smart_boost"`
	SmartTrim             types.Bool    `tfsdk:"smart_trim"`
	Temperature           types.String  `tfsdk:"temperature"`
	TransferCause         types.String  `tfsdk:"transfer_cause"`
	Version               types.String  `tfsdk:"version"`
	Router                types.String  `tfsdk:"router"`
}

func NewSystemUpsResource() resource.Resource { return &SystemUpsResource{} }

func (r *SystemUpsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_ups"
}

func (r *SystemUpsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *SystemUpsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/system/ups` menu.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"alarm_setting": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "UPS sound alarm setting: delayed - alarm is delayed to the on-battery event immediate - alarm immediately after the on-battery event low-battery - alarm only when the battery is low none - do not alarm",
				Validators:  []validator.String{schemautil.OneOf([]string{"immediate", "delayed", "low-battery", "none"}...)},
			},
			"battery_charge": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `battery-charge`.",
			},
			"battery_voltage": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `battery-voltage`.",
			},
			"beep": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `beep`.",
			},
			"check_capabilities": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to check UPS capabilities before reading information. Disabling it can fix compatibility issues with some UPS models. (Applies to RouterOS version 6, implemented since v6.17)",
			},
			"comment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Free-form comment.",
			},
			"disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the entry is disabled.",
			},
			"frequency": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `frequency`.",
			},
			"invalid": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `invalid`.",
			},
			"line_voltage": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `line-voltage`.",
			},
			"load": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `load`.",
			},
			"low_battery": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `low-battery`.",
			},
			"manufacture_date": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `manufacture-date`.",
			},
			"min_runtime": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Minimal run time remaining. After a 'utility' failure, the router will monitor the runtime-left value. When the value reaches the min-runtime value, the router will go to hibernate mode. never - the router will go to hibernate mode when the \"battery low\" signal is sent indicating that the battery power is below 10% 0s - the router will continue to work as long as the battery is supplying sufficient voltage",
			},
			"model": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `model`.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `name`.",
			},
			"nominal_battery_voltage": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `nominal-battery-voltage`.",
			},
			"offline_after": schema.StringAttribute{
				CustomType:  durationType{},
				Computed:    true,
				Description: "RouterOS `offline-after`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"offline_time": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "How long to work on batteries. The router waits that amount of time and then goes into hibernate mode until the UPS reports that the 'utility' power is back 0s - the router will go into hibernate mode according to the min-runtime setting. In this case, the router will wait until the UPS reports that the battery power is below 10%",
			},
			"on_battery": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `on-battery`.",
			},
			"on_line": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `on-line`.",
			},
			"ouput_voltage": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `ouput-voltage`.",
			},
			"overload": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `overload`.",
			},
			"port": schema.StringAttribute{
				CustomType:  csvSetType{},
				Optional:    true,
				Computed:    true,
				Description: "Communication port of the router.",
			},
			"replace_battery": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `replace-battery`.",
			},
			"run_time_left": schema.StringAttribute{
				CustomType:  durationType{},
				Computed:    true,
				Description: "RouterOS `run-time-left`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"serial_number": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `serial-number`.",
			},
			"smart_boost": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `smart-boost`.",
			},
			"smart_trim": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `smart-trim`.",
			},
			"temperature": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `temperature`.",
			},
			"transfer_cause": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `transfer-cause`.",
			},
			"version": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `version`.",
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *SystemUpsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SystemUpsModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.AlarmSetting.IsNull() || plan.AlarmSetting.IsUnknown()) {
		body["alarm-setting"] = plan.AlarmSetting.ValueString()
	}
	if !(plan.Beep.IsNull() || plan.Beep.IsUnknown()) {
		body["beep"] = plan.Beep.ValueString()
	}
	if !(plan.CheckCapabilities.IsNull() || plan.CheckCapabilities.IsUnknown()) {
		body["check-capabilities"] = plan.CheckCapabilities.ValueString()
	}
	if !(plan.Comment.IsNull() || plan.Comment.IsUnknown()) {
		body["comment"] = plan.Comment.ValueString()
	}
	if !(plan.Disabled.IsNull() || plan.Disabled.IsUnknown()) {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !(plan.MinRuntime.IsNull() || plan.MinRuntime.IsUnknown()) {
		body["min-runtime"] = plan.MinRuntime.ValueString()
	}
	if !(plan.Name.IsNull() || plan.Name.IsUnknown()) {
		body["name"] = plan.Name.ValueString()
	}
	if !(plan.OfflineTime.IsNull() || plan.OfflineTime.IsUnknown()) {
		body["offline-time"] = plan.OfflineTime.ValueString()
	}
	if !(plan.Port.IsNull() || plan.Port.IsUnknown()) {
		body["port"] = plan.Port.ValueString()
	}
	obj, err := c.Add(ctx, "/system/ups", body)
	if err != nil {
		resp.Diagnostics.AddError("Create /system/ups failed", err.Error())
		return
	}
	systemUpsApply(ctx, obj, &plan)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *SystemUpsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SystemUpsModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/system/ups", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /system/ups failed", err.Error())
		return
	}
	systemUpsApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *SystemUpsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state SystemUpsModel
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
	if !plan.AlarmSetting.Equal(state.AlarmSetting) && !plan.AlarmSetting.IsUnknown() {
		body["alarm-setting"] = plan.AlarmSetting.ValueString()
	}
	if !plan.Beep.Equal(state.Beep) && !plan.Beep.IsUnknown() {
		body["beep"] = plan.Beep.ValueString()
	}
	if !plan.CheckCapabilities.Equal(state.CheckCapabilities) && !plan.CheckCapabilities.IsUnknown() {
		body["check-capabilities"] = plan.CheckCapabilities.ValueString()
	}
	if !plan.Comment.Equal(state.Comment) && !plan.Comment.IsUnknown() {
		body["comment"] = plan.Comment.ValueString()
	}
	if !plan.Disabled.Equal(state.Disabled) && !plan.Disabled.IsUnknown() {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !plan.MinRuntime.Equal(state.MinRuntime) && !plan.MinRuntime.IsUnknown() {
		body["min-runtime"] = plan.MinRuntime.ValueString()
	}
	if !plan.Name.Equal(state.Name) && !plan.Name.IsUnknown() {
		body["name"] = plan.Name.ValueString()
	}
	if !plan.OfflineTime.Equal(state.OfflineTime) && !plan.OfflineTime.IsUnknown() {
		body["offline-time"] = plan.OfflineTime.ValueString()
	}
	if !plan.Port.Equal(state.Port) && !plan.Port.IsUnknown() {
		body["port"] = plan.Port.ValueString()
	}
	if len(body) > 0 {
		obj, err := c.Set(ctx, "/system/ups", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /system/ups failed", err.Error())
			return
		}
		systemUpsApply(ctx, obj, &plan)
	} else {
		plan.ID = state.ID
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *SystemUpsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SystemUpsModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	if err := c.Remove(ctx, "/system/ups", state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete /system/ups failed", err.Error())
	}
}

func (r *SystemUpsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
	rows, err := systemUpsLookupByNaturalKey(ctx, c, id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /system/ups matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

// systemUpsLookupByNaturalKey searches for a record whose natural
// keys match id. The strategy: try every key declared in the schema overlay's
// natural_keys list (or fall back to "name") with equality matching.
func systemUpsLookupByNaturalKey(ctx context.Context, c *client.Client, id string) ([]client.Object, error) {
	return lookupByNaturalKey(ctx, c, "/system/ups", id)
}

func systemUpsApply(ctx context.Context, obj client.Object, m *SystemUpsModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if v, ok := obj["alarm-setting"]; ok {
		if v != "" {
			m.AlarmSetting = types.StringValue(v)
		} else {
			m.AlarmSetting = types.StringNull()
		}
	}
	if v, ok := obj["battery-charge"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.BatteryCharge = types.Int64Value(n)
		} else {
			m.BatteryCharge = types.Int64Null()
		}
	} else {
		m.BatteryCharge = types.Int64Null()
	}
	if v, ok := obj["battery-voltage"]; ok {
		if v != "" {
			m.BatteryVoltage = types.StringValue(v)
		} else {
			m.BatteryVoltage = types.StringNull()
		}
	}
	if v, ok := obj["beep"]; ok {
		if v != "" {
			m.Beep = types.StringValue(v)
		} else {
			m.Beep = types.StringNull()
		}
	}
	if v, ok := obj["check-capabilities"]; ok {
		if v != "" {
			m.CheckCapabilities = types.StringValue(v)
		} else {
			m.CheckCapabilities = types.StringNull()
		}
	}
	if v, ok := obj["comment"]; ok {
		if v != "" {
			m.Comment = types.StringValue(v)
		} else {
			m.Comment = types.StringNull()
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
	if v, ok := obj["frequency"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.Frequency = types.Int64Value(n)
		} else {
			m.Frequency = types.Int64Null()
		}
	} else {
		m.Frequency = types.Int64Null()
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
	if v, ok := obj["line-voltage"]; ok {
		if v != "" {
			m.LineVoltage = types.StringValue(v)
		} else {
			m.LineVoltage = types.StringNull()
		}
	}
	if v, ok := obj["load"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.Load = types.Int64Value(n)
		} else {
			m.Load = types.Int64Null()
		}
	} else {
		m.Load = types.Int64Null()
	}
	if v, ok := obj["low-battery"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.LowBattery = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.LowBattery = types.BoolValue(true)
		} else {
			m.LowBattery = types.BoolNull()
		}
	}
	if v, ok := obj["manufacture-date"]; ok {
		if v != "" {
			m.ManufactureDate = types.StringValue(v)
		} else {
			m.ManufactureDate = types.StringNull()
		}
	}
	if v, ok := obj["min-runtime"]; ok {
		if v != "" {
			m.MinRuntime = types.StringValue(v)
		} else {
			m.MinRuntime = types.StringNull()
		}
	}
	if v, ok := obj["model"]; ok {
		if v != "" {
			m.Model = types.StringValue(v)
		} else {
			m.Model = types.StringNull()
		}
	}
	if v, ok := obj["name"]; ok {
		if v != "" {
			m.Name = types.StringValue(v)
		} else {
			m.Name = types.StringNull()
		}
	}
	if v, ok := obj["nominal-battery-voltage"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.NominalBatteryVoltage = types.Int64Value(n)
		} else {
			m.NominalBatteryVoltage = types.Int64Null()
		}
	} else {
		m.NominalBatteryVoltage = types.Int64Null()
	}
	if v, ok := obj["offline-after"]; ok {
		if v != "" {
			m.OfflineAfter = newDurationValue(v)
		} else {
			m.OfflineAfter = newDurationNull()
		}
	}
	if v, ok := obj["offline-time"]; ok {
		if v != "" {
			m.OfflineTime = types.StringValue(v)
		} else {
			m.OfflineTime = types.StringNull()
		}
	}
	if v, ok := obj["on-battery"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.OnBattery = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.OnBattery = types.BoolValue(true)
		} else {
			m.OnBattery = types.BoolNull()
		}
	}
	if v, ok := obj["on-line"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.OnLine = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.OnLine = types.BoolValue(true)
		} else {
			m.OnLine = types.BoolNull()
		}
	}
	if v, ok := obj["ouput-voltage"]; ok {
		if v != "" {
			m.OuputVoltage = types.StringValue(v)
		} else {
			m.OuputVoltage = types.StringNull()
		}
	}
	if v, ok := obj["overload"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Overload = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Overload = types.BoolValue(true)
		} else {
			m.Overload = types.BoolNull()
		}
	}
	if v, ok := obj["port"]; ok {
		if v != "" {
			m.Port = newCSVSetValue(v)
		} else {
			m.Port = newCSVSetNull()
		}
	}
	if v, ok := obj["replace-battery"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.ReplaceBattery = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.ReplaceBattery = types.BoolValue(true)
		} else {
			m.ReplaceBattery = types.BoolNull()
		}
	}
	if v, ok := obj["run-time-left"]; ok {
		if v != "" {
			m.RunTimeLeft = newDurationValue(v)
		} else {
			m.RunTimeLeft = newDurationNull()
		}
	}
	if v, ok := obj["serial-number"]; ok {
		if v != "" {
			m.SerialNumber = types.StringValue(v)
		} else {
			m.SerialNumber = types.StringNull()
		}
	}
	if v, ok := obj["smart-boost"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.SmartBoost = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.SmartBoost = types.BoolValue(true)
		} else {
			m.SmartBoost = types.BoolNull()
		}
	}
	if v, ok := obj["smart-trim"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.SmartTrim = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.SmartTrim = types.BoolValue(true)
		} else {
			m.SmartTrim = types.BoolNull()
		}
	}
	if v, ok := obj["temperature"]; ok {
		if v != "" {
			m.Temperature = types.StringValue(v)
		} else {
			m.Temperature = types.StringNull()
		}
	}
	if v, ok := obj["transfer-cause"]; ok {
		if v != "" {
			m.TransferCause = types.StringValue(v)
		} else {
			m.TransferCause = types.StringNull()
		}
	}
	if v, ok := obj["version"]; ok {
		if v != "" {
			m.Version = types.StringValue(v)
		} else {
			m.Version = types.StringNull()
		}
	}
}
