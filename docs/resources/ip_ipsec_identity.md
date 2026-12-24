---
subcategory: "IPsec"
page_title: "RouterOS: routeros_ip_ipsec_identity"
description: |-
  Manages the RouterOS `/ip/ipsec/identity` menu.
---

# Resource: routeros_ip_ipsec_identity

Manages the RouterOS `/ip/ipsec/identity` menu.

## Example Usage

```terraform
resource "routeros_ip_ipsec_identity" "identity_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # auth_method = "rsa-key"
  # generate_policy = "no"
  # match_by = "certificate"
  # notrack_chain = "replace-me"
  # peer = "replace-me"
  # policy_template_group = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `auth_method` - (Optional) Type: `string`. RouterOS `auth-method`.
* `certificate` - (Optional) Type: `string`. RouterOS `certificate`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `eap_methods` - (Optional) Type: `string`. RouterOS `eap-methods`.
* `generate_policy` - (Optional) Type: `string`. RouterOS `generate-policy`.
* `key` - (Optional) Type: `string`. RouterOS `key`.
* `match_by` - (Optional) Type: `string`. RouterOS `match-by`.
* `mode_config` - (Optional) Type: `string`. RouterOS `mode-config`.
* `my_id` - (Optional) Type: `string`. RouterOS `my-id`.
* `notrack_chain` - (Optional) Type: `string`. RouterOS `notrack-chain`.
* `password` - (Optional, Sensitive) Type: `string`. RouterOS `password`. **Sensitive.**
* `peer` - (Optional) Type: `string`. RouterOS `peer`.
* `policy_template_group` - (Optional) Type: `string`. RouterOS `policy-template-group`.
* `remote_certificate` - (Optional) Type: `string`. RouterOS `remote-certificate`.
* `remote_id` - (Optional) Type: `string`. RouterOS `remote-id`.
* `remote_key` - (Optional) Type: `string`. RouterOS `remote-key`.
* `secret` - (Optional, Sensitive) Type: `string`. RouterOS `secret`. **Sensitive.**
* `username` - (Optional) Type: `string`. RouterOS `username`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `mode_configuration` - (Read-only) Type: `string`. RouterOS `mode-configuration`.
* `my_id_type` - (Read-only) Type: `string`. RouterOS `my-id-type`.
* `remote_id_type` - (Read-only) Type: `string`. RouterOS `remote-id-type`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_ipsec_identity.example '*3'

# Named router
terraform import routeros_ip_ipsec_identity.example 'home/*3'
```
