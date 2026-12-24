package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
	"github.com/ebogdum/terraform-provider-routeros/internal/schemautil"
)

type rosProvider struct {
	version string
}

// rosProviderModel mirrors the provider block. Two coexisting forms:
//
//  1. Single-router (back-compat):
//     provider "routeros" { host = "..." username = "..." password = "..." }
//     Becomes one registered router named "default".
//
//  2. Multi-router:
//     provider "routeros" {
//     routers = {
//     core    = { host = "...", username = "...", password = "..." }
//     edge_se = { host = "...", username = "...", password = "..." }
//     }
//     }
//     Every resource may set `router = "core"` to pick which one to act on;
//     omitting the attribute uses the router named "default", or the first
//     router in alphabetical order if "default" isn't defined.
//
// The two forms can be combined: a `routers` map registers many; a loose host
// adds the "default" entry, or fills in what routers.default leaves out.
type rosProviderModel struct {
	Host       types.String `tfsdk:"host"`
	Username   types.String `tfsdk:"username"`
	Password   types.String `tfsdk:"password"`
	CACert     types.String `tfsdk:"ca_cert"`
	Insecure   types.Bool   `tfsdk:"insecure"`
	ROSVersion types.String `tfsdk:"ros_version"`
	Timeout    types.Int64  `tfsdk:"timeout"`
	MaxRetries types.Int64  `tfsdk:"max_retries"`
	Routers    types.Map    `tfsdk:"routers"`
}

type routerCfg struct {
	Host       types.String `tfsdk:"host"`
	Username   types.String `tfsdk:"username"`
	Password   types.String `tfsdk:"password"`
	CACert     types.String `tfsdk:"ca_cert"`
	Insecure   types.Bool   `tfsdk:"insecure"`
	ROSVersion types.String `tfsdk:"ros_version"`
}

// New returns a provider factory for the given build version.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &rosProvider{version: version}
	}
}

func (p *rosProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "routeros"
	resp.Version = p.version
}

func (p *rosProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	routerAttrs := map[string]schema.Attribute{
		"host":        schema.StringAttribute{Required: true, Description: "RouterOS base URL (https://ip or http://ip)."},
		"username":    schema.StringAttribute{Required: true, Description: "API user."},
		"password":    schema.StringAttribute{Required: true, Sensitive: true, Description: "API password."},
		"ca_cert":     schema.StringAttribute{Optional: true, Description: "PEM-encoded CA bundle."},
		"insecure":    schema.BoolAttribute{Optional: true, Description: "Skip TLS verification."},
		"ros_version": schema.StringAttribute{Optional: true, Description: "RouterOS version override."},
	}
	resp.Schema = schema.Schema{
		Description: "Complete Terraform provider for MikroTik RouterOS 7.x via the REST API. Supports managing multiple routers from a single provider block via the `routers` map.",
		Attributes: map[string]schema.Attribute{
			"host":        schema.StringAttribute{Optional: true, Description: "Single-router host. Falls back to env ROUTEROS_HOST."},
			"username":    schema.StringAttribute{Optional: true, Description: "Single-router user. Falls back to env ROUTEROS_USER."},
			"password":    schema.StringAttribute{Optional: true, Sensitive: true, Description: "Single-router password. Falls back to env ROUTEROS_PASSWORD."},
			"ca_cert":     schema.StringAttribute{Optional: true, Description: "Single-router CA bundle. Falls back to env ROUTEROS_CA_CERT."},
			"insecure":    schema.BoolAttribute{Optional: true, Description: "Single-router TLS skip. Falls back to env ROUTEROS_INSECURE."},
			"ros_version": schema.StringAttribute{Optional: true, Description: "Single-router version override. Falls back to env ROUTEROS_VERSION."},
			"timeout":     schema.Int64Attribute{Optional: true, Description: "Seconds to wait for one request. Defaults to 90.", Validators: []validator.Int64{schemautil.IntAtLeast(1)}},
			"max_retries": schema.Int64Attribute{Optional: true, Description: "How often a failed request is repeated. Defaults to 3; 0 turns retries off.", Validators: []validator.Int64{schemautil.IntAtLeast(0)}},
			"routers": schema.MapNestedAttribute{
				Optional:     true,
				Description:  "Named routers. Resources set `router = \"<name>\"` to pick one; omitting uses `default` or the first name in sorted order.",
				NestedObject: schema.NestedAttributeObject{Attributes: routerAttrs},
			},
		},
	}
}

func (p *rosProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data rosProviderModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.dependsOnUnknown() {
		pending := client.NewPendingRegistry()
		resp.DataSourceData = pending
		resp.ResourceData = pending
		resp.EphemeralResourceData = pending
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &provider.Deferred{Reason: provider.DeferredReasonProviderConfigUnknown}
		}
		return
	}
	configs := data.clientConfigs(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(configs) == 0 {
		resp.Diagnostics.AddError(
			"No RouterOS routers configured",
			"Set the `host`/`username`/`password` attributes (or the matching ROUTEROS_HOST/USER/PASSWORD env vars), or define one or more entries under `routers = { name = { host = ..., username = ..., password = ... } }`.",
		)
		return
	}

	reg, err := client.NewRegistry(configs)
	if err != nil {
		resp.Diagnostics.AddError("RouterOS registry init failed", err.Error())
		return
	}

	resp.DataSourceData = reg
	resp.ResourceData = reg
	resp.EphemeralResourceData = reg
}

func (p *rosProvider) Resources(_ context.Context) []func() resource.Resource {
	return registryResources()
}

func (p *rosProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return registryDataSources()
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// mergeConfig fills empty fields of explicit with values from loose. Explicit
// always wins when it has a value -- including booleans. The explicit Insecure
// is authoritative; loose/env never downgrades TLS verification on a router
// that was configured in the routers map.
func mergeConfig(explicit, loose client.Config) client.Config {
	if explicit.Host == "" {
		explicit.Host = loose.Host
	}
	if explicit.Username == "" {
		explicit.Username = loose.Username
	}
	if explicit.Password == "" {
		explicit.Password = loose.Password
	}
	if explicit.CACertPEM == "" {
		explicit.CACertPEM = loose.CACertPEM
	}
	if explicit.ROSVersion == "" {
		explicit.ROSVersion = loose.ROSVersion
	}
	// Insecure intentionally not inherited: an explicit `insecure = false`
	// must not be silently flipped to true by ROUTEROS_INSECURE.
	return explicit
}
