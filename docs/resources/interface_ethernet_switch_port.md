---
subcategory: "Interface"
page_title: "RouterOS: routeros_interface_ethernet_switch_port"
description: |-
  Manages the RouterOS `/interface/ethernet/switch/port` menu.
---

# Resource: routeros_interface_ethernet_switch_port

Manages the RouterOS `/interface/ethernet/switch/port` menu.

## Example Usage

```terraform
resource "routeros_interface_ethernet_switch_port" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # default_vlan_id = 0
  # name = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `default_vlan_id` - (Optional) Type: `string`. RouterOS `default-vlan-id`. A number, or `auto`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `egress_rate` - (Optional) Type: `string`. RouterOS `egress-rate`.
* `ingress_rate` - (Optional) Type: `string`. RouterOS `ingress-rate`.
* `l3_hw_offloading` - (Optional) Type: `bool`. RouterOS `l3-hw-offloading`.
* `limit_broadcasts` - (Optional) Type: `bool`. RouterOS `limit-broadcasts`.
* `limit_unknown_multicasts` - (Optional) Type: `bool`. RouterOS `limit-unknown-multicasts`.
* `limit_unknown_unicasts` - (Optional) Type: `bool`. RouterOS `limit-unknown-unicasts`.
* `mirror_egress` - (Optional) Type: `bool`. RouterOS `mirror-egress`.
* `mirror_ingress` - (Optional) Type: `bool`. RouterOS `mirror-ingress`.
* `mirror_ingress_target` - (Optional) Type: `string`. RouterOS `mirror-ingress-target`.
* `storm_rate` - (Optional) Type: `string`. RouterOS `storm-rate`.
* `vlan_header` - (Optional) Type: `string`. RouterOS `vlan-header`.
* `vlan_mode` - (Optional) Type: `string`. RouterOS `vlan-mode`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `switch` - (Read-only) Type: `string`. RouterOS `switch`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_interface_ethernet_switch_port.example 'home::*3'
```
