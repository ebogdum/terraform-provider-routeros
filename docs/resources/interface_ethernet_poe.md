---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_poe"
description: |-
  Manages the RouterOS `/interface/ethernet/poe` menu.
---

# Resource: routeros_interface_ethernet_poe

Manages the RouterOS `/interface/ethernet/poe` menu.

Needs a board with PoE ports.

## Example Usage

```terraform
resource "routeros_interface_ethernet_poe" "poe_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # export = "replace-me"
  # monitor = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `poe_out` - (Optional) Type: `string`. RouterOS `poe-out`.
* `poe_priority` - (Optional) Type: `string`. RouterOS `poe-priority`.
* `poe_voltage` - (Optional) Type: `string`. RouterOS `poe-voltage`.
* `power_cycle_interval` - (Optional) Type: `string`. RouterOS `power-cycle-interval`.
* `power_cycle_ping_address` - (Optional) Type: `string`. RouterOS `power-cycle-ping-address`.
* `power_cycle_ping_enabled` - (Optional) Type: `string`. RouterOS `power-cycle-ping-enabled`.
* `power_cycle_ping_timeout` - (Optional) Type: `string`. RouterOS `power-cycle-ping-timeout`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `ether1_poe_in_long_cable` - (Read-only) Type: `string`. Not a property of this menu. **Deprecated.** RouterOS has no such property here.
* `jack1_max_power` - (Read-only) Type: `string`. Not a property of this menu. **Deprecated.** `routeros_interface_ethernet_poe_settings` has it.
* `jack2_max_power` - (Read-only) Type: `string`. Not a property of this menu. **Deprecated.** `routeros_interface_ethernet_poe_settings` has it.
* `jack_max_power` - (Read-only) Type: `string`. Not a property of this menu. **Deprecated.** `routeros_interface_ethernet_poe_settings` has it.
* `poe_in_max_power` - (Read-only) Type: `string`. Not a property of this menu. **Deprecated.** `routeros_interface_ethernet_poe_settings` has it.
* `power_cycle` - (Read-only) Type: `string`. Not a property of this menu. **Deprecated.** RouterOS has no such property here.
* `print` - (Read-only) Type: `string`. Not a property of this menu. **Deprecated.** RouterOS has no such property here.
* `psu1_max_power` - (Read-only) Type: `string`. Not a property of this menu. **Deprecated.** `routeros_interface_ethernet_poe_settings` has it.
* `psu2_max_power` - (Read-only) Type: `string`. Not a property of this menu. **Deprecated.** `routeros_interface_ethernet_poe_settings` has it.
* `psu_max_power` - (Read-only) Type: `string`. Not a property of this menu. **Deprecated.** `routeros_interface_ethernet_poe_settings` has it.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_ethernet_poe.example '*3'

# Named router
terraform import routeros_interface_ethernet_poe.example 'home/*3'

# By name
terraform import routeros_interface_ethernet_poe.example 'home/my-resource-name'
```
