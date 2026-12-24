---
subcategory: "NTP"
page_title: "RouterOS: routeros_system_ntp_server"
description: |-
  Manages the RouterOS `/system/ntp/server` menu.
---

# Resource: routeros_system_ntp_server

Manages the RouterOS `/system/ntp/server` menu.

## Example Usage

```terraform
resource "routeros_system_ntp_server" "server_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # auth_key = "REDACTED"
  # broadcast = false
  # broadcast_addresses = "replace-me"
  # enabled = false
  # local_clock_stratum = 0
  # manycast = false
  # multicast = false
  # use_local_clock = false
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `auth_key` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `broadcast` - (Optional) Type: `bool`. RouterOS `broadcast`.
* `broadcast_addresses` - (Optional) Type: `string`. RouterOS `broadcast-addresses`.
* `enabled` - (Optional) Type: `bool`. RouterOS `enabled`.
* `local_clock_stratum` - (Optional) Type: `number`. RouterOS `local-clock-stratum`.
* `manycast` - (Optional) Type: `bool`. RouterOS `manycast`.
* `multicast` - (Optional) Type: `bool`. RouterOS `multicast`.
* `use_local_clock` - (Optional) Type: `bool`. RouterOS `use-local-clock`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_system_ntp_server.this 'home'
```
