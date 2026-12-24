---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface"
description: |-
  Manages the RouterOS `/interface` menu.
---

# Resource: routeros_interface

Manages the RouterOS `/interface` menu.

Manages one existing interface, selected by `name`. To create an interface, use the resource for its type, such as `routeros_interface_bridge` or `routeros_interface_wireguard`.

## Example Usage

```terraform
resource "routeros_interface" "interface_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # mtu = 1500
  # name = "tf-example"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `mtu` - (Optional) Type: `string`. A number, or `auto`.
* `name` - (Optional) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `actual_mtu` - (Read-only) Type: `number`. RouterOS `actual-mtu`.
* `answer_time` - (Read-only) Type: `string`. RouterOS `answer-time`.
* `caps` - (Read-only) Type: `number`. RouterOS `caps`.
* `default_name` - (Read-only) Type: `string`. RouterOS `default-name`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `fp_rps_drop` - (Read-only) Type: `number`. RouterOS `fp-rps-drop`.
* `fp_rx_byte` - (Read-only) Type: `number`. RouterOS `fp-rx-byte`.
* `fp_rx_packet` - (Read-only) Type: `number`. RouterOS `fp-rx-packet`.
* `fp_tx_byte` - (Read-only) Type: `number`. RouterOS `fp-tx-byte`.
* `fp_tx_packet` - (Read-only) Type: `number`. RouterOS `fp-tx-packet`.
* `fp_tx_rx_packet_rate` - (Read-only) Type: `string`. RouterOS `fp-tx-rx-packet-rate`.
* `fp_tx_rx_rate` - (Read-only) Type: `string`. RouterOS `fp-tx-rx-rate`.
* `inactive` - (Read-only) Type: `bool`. RouterOS `inactive`.
* `last_link_down_time` - (Read-only) Type: `string`. RouterOS `last-link-down-time`.
* `last_link_up_time` - (Read-only) Type: `string`. RouterOS `last-link-up-time`.
* `link` - (Read-only) Type: `number`. RouterOS `link`.
* `link_downs` - (Read-only) Type: `number`. RouterOS `link-downs`.
* `mac_address` - (Read-only) Type: `string`. RouterOS `mac-address`.
* `nodefname` - (Read-only) Type: `string`. RouterOS `nodefname`.
* `notrunning` - (Read-only) Type: `string`. RouterOS `notrunning`.
* `passthrough` - (Read-only) Type: `bool`. RouterOS `passthrough`.
* `reset_traffic_counters` - (Read-only) Type: `string`. RouterOS `reset-traffic-counters`.
* `running` - (Read-only) Type: `bool`. RouterOS `running`.
* `rx_byte` - (Read-only) Type: `number`. RouterOS `rx-byte`.
* `rx_drop` - (Read-only) Type: `number`. RouterOS `rx-drop`.
* `rx_error` - (Read-only) Type: `number`. RouterOS `rx-error`.
* `rx_packet` - (Read-only) Type: `number`. RouterOS `rx-packet`.
* `slave` - (Read-only) Type: `bool`. RouterOS `slave`.
* `torch` - (Read-only) Type: `string`. RouterOS `torch`.
* `tx_byte` - (Read-only) Type: `number`. RouterOS `tx-byte`.
* `tx_drop` - (Read-only) Type: `number`. RouterOS `tx-drop`.
* `tx_error` - (Read-only) Type: `number`. RouterOS `tx-error`.
* `tx_packet` - (Read-only) Type: `number`. RouterOS `tx-packet`.
* `tx_queue_drop` - (Read-only) Type: `number`. RouterOS `tx-queue-drop`.
* `tx_queue_drops` - (Read-only) Type: `string`. RouterOS `tx-queue-drops`.
* `tx_rx_bytes` - (Read-only) Type: `string`. RouterOS `tx-rx-bytes`.
* `tx_rx_drops` - (Read-only) Type: `string`. RouterOS `tx-rx-drops`.
* `tx_rx_errors` - (Read-only) Type: `string`. RouterOS `tx-rx-errors`.
* `tx_rx_packet_rate` - (Read-only) Type: `string`. RouterOS `tx-rx-packet-rate`.
* `tx_rx_packets` - (Read-only) Type: `string`. RouterOS `tx-rx-packets`.
* `tx_rx_rate` - (Read-only) Type: `string`. RouterOS `tx-rx-rate`.
* `type` - (Read-only) Type: `string`. RouterOS `type`.
* `vrf` - (Read-only) Type: `string`. RouterOS `vrf`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface.example '*3'

# Named router
terraform import routeros_interface.example 'home/*3'

# By name
terraform import routeros_interface.example 'home/my-resource-name'
```
