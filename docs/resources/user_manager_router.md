---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user_manager_router"
description: |-
  Manages the RouterOS `/user-manager/router` menu.
---

# Resource: routeros_user_manager_router

Manages the RouterOS `/user-manager/router` menu.

## Example Usage

```terraform
resource "routeros_user_manager_router" "router_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "replace-me"
  # coa_port = "443"
  # name = "tf-example"
  # protocol = "replace-me"
  # shared_secret = "REDACTED"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `coa_port` - (Optional) Type: `string`. RouterOS `coa-port`.
* `disabled` - (Optional) Type: `string`. Whether the entry is disabled.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `protocol` - (Optional) Type: `string`. RouterOS `protocol`.
* `shared_secret` - (Optional, Sensitive) Type: `string`. **Sensitive.**

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_user_manager_router.example '*3'

# Named router
terraform import routeros_user_manager_router.example 'home/*3'

# By name
terraform import routeros_user_manager_router.example 'home/my-resource-name'
```
