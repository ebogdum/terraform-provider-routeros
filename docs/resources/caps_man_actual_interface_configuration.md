---
subcategory: "System & misc"
page_title: "RouterOS: routeros_caps_man_actual_interface_configuration"
description: |-
  Manages the RouterOS `/caps-man/actual-interface-configuration` menu.
---

# Resource: routeros_caps_man_actual_interface_configuration

Manages the RouterOS `/caps-man/actual-interface-configuration` menu.

Read-only: CAPsMAN fills this table. Import a row to follow it.

## Example Usage

```terraform
resource "routeros_caps_man_actual_interface_configuration" "actual_interface_configuration_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_caps_man_actual_interface_configuration.example '*3'

# Named router
terraform import routeros_caps_man_actual_interface_configuration.example 'home/*3'
```
