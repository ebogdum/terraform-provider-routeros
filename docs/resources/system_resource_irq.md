---
subcategory: "System"
page_title: "RouterOS: routeros_system_resource_irq"
description: |-
  Manages the RouterOS `/system/resource/irq` menu.
---

# Resource: routeros_system_resource_irq

Manages the RouterOS `/system/resource/irq` menu.

## Example Usage

```terraform
resource "routeros_system_resource_irq" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # cpu = "replace-me"
  # irq = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `cpu` - (Optional) Type: `string`. RouterOS `cpu`.
* `irq` - (Optional) Type: `string`. IRQ number of the fixed row to adopt (sets its CPU affinity).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_system_resource_irq.example 'home::*3'
```
