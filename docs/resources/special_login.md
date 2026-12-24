---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_special_login"
description: |-
  Manages the RouterOS `/special-login` menu.
---

# Resource: routeros_special_login

Manages the RouterOS `/special-login` menu.

## Example Usage

```terraform
resource "routeros_special_login" "special_login_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # channel = "replace-me"
  # port = "443"
  # user = "myuser"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `channel` - (Optional) Type: `string`. RouterOS `channel`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `user` - (Optional) Type: `string`. RouterOS `user`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_special_login.example '*3'

# Named router
terraform import routeros_special_login.example 'home/*3'
```
