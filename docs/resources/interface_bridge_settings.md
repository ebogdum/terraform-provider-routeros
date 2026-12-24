---
subcategory: "Bridge"
page_title: "RouterOS: routeros_interface_bridge_settings"
description: |-
  Manages the RouterOS `/interface/bridge/settings` menu.
---

# Resource: routeros_interface_bridge_settings

Manages the RouterOS `/interface/bridge/settings` menu.

## Example Usage

```terraform
resource "routeros_interface_bridge_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # allow_fast_path = false
  # use_ip_firewall = false
  # use_ip_firewall_for_pppoe = false
  # use_ip_firewall_for_vlan = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allow_fast_path` - (Optional) Type: `bool`. RouterOS `allow-fast-path`.
* `use_ip_firewall` - (Optional) Type: `bool`. RouterOS `use-ip-firewall`.
* `use_ip_firewall_for_pppoe` - (Optional) Type: `bool`. RouterOS `use-ip-firewall-for-pppoe`.
* `use_ip_firewall_for_vlan` - (Optional) Type: `bool`. RouterOS `use-ip-firewall-for-vlan`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `bridge_fast_forward_bytes` - (Read-only) Type: `number`. RouterOS `bridge-fast-forward-bytes`.
* `bridge_fast_forward_packets` - (Read-only) Type: `number`. RouterOS `bridge-fast-forward-packets`.
* `bridge_fast_path_active` - (Read-only) Type: `bool`. RouterOS `bridge-fast-path-active`.
* `bridge_fast_path_bytes` - (Read-only) Type: `number`. RouterOS `bridge-fast-path-bytes`.
* `bridge_fast_path_packets` - (Read-only) Type: `number`. RouterOS `bridge-fast-path-packets`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_interface_bridge_settings.this 'home'
```
