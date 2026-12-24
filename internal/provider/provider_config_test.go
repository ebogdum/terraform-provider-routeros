package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
)

func looseModel(m rosProviderModel) rosProviderModel {
	m.Routers = types.MapNull(types.StringType)
	return m
}

func TestTheEnvironmentDoesNotRedirectNamedRouters(t *testing.T) {
	t.Setenv("ROUTEROS_HOST", "https://stray")
	t.Setenv("ROUTEROS_USER", "stray")
	configs := map[string]client.Config{"core": {Host: "https://core"}}
	var diags diag.Diagnostics
	looseModel(rosProviderModel{}).addLooseRouter(configs, &diags)
	if len(configs) != 1 || diags.HasError() {
		t.Errorf("configs = %v, diags = %v", configs, diags)
	}
}

func TestExplicitInsecureWinsOverTheEnvironment(t *testing.T) {
	t.Setenv("ROUTEROS_INSECURE", "true")
	var diags diag.Diagnostics
	m := looseModel(rosProviderModel{Host: types.StringValue("r"), Username: types.StringValue("u"), Insecure: types.BoolValue(false)})
	if m.clientConfigs(context.Background(), &diags)["default"].Insecure {
		t.Error("insecure = false was overridden")
	}
	m.Insecure = types.BoolNull()
	if !m.clientConfigs(context.Background(), &diags)["default"].Insecure {
		t.Error("ROUTEROS_INSECURE was ignored")
	}
}

func TestProviderSettingsAreChecked(t *testing.T) {
	t.Setenv("ROUTEROS_USER", "")
	var diags diag.Diagnostics
	looseModel(rosProviderModel{Host: types.StringValue("r")}).clientConfigs(context.Background(), &diags)
	if !diags.HasError() {
		t.Error("a host without a user was accepted")
	}
	diags = nil
	m := looseModel(rosProviderModel{Host: types.StringValue("http://r"), Username: types.StringValue("u"), MaxRetries: types.Int64Value(0)})
	got := m.clientConfigs(context.Background(), &diags)["default"]
	if diags.WarningsCount() != 1 {
		t.Errorf("diags = %v, want a warning about http", diags)
	}
	if got.MaxRetries >= 0 {
		t.Errorf("MaxRetries = %d, want retries off", got.MaxRetries)
	}
}

func TestAnUnknownProviderSettingKeepsStateDuringPlan(t *testing.T) {
	h := newHarness(t, "routeros_ip_address", attrMap{
		"host": str("https://r"), "username": str("u"), "password": str("p"),
		"ca_cert": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})
	s := &resourceState{attrs: attrMap{"id": str("*1"), "address": str("10.0.0.1/24"), "interface": str("ether1")}}
	resp, err := h.server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{TypeName: h.name, CurrentState: h.state(s)})
	if err != nil {
		t.Fatal(err)
	}
	if errorsOf(resp.Diagnostics) != "" || !strings.Contains(warningsOf(resp.Diagnostics), "not known until apply") {
		t.Errorf("diagnostics = %q / %q", errorsOf(resp.Diagnostics), warningsOf(resp.Diagnostics))
	}
	if got := scalarOf(h.decode(resp.NewState)["address"]); got != "10.0.0.1/24" {
		t.Errorf("address = %q, want the last known value", got)
	}
}
