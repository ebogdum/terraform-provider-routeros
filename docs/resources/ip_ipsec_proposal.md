---
subcategory: "IPsec"
page_title: "RouterOS: routeros_ip_ipsec_proposal"
description: |-
  Manages the RouterOS `/ip/ipsec/proposal` menu.
---

# Resource: routeros_ip_ipsec_proposal

Manages the RouterOS `/ip/ipsec/proposal` menu.

## Example Usage

```terraform
resource "routeros_ip_ipsec_proposal" "proposal_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # auth_algorithms = "md5"
  # enc_algorithms = []
  # lifetime = "1800"
  # name = "tf-example"
  # pfs_group = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `auth_algorithms` - (Optional) Type: `string`. RouterOS `auth-algorithms`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `enc_algorithms` - (Optional) Type: `set`. RouterOS `enc-algorithms`.
* `lifetime` - (Optional) Type: `string`. RouterOS `lifetime`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `pfs_group` - (Optional) Type: `string`. RouterOS `pfs-group`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `encr_algorithms` - (Read-only) Type: `string`. RouterOS `encr-algorithms`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_ipsec_proposal.example '*3'

# Named router
terraform import routeros_ip_ipsec_proposal.example 'home/*3'

# By name
terraform import routeros_ip_ipsec_proposal.example 'home/my-resource-name'
```
