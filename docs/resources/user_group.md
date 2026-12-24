---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user_group"
description: |-
  Manages the RouterOS `/user/group` menu.
---

# Resource: routeros_user_group

Manages the RouterOS `/user/group` menu.

## Example Usage

```terraform
resource "routeros_user_group" "group_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # policy = ["read"]
  # skin = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `lockout_ack` - (Optional) Type: `bool`. Acknowledge that this rule may sever management traffic (required for unconditional input/forward drop/reject/tarpit rules with no match).
* `name` - (Required) Type: `string`. RouterOS `name`.
* `policy` - (Optional) Type: `set`. RouterOS `policy`.
* `skin` - (Optional) Type: `string`. RouterOS `skin`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `policies` - (Read-only) Type: `string`. RouterOS `policies`.
* `system` - (Read-only) Type: `bool`. RouterOS `system`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_user_group.example '*3'

# Named router
terraform import routeros_user_group.example 'home/*3'

# By name
terraform import routeros_user_group.example 'home/my-resource-name'
```
