---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user_manager_user_group"
description: |-
  Manages the RouterOS `/user-manager/user/group` menu.
---

# Resource: routeros_user_manager_user_group

Manages the RouterOS `/user-manager/user/group` menu.

## Example Usage

```terraform
resource "routeros_user_manager_user_group" "group_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # attributes = "replace-me"
  # default = "replace-me"
  # default_name = "replace-me"
  # inner_auths = "replace-me"
  # name = "tf-example"
  # outer_auths = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `attributes` - (Optional) Type: `string`. RouterOS `attributes`.
* `default` - (Optional) Type: `string`. RouterOS `default`.
* `default_name` - (Optional) Type: `string`. RouterOS `default-name`.
* `inner_auths` - (Optional) Type: `string`. RouterOS `inner-auths`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `outer_auths` - (Optional) Type: `string`. RouterOS `outer-auths`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_user_manager_user_group.example '*3'

# Named router
terraform import routeros_user_manager_user_group.example 'home/*3'

# By name
terraform import routeros_user_manager_user_group.example 'home/my-resource-name'
```
