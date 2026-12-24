package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestSSHKeyDataSourceReturnsUnpaddedFingerprints(t *testing.T) {
	f := newFakeRouter(t)
	f.rows["/user/ssh-keys"] = []map[string]string{{".id": "*1", "user": "bob", "fingerprint": "AbC="}}
	h := newHarness(t, "routeros_user_ssh_keys", onRouter(f))
	schemas, err := providerSchemas()
	if err != nil {
		t.Fatal(err)
	}
	typ := schemas.DataSourceSchemas[h.name].ValueType().(tftypes.Object)
	resp, err := h.server.ReadDataSource(context.Background(), &tfprotov6.ReadDataSourceRequest{TypeName: h.name, Config: h.dynamic(typ, nil)})
	if err != nil || errorsOf(resp.Diagnostics) != "" {
		t.Fatal(err, errorsOf(resp.Diagnostics))
	}
	value, err := resp.State.Unmarshal(typ)
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := tftypes.WalkAttributePath(value, tftypes.NewAttributePath().WithAttributeName("records").WithElementKeyInt(0).WithElementKeyString("fingerprint"))
	if err != nil {
		t.Fatal(err)
	}
	if fingerprint := scalarOf(got.(tftypes.Value)); fingerprint != "AbC" {
		t.Errorf("fingerprint = %q, want AbC", fingerprint)
	}
}
