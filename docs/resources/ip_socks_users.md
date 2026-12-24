---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_socks_users"
description: |-
  Manages the RouterOS `/ip/socks/users` menu.
---

# Resource: routeros_ip_socks_users

Manages the RouterOS `/ip/socks/users` menu.

## Example Usage

```terraform
resource "routeros_ip_socks_users" "users_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"
  password = "REDACTED"

  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `only_one` - (Optional) Type: `string`. RouterOS `only-one`.
* `password` - (Required, Sensitive) Type: `string`. **Sensitive.**
* `rate_limit` - (Optional) Type: `string`. RouterOS `rate-limit`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_socks_users.example '*3'

# Named router
terraform import routeros_ip_socks_users.example 'home/*3'

# By name
terraform import routeros_ip_socks_users.example 'home/my-resource-name'
```
