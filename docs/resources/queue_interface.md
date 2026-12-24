---
subcategory: "Queue"
page_title: "RouterOS: routeros_queue_interface"
description: |-
  Manages the RouterOS `/queue/interface` menu.
---

# Resource: routeros_queue_interface

Manages the RouterOS `/queue/interface` menu.

## Example Usage

```terraform
resource "routeros_queue_interface" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # interface = "replace-me"
  # queue = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `queue` - (Optional) Type: `string`. RouterOS `queue`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_queue_interface.example 'home::*3'
```
