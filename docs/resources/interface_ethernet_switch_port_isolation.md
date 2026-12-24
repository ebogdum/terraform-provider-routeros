---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_switch_port_isolation"
description: |-
  Manages the RouterOS `/interface/ethernet/switch/port-isolation` menu.
---

# Resource: routeros_interface_ethernet_switch_port_isolation

Manages the RouterOS `/interface/ethernet/switch/port-isolation` menu.

## Example Usage

```terraform
resource "routeros_interface_ethernet_switch_port_isolation" "port_isolation_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # forwarding_override = "ether5"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `forwarding_override` - (Optional) Type: `string`. Name of the switch port this port may forward to, overriding the default isolation. Empty means no override.
* `name` - (Optional) Type: `string`. Port name of the fixed row to adopt (e.g. `ether1`).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `forward_to` - (Read-only) Type: `string`. RouterOS `forward-to`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `override` - (Read-only) Type: `string`. RouterOS `override`.
* `switch` - (Read-only) Type: `string`. RouterOS `switch`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_ethernet_switch_port_isolation.example '*3'

# Named router
terraform import routeros_interface_ethernet_switch_port_isolation.example 'home/*3'

# By name
terraform import routeros_interface_ethernet_switch_port_isolation.example 'home/my-resource-name'
```
