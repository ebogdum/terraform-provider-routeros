---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_switch_qos_profile"
description: |-
  Manages RouterOS `/interface/ethernet/switch/qos/profile`.
---

# Resource: routeros_interface_ethernet_switch_qos_profile

Manages RouterOS `/interface/ethernet/switch/qos/profile`. Only on hardware that has this menu.

## Example Usage

```terraform
resource "routeros_interface_ethernet_switch_qos_profile" "voice" {
  name          = "voice"
  dscp          = "46"
  traffic_class = "5"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `automap` - (Optional) Type: `bool`. RouterOS `automap`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dscp` - (Optional) Type: `string`. RouterOS `dscp`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `pcp` - (Optional) Type: `string`. RouterOS `pcp`.
* `traffic_class` - (Optional) Type: `string`. RouterOS `traffic-class`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_interface_ethernet_switch_qos_profile.example '*3'
terraform import routeros_interface_ethernet_switch_qos_profile.example 'home/*3'
```
