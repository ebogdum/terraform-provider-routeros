---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_switch_rule"
description: |-
  Manages the RouterOS `/interface/ethernet/switch/rule` menu.
---

# Resource: routeros_interface_ethernet_switch_rule

Manages the RouterOS `/interface/ethernet/switch/rule` menu.

Needs a board with a switch chip.

## Example Usage

```terraform
resource "routeros_interface_ethernet_switch_rule" "rule_example" {
  # router = "my-router"  # which router to target; omit for the default
  switch          = "switch1"
  ports           = "ether2"
  src_mac_address = "02:00:00:00:00:01/FF:FF:FF:FF:FF:FF"
  redirect_to_cpu = true
  comment         = "managed by terraform"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `copy_to_cpu` - (Optional) Type: `bool`. RouterOS `copy-to-cpu`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dscp` - (Optional) Type: `string`. RouterOS `dscp`.
* `dst_address` - (Optional) Type: `string`. RouterOS `dst-address`.
* `dst_address6` - (Optional) Type: `string`. RouterOS `dst-address6`.
* `dst_mac_address` - (Optional) Type: `string`. RouterOS `dst-mac-address`.
* `dst_port` - (Optional) Type: `string`. RouterOS `dst-port`.
* `flow_label` - (Optional) Type: `string`. RouterOS `flow-label`.
* `keep_qos_fields` - (Optional) Type: `bool`. RouterOS `keep-qos-fields`.
* `mac_protocol` - (Optional) Type: `string`. RouterOS `mac-protocol`.
* `mirror` - (Optional) Type: `bool`. RouterOS `mirror`.
* `new_dst_ports` - (Optional) Type: `string`. RouterOS `new-dst-ports`.
* `new_qos_profile` - (Optional) Type: `string`. RouterOS `new-qos-profile`.
* `new_vlan_id` - (Optional) Type: `string`. RouterOS `new-vlan-id`.
* `new_vlan_priority` - (Optional) Type: `string`. RouterOS `new-vlan-priority`.
* `ports` - (Optional) Type: `string`. RouterOS `ports`.
* `protocol` - (Optional) Type: `string`. RouterOS `protocol`.
* `rate` - (Optional) Type: `string`. RouterOS `rate`.
* `redirect_to_cpu` - (Optional) Type: `bool`. RouterOS `redirect-to-cpu`.
* `src_address` - (Optional) Type: `string`. RouterOS `src-address`.
* `src_address6` - (Optional) Type: `string`. RouterOS `src-address6`.
* `src_mac_address` - (Optional) Type: `string`. RouterOS `src-mac-address`.
* `src_port` - (Optional) Type: `string`. RouterOS `src-port`.
* `switch` - (Optional) Type: `string`. RouterOS `switch`.
* `traffic_class` - (Optional) Type: `string`. RouterOS `traffic-class`.
* `vlan_header` - (Optional) Type: `string`. RouterOS `vlan-header`.
* `vlan_id` - (Optional) Type: `string`. RouterOS `vlan-id`.
* `vlan_priority` - (Optional) Type: `string`. RouterOS `vlan-priority`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_ethernet_switch_rule.example '*3'

# Named router
terraform import routeros_interface_ethernet_switch_rule.example 'home/*3'
```
