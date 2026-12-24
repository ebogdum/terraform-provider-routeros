---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_graphing_queue"
description: |-
  Manages the RouterOS `/tool/graphing/queue` menu.
---

# Resource: routeros_tool_graphing_queue

Manages the RouterOS `/tool/graphing/queue` menu.

Only one rule per queue and allowed address is possible.

## Example Usage

```terraform
resource "routeros_tool_graphing_queue" "queue_example" {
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
* `allow_target` - (Optional) Type: `bool`. RouterOS `allow-target`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `simple_queue` - (Optional) Type: `string`. RouterOS `simple-queue`.
* `store_on_disk` - (Optional) Type: `bool`. RouterOS `store-on-disk`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_tool_graphing_queue.example '*3'

# Named router
terraform import routeros_tool_graphing_queue.example 'home/*3'
```
