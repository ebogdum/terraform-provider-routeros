---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_switch_l3hw_settings_advanced"
description: |-
  Manages RouterOS `/interface/ethernet/switch/l3hw-settings/advanced`.
---

# Resource: routeros_interface_ethernet_switch_l3hw_settings_advanced

Manages RouterOS `/interface/ethernet/switch/l3hw-settings/advanced`. Only on hardware that has this menu.

## Example Usage

```terraform
resource "routeros_interface_ethernet_switch_l3hw_settings_advanced" "l3hw" {
  neigh_keepalive_interval = "15s"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `neigh_discovery_burst_delay` - (Optional) Type: `string`. RouterOS `neigh-discovery-burst-delay`.
* `neigh_discovery_burst_limit` - (Optional) Type: `string`. RouterOS `neigh-discovery-burst-limit`.
* `neigh_discovery_interval` - (Optional) Type: `string`. RouterOS `neigh-discovery-interval`.
* `neigh_dump_retries` - (Optional) Type: `string`. RouterOS `neigh-dump-retries`.
* `neigh_keepalive_interval` - (Optional) Type: `string`. RouterOS `neigh-keepalive-interval`.
* `route_index_delay_max` - (Optional) Type: `string`. RouterOS `route-index-delay-max`.
* `route_index_delay_min` - (Optional) Type: `string`. RouterOS `route-index-delay-min`.
* `route_queue_limit_high` - (Optional) Type: `string`. RouterOS `route-queue-limit-high`.
* `route_queue_limit_low` - (Optional) Type: `string`. RouterOS `route-queue-limit-low`.
* `shwp_reset_counter` - (Optional) Type: `string`. RouterOS `shwp-reset-counter`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_interface_ethernet_switch_l3hw_settings_advanced.example home
```
