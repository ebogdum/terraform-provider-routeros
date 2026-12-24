---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_smb_users"
description: |-
  Manages the RouterOS `/ip/smb/users` menu.
---

# Resource: routeros_ip_smb_users

Manages the RouterOS `/ip/smb/users` menu.

## Example Usage

```terraform
resource "routeros_ip_smb_users" "users_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # name = "tf-example"
  # password = "REDACTED"
  # read_only = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `read_only` - (Optional) Type: `bool`. RouterOS `read-only`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_smb_users.example '*3'

# Named router
terraform import routeros_ip_smb_users.example 'home/*3'

# By name
terraform import routeros_ip_smb_users.example 'home/my-resource-name'
```
