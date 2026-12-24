---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_switch_l3hw_settings"
description: |-
  Manages RouterOS `/interface/ethernet/switch/l3hw-settings`.
---

# Resource: routeros_interface_ethernet_switch_l3hw_settings

Manages RouterOS `/interface/ethernet/switch/l3hw-settings`. Only on hardware that has this menu.

## Example Usage

```terraform
resource "routeros_interface_ethernet_switch_l3hw_settings" "l3hw" {
  ipv6_hw = true
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `autorestart` - (Optional) Type: `bool`. RouterOS `autorestart`.
* `icmp_reply_on_error` - (Optional) Type: `bool`. RouterOS `icmp-reply-on-error`.
* `ipv6_hw` - (Optional) Type: `bool`. RouterOS `ipv6-hw`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_interface_ethernet_switch_l3hw_settings.example home
```
