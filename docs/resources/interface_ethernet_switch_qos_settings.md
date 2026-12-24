---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_switch_qos_settings"
description: |-
  Manages RouterOS `/interface/ethernet/switch/qos/settings`.
---

# Resource: routeros_interface_ethernet_switch_qos_settings

Manages RouterOS `/interface/ethernet/switch/qos/settings`. Only on hardware that has this menu.

## Example Usage

```terraform
resource "routeros_interface_ethernet_switch_qos_settings" "qos" {
  multicast_buffers = "10"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `mirror_buffers` - (Optional) Type: `string`. RouterOS `mirror-buffers`.
* `mirror_profile` - (Optional) Type: `string`. RouterOS `mirror-profile`.
* `multicast_buffers` - (Optional) Type: `string`. RouterOS `multicast-buffers`.
* `shared_buffers` - (Optional) Type: `string`. RouterOS `shared-buffers`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_interface_ethernet_switch_qos_settings.example home
```
