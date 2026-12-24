---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_smb_shares"
description: |-
  Manages the RouterOS `/ip/smb/shares` menu.
---

# Resource: routeros_ip_smb_shares

Manages the RouterOS `/ip/smb/shares` menu.

## Example Usage

```terraform
resource "routeros_ip_smb_shares" "shares_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # directory = "replace-me"
  # invalid_users = "replace-me"
  # read_only = false
  # require_encryption = false
  # valid_users = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `directory` - (Optional) Type: `string`. RouterOS `directory`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `invalid_users` - (Optional) Type: `string`. RouterOS `invalid-users`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `read_only` - (Optional) Type: `bool`. RouterOS `read-only`.
* `require_encryption` - (Optional) Type: `bool`. RouterOS `require-encryption`.
* `valid_users` - (Optional) Type: `string`. RouterOS `valid-users`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `newfileman` - (Read-only) Type: `string`. RouterOS `newfileman`.
* `old_directory` - (Read-only) Type: `string`. RouterOS `old-directory`.
* `oldfileman` - (Read-only) Type: `string`. RouterOS `oldfileman`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_smb_shares.example '*3'

# Named router
terraform import routeros_ip_smb_shares.example 'home/*3'

# By name
terraform import routeros_ip_smb_shares.example 'home/my-resource-name'
```
