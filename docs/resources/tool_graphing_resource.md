---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_graphing_resource"
description: |-
  Manages the RouterOS `/tool/graphing/resource` menu.
---

# Resource: routeros_tool_graphing_resource

Manages the RouterOS `/tool/graphing/resource` menu.

## Example Usage

```terraform
resource "routeros_tool_graphing_resource" "resource_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allow_address` - (Optional) Type: `string`. RouterOS `allow-address`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `store_on_disk` - (Optional) Type: `string`. RouterOS `store-on-disk`.
* `comment` - (Optional) Type: `string`. Free-form comment.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_tool_graphing_resource.example '*3'

# Named router
terraform import routeros_tool_graphing_resource.example 'home/*3'
```
