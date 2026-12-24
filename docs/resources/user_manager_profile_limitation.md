---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user_manager_profile_limitation"
description: |-
  Manages the RouterOS `/user-manager/profile-limitation` menu.
---

# Resource: routeros_user_manager_profile_limitation

Manages the RouterOS `/user-manager/profile-limitation` menu.

## Example Usage

```terraform
resource "routeros_user_manager_profile_limitation" "profile_limitation_example" {
  # router = "my-router"  # which router to target; omit for the default
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `from_time` - (Optional) Type: `string`. RouterOS `from-time`.
* `limitation` - (Optional) Type: `string`. RouterOS `limitation`.
* `profile` - (Optional) Type: `string`. RouterOS `profile`.
* `till_time` - (Optional) Type: `string`. RouterOS `till-time`.
* `weekdays` - (Optional) Type: `string`. RouterOS `weekdays`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_user_manager_profile_limitation.example '*3'

# Named router
terraform import routeros_user_manager_profile_limitation.example 'home/*3'
```
