package provider

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Attribute names that look secret-bearing but are not actually secrets:
// format selectors, group-name references, and numeric policy knobs.
var notReallySecret = map[string]bool{
	"password_format":         true, // how to format a RADIUS password, not the value
	"multi_passphrase_group":  true, // a group name reference
	"password_wo_version":     true, // a counter
	"minimum_password_length": true, // a length policy number
	"password_authentication": true, // an enable/disable toggle
}

var secretNameRe = regexp.MustCompile(`(?i)passphrase|password|(^|_)secret($|_)|private_key|preshared|(^|_)psk($|_)|otp_secret|(^|_)pin$|reconfigure_key$|access_token$|trap_community$`)

// Every attribute whose name denotes a secret must be marked Sensitive so
// Terraform redacts it in plan output, state diffs and CLI display. A cleartext
// private key or pre-shared key in the plan is a real credential leak.
func TestSecretsAreSensitive(t *testing.T) {
	for _, f := range registryResources() {
		r := f()
		mr := &resource.MetadataResponse{}
		r.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "routeros"}, mr)
		sr := &resource.SchemaResponse{}
		r.Schema(context.Background(), resource.SchemaRequest{}, sr)
		res := strings.TrimPrefix(mr.TypeName, "routeros_")
		for name, a := range sr.Schema.Attributes {
			if !secretNameRe.MatchString(name) || notReallySecret[name] {
				continue
			}
			if !a.IsSensitive() {
				t.Errorf("%s.%s is secret-bearing but not marked Sensitive", res, name)
			}
		}
	}
}

// A data source returns whole rows, so a menu holding a secret hands it over in
// cleartext unless the caller projects it out. The resource half of that menu is
// the authority on which menus those are: it already marks the attribute
// Sensitive. Its data source must mark records Sensitive and offer a proplist.
func TestDataSourcesOverSecretBearingMenusAreSensitive(t *testing.T) {
	secretMenus := map[string]bool{}
	for _, f := range registryResources() {
		r := f()
		mr := &resource.MetadataResponse{}
		r.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "routeros"}, mr)
		sr := &resource.SchemaResponse{}
		r.Schema(context.Background(), resource.SchemaRequest{}, sr)
		for name, a := range sr.Schema.Attributes {
			if a.IsSensitive() && secretNameRe.MatchString(name) && !notReallySecret[name] {
				secretMenus[mr.TypeName] = true
			}
		}
	}
	for _, f := range registryDataSources() {
		d := f()
		md := &datasource.MetadataResponse{}
		d.Metadata(context.Background(), datasource.MetadataRequest{ProviderTypeName: "routeros"}, md)
		if !secretMenus[md.TypeName] {
			continue
		}
		sd := &datasource.SchemaResponse{}
		d.Schema(context.Background(), datasource.SchemaRequest{}, sd)
		name := strings.TrimPrefix(md.TypeName, "routeros_")
		rec, ok := sd.Schema.Attributes["records"]
		if !ok {
			continue
		}
		if !rec.IsSensitive() {
			t.Errorf("%s reads a menu holding a secret but records is not Sensitive", name)
		}
		if _, ok := sd.Schema.Attributes["proplist"]; !ok {
			t.Errorf("%s has no proplist, so the secret cannot be projected out", name)
		}
	}
}

func TestDataSourcesWithKeysOrTokensAreSensitive(t *testing.T) {
	want := map[string]bool{
		"routeros_ip_ipsec_installed_sa": true, "routeros_interface_lte": true, "routeros_user_ssh_keys_private": true,
		"routeros_system_script_environment": true, "routeros_ip_hotspot_cookie": true,
	}
	for _, f := range registryDataSources() {
		d := f()
		md := &datasource.MetadataResponse{}
		d.Metadata(context.Background(), datasource.MetadataRequest{ProviderTypeName: "routeros"}, md)
		if !want[md.TypeName] {
			continue
		}
		delete(want, md.TypeName)
		sd := &datasource.SchemaResponse{}
		d.Schema(context.Background(), datasource.SchemaRequest{}, sd)
		if !sd.Schema.Attributes["records"].IsSensitive() {
			t.Errorf("%s.records is not Sensitive", md.TypeName)
		}
	}
	if len(want) > 0 {
		t.Errorf("missing data sources: %v", want)
	}
}

func TestActionInputsAndOutputsAreSensitive(t *testing.T) {
	for _, f := range registryResources() {
		attrs := schemaOf(t, f()).Schema.Attributes
		if _, isAction := attrs["trigger"]; !isAction {
			continue
		}
		for _, name := range []string{"params", "output"} {
			if a, ok := attrs[name]; ok && !a.IsSensitive() {
				t.Errorf("%T.%s is not Sensitive", f(), name)
			}
		}
	}
}
