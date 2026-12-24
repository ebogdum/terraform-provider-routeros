---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user_manager_user"
description: |-
  Manages the RouterOS `/user-manager/user` menu.
---

# Resource: routeros_user_manager_user

Manages the RouterOS `/user-manager/user` menu.

## Example Usage

```terraform
resource "routeros_user_manager_user" "user_example" {
  # router = "my-router"  # which router to target; omit for the default
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `attributes` - (Optional) Type: `string`. RADIUS attributes returned on authentication, e.g. `Framed-IP-Address:10.0.0.5`.
* `caller_id` - (Optional) Type: `string`. RouterOS `caller-id`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `group` - (Optional) Type: `string`. User Manager group, e.g. `default`.
* `name` - (Optional) Type: `string`. Username.
* `otp_secret` - (Optional, Sensitive) Type: `string`. Base32 TOTP secret used for one-time-password authentication.
* `password` - (Optional, Sensitive) Type: `string`. User password.
* `shared_users` - (Optional) Type: `string`. Number of simultaneous sessions permitted for this user.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_user_manager_user.example '*3'

# Named router
terraform import routeros_user_manager_user.example 'home/*3'

# By name
terraform import routeros_user_manager_user.example 'home/my-resource-name'
```
