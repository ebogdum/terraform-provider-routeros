package provider

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// sshKeyImport is the checked import form: the row must belong to User and hold
// PublicKey, or nothing is imported.
type sshKeyImport struct {
	ID        string `json:"id"`
	User      string `json:"user"`
	PublicKey string `json:"public_key"`
}

func parseSSHKeyImport(raw string) (string, *sshKeyImport, error) {
	if !strings.HasPrefix(strings.TrimSpace(raw), "{") {
		return raw, nil, nil
	}
	want := &sshKeyImport{}
	if err := json.Unmarshal([]byte(raw), want); err != nil {
		return "", nil, fmt.Errorf("the JSON import id cannot be read: %w", err)
	}
	if want.ID == "" || (want.User == "" && want.PublicKey == "") {
		return "", nil, errors.New("the JSON import id needs `id` and at least one of `user` and `public_key`")
	}
	return want.ID, want, nil
}

func sshFingerprint(publicKey string) (string, error) {
	fields := strings.Fields(publicKey)
	if len(fields) < 2 {
		return "", errors.New("public_key must look like `ssh-ed25519 AAAA...`")
	}
	blob, err := base64.StdEncoding.DecodeString(fields[1])
	if err != nil {
		return "", fmt.Errorf("public_key is not valid base64: %w", err)
	}
	sum := sha256.Sum256(blob)
	return base64.RawStdEncoding.EncodeToString(sum[:]), nil
}

// unpadded writes a fingerprint the way OpenSSH prints it.
func unpadded(fingerprint string) string {
	return strings.TrimRight(fingerprint, "=")
}

func sameFingerprint(a, b string) bool {
	bare := func(s string) string {
		return unpadded(strings.TrimPrefix(s, "SHA256:"))
	}
	return bare(a) == bare(b)
}

func (r *UserSSHKeysResource) importVerified(ctx context.Context, router, id string, want *sshKeyImport, resp *resource.ImportStateResponse) {
	c := pickClient(r.reg, types.StringValue(router), &resp.Diagnostics)
	if c == nil {
		return
	}
	row, err := c.GetByID(ctx, "/user/ssh-keys", id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if want.User != "" && row["user"] != want.User {
		resp.Diagnostics.AddError("SSH key belongs to another user",
			fmt.Sprintf("%s is a key of %q, not of %q", id, row["user"], want.User))
		return
	}
	if want.PublicKey != "" {
		fingerprint, err := sshFingerprint(want.PublicKey)
		if err != nil {
			resp.Diagnostics.AddError("Unexpected import id", err.Error())
			return
		}
		if !sameFingerprint(fingerprint, row["fingerprint"]) {
			resp.Diagnostics.AddError("SSH key does not match",
				fmt.Sprintf("%s has fingerprint %s, the given key has %s", id, row["fingerprint"], fingerprint))
			return
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("key"), want.PublicKey)...)
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("router"), router)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

// replaceOnKeyChange replaces the resource when the key changes. After a plain
// import the old key is not known, so the configured one is checked against the
// fingerprint and adopted when it is the same key.
func replaceOnKeyChange() planmodifier.String {
	const desc = "A changed key replaces the resource."
	return stringplanmodifier.RequiresReplaceIf(
		func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			if req.ConfigValue.IsNull() {
				return
			}
			resp.RequiresReplace = true
			if req.PlanValue.IsUnknown() || !req.StateValue.IsNull() {
				return
			}
			var known types.String
			resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("fingerprint"), &known)...)
			fingerprint, err := sshFingerprint(req.PlanValue.ValueString())
			resp.RequiresReplace = err != nil || !sameFingerprint(fingerprint, known.ValueString())
		}, desc, desc)
}
