---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_poe_settings"
description: |-
  Manages RouterOS `/interface/ethernet/poe/settings`.
---

# Resource: routeros_interface_ethernet_poe_settings

Manages RouterOS `/interface/ethernet/poe/settings`. Only on hardware that has this menu.

## Example Usage

```terraform
resource "routeros_interface_ethernet_poe_settings" "poe" {
  psu_max_power = "96W"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `jack1_max_power` - (Optional) Type: `string`. RouterOS `jack1-max-power`.
* `jack2_max_power` - (Optional) Type: `string`. RouterOS `jack2-max-power`.
* `jack_max_power` - (Optional) Type: `string`. RouterOS `jack-max-power`.
* `poe_in_max_power` - (Optional) Type: `string`. RouterOS `poe-in-max-power`.
* `psu1_max_power` - (Optional) Type: `string`. RouterOS `psu1-max-power`.
* `psu2_max_power` - (Optional) Type: `string`. RouterOS `psu2-max-power`.
* `psu_max_power` - (Optional) Type: `string`. RouterOS `psu-max-power`.
* `x2pin1_max_power` - (Optional) Type: `string`. RouterOS `2pin1-max-power`.
* `x2pin2_max_power` - (Optional) Type: `string`. RouterOS `2pin2-max-power`.
* `x2pin_max_power` - (Optional) Type: `string`. RouterOS `2pin-max-power`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_interface_ethernet_poe_settings.example home
```
