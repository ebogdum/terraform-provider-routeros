---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_graphing_interface"
description: |-
  Manages the RouterOS `/tool/graphing/interface` menu.
---

# Resource: routeros_tool_graphing_interface

Manages the RouterOS `/tool/graphing/interface` menu.

Only one rule per interface and allowed address is possible.

## Example Usage

```terraform
resource "routeros_tool_graphing_interface" "interface_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `allow_address` - (Optional) Type: `string`. RouterOS `allow-address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `store_on_disk` - (Optional) Type: `bool`. RouterOS `store-on-disk`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_tool_graphing_interface.example '*3'

# Named router
terraform import routeros_tool_graphing_interface.example 'home/*3'
```
