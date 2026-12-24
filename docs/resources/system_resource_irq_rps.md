---
subcategory: "System"
page_title: "RouterOS: routeros_system_resource_irq_rps"
description: |-
  Manages the RouterOS `/system/resource/irq/rps` menu.
---

# Resource: routeros_system_resource_irq_rps

Manages the RouterOS `/system/resource/irq/rps` menu.

## Example Usage

```terraform
resource "routeros_system_resource_irq_rps" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # disabled = true
  # name = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `name` - (Optional) Type: `string`. Interface name of the fixed row to adopt (e.g. `ether1`).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_system_resource_irq_rps.example 'home::*3'
```
