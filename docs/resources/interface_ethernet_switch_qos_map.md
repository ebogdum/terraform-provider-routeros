---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_switch_qos_map"
description: |-
  Manages RouterOS `/interface/ethernet/switch/qos/map`.
---

# Resource: routeros_interface_ethernet_switch_qos_map

Manages RouterOS `/interface/ethernet/switch/qos/map`. Only on hardware that has this menu.

## Example Usage

```terraform
resource "routeros_interface_ethernet_switch_qos_map" "map" {
  name = "trusted"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `name` - (Required) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_interface_ethernet_switch_qos_map.example '*3'
terraform import routeros_interface_ethernet_switch_qos_map.example 'home/*3'
```
