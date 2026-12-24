package provider

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

// dependsOnUnknown reports whether any provider setting is only known at apply.
func (m rosProviderModel) dependsOnUnknown() bool {
	settings := []attr.Value{m.Host, m.Username, m.Password, m.CACert, m.Insecure, m.ROSVersion, m.Timeout, m.MaxRetries, m.Routers}
	for _, v := range settings {
		if v.IsUnknown() {
			return true
		}
	}
	for _, router := range m.Routers.Elements() {
		obj, ok := router.(types.Object)
		if router.IsUnknown() || !ok {
			return true
		}
		for _, v := range obj.Attributes() {
			if v.IsUnknown() {
				return true
			}
		}
	}
	return false
}

func (m rosProviderModel) clientConfigs(ctx context.Context, diags *diag.Diagnostics) map[string]client.Config {
	named := map[string]routerCfg{}
	if !m.Routers.IsNull() {
		diags.Append(m.Routers.ElementsAs(ctx, &named, false)...)
	}
	configs := map[string]client.Config{}
	for name, r := range named {
		if r.Host.ValueString() == "" {
			diags.AddAttributeError(pathRouters.AtMapKey(name).AtName("host"),
				"router host required", "every entry under `routers` must set host")
			continue
		}
		if r.Username.ValueString() == "" {
			diags.AddAttributeError(pathRouters.AtMapKey(name).AtName("username"),
				"router username required", "every entry under `routers` must set username")
			continue
		}
		configs[name] = client.Config{
			Host:       r.Host.ValueString(),
			Username:   r.Username.ValueString(),
			Password:   r.Password.ValueString(),
			CACertPEM:  r.CACert.ValueString(),
			Insecure:   r.Insecure.ValueBool(),
			ROSVersion: r.ROSVersion.ValueString(),
		}
	}
	m.addLooseRouter(configs, diags)
	for name, c := range configs {
		m.applyLimits(&c)
		configs[name] = c
		if strings.HasPrefix(strings.ToLower(c.Host), "http://") {
			diags.AddWarning("Router password sent unencrypted",
				"Router \""+name+"\" is reached over http, so its password can be read on the network. Use https.")
		}
	}
	return configs
}

// addLooseRouter turns the top-level host, username and password into the
// "default" router. The environment stands in for them only when the provider
// block names no routers, so a stray variable cannot redirect a configuration.
func (m rosProviderModel) addLooseRouter(configs map[string]client.Config, diags *diag.Diagnostics) {
	env := os.Getenv
	if len(configs) > 0 && m.Host.ValueString() == "" {
		return
	}
	insecure := strings.EqualFold(env("ROUTEROS_INSECURE"), "true")
	if !m.Insecure.IsNull() {
		insecure = m.Insecure.ValueBool()
	}
	loose := client.Config{
		Host:       firstNonEmpty(m.Host.ValueString(), env("ROUTEROS_HOST")),
		Username:   firstNonEmpty(m.Username.ValueString(), env("ROUTEROS_USER")),
		Password:   firstNonEmpty(m.Password.ValueString(), env("ROUTEROS_PASSWORD")),
		CACertPEM:  firstNonEmpty(m.CACert.ValueString(), env("ROUTEROS_CA_CERT")),
		Insecure:   insecure,
		ROSVersion: firstNonEmpty(m.ROSVersion.ValueString(), env("ROUTEROS_VERSION")),
	}
	if loose.Host == "" {
		return
	}
	if existing, ok := configs["default"]; ok {
		configs["default"] = mergeConfig(existing, loose)
		return
	}
	if loose.Username == "" {
		diags.AddError("Router username required", "Set `username` or ROUTEROS_USER together with the router host.")
		return
	}
	configs["default"] = loose
}

func (m rosProviderModel) applyLimits(c *client.Config) {
	if !m.Timeout.IsNull() {
		c.HTTPTimeout = time.Duration(m.Timeout.ValueInt64()) * time.Second
	}
	if m.MaxRetries.IsNull() {
		return
	}
	c.MaxRetries = int(m.MaxRetries.ValueInt64())
	if c.MaxRetries == 0 {
		c.MaxRetries = -1
	}
}
