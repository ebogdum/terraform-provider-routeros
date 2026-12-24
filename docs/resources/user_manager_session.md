---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user_manager_session"
description: |-
  Manages the RouterOS `/user-manager/session` menu.
---

# Resource: routeros_user_manager_session

Manages the RouterOS `/user-manager/session` menu.

## Example Usage

```terraform
resource "routeros_user_manager_session" "session_example" {
  # router = "my-router"  # which router to target; omit for the default
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_user_manager_session.example '*3'

# Named router
terraform import routeros_user_manager_session.example 'home/*3'
```
