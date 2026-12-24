---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_switch_qos_tx_manager"
description: |-
  Manages RouterOS `/interface/ethernet/switch/qos/tx-manager`.
---

# Resource: routeros_interface_ethernet_switch_qos_tx_manager

Manages RouterOS `/interface/ethernet/switch/qos/tx-manager`. Only on hardware that has this menu.

## Example Usage

```terraform
resource "routeros_interface_ethernet_switch_qos_tx_manager" "tx" {
  name = "uplinks"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `queue_buffers` - (Optional) Type: `string`. RouterOS `queue-buffers`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_interface_ethernet_switch_qos_tx_manager.example '*3'
terraform import routeros_interface_ethernet_switch_qos_tx_manager.example 'home/*3'
```
