package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

var (
	_ resource.ResourceWithValidateConfig = &UserResource{}
	_ resource.ResourceWithModifyPlan     = &UserResource{}
)

func (r *UserResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m UserModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	switch {
	case !m.Password.IsNull() && !m.PasswordWo.IsNull():
		resp.Diagnostics.AddAttributeError(path.Root("password_wo"), "Two passwords", "Set either `password` or `password_wo`, not both.")
	case m.Password.IsNull() && m.PasswordWo.IsNull():
		resp.Diagnostics.AddAttributeError(path.Root("password"), "Missing password", "Set `password`, or `password_wo` with `password_wo_version`.")
	case !m.PasswordWo.IsNull() && m.PasswordWoVersion.IsNull():
		resp.Diagnostics.AddAttributeError(path.Root("password_wo_version"), "Missing password version",
			"`password_wo` needs `password_wo_version`. Raise it whenever the password should be written again.")
	}
}

func (r *UserResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var before, after types.Int64
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("password_wo_version"), &before)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("password_wo_version"), &after)...)
	if before.IsNull() || after.IsNull() || after.IsUnknown() || after.ValueInt64() >= before.ValueInt64() {
		return
	}
	resp.Diagnostics.AddAttributeError(path.Root("password_wo_version"), "Password version went down",
		"`password_wo_version` can only be raised.")
}

// userWriteOnlyPassword puts the write-only password into body. Terraform hands
// it over in the configuration only; it is never planned or stored.
func userWriteOnlyPassword(ctx context.Context, config tfsdk.Config, body client.Object, diags *diag.Diagnostics) {
	password := attributeString(ctx, config, "password_wo", diags)
	if !password.IsNull() && !password.IsUnknown() {
		body["password"] = password.ValueString()
	}
}
