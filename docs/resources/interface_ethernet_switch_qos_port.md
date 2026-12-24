---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_switch_qos_port"
description: |-
  Manages RouterOS `/interface/ethernet/switch/qos/port`.
---

# Resource: routeros_interface_ethernet_switch_qos_port

Manages RouterOS `/interface/ethernet/switch/qos/port`. Only on hardware that has this menu.

## Example Usage

```terraform
resource "routeros_interface_ethernet_switch_qos_port" "uplink" {
  name    = "ether1"
  profile = "default"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `egress_rate_queue0` - (Optional) Type: `string`. RouterOS `egress-rate-queue0`.
* `egress_rate_queue1` - (Optional) Type: `string`. RouterOS `egress-rate-queue1`.
* `egress_rate_queue2` - (Optional) Type: `string`. RouterOS `egress-rate-queue2`.
* `egress_rate_queue3` - (Optional) Type: `string`. RouterOS `egress-rate-queue3`.
* `egress_rate_queue4` - (Optional) Type: `string`. RouterOS `egress-rate-queue4`.
* `egress_rate_queue5` - (Optional) Type: `string`. RouterOS `egress-rate-queue5`.
* `egress_rate_queue6` - (Optional) Type: `string`. RouterOS `egress-rate-queue6`.
* `egress_rate_queue7` - (Optional) Type: `string`. RouterOS `egress-rate-queue7`.
* `map` - (Optional) Type: `string`. RouterOS `map`.
* `name` - (Required) Type: `string`. Existing row to manage, such as `ether1`. Changing it manages another row.
* `profile` - (Optional) Type: `string`. RouterOS `profile`.
* `trust_l2` - (Optional) Type: `string`. RouterOS `trust-l2`.
* `trust_l3` - (Optional) Type: `string`. RouterOS `trust-l3`.
* `tx_manager` - (Optional) Type: `string`. RouterOS `tx-manager`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_interface_ethernet_switch_qos_port.example '*3'
terraform import routeros_interface_ethernet_switch_qos_port.example 'home/*3'
```
