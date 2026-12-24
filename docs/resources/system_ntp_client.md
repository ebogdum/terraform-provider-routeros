---
subcategory: "NTP"
page_title: "RouterOS: routeros_system_ntp_client"
description: |-
  Manages the RouterOS `/system/ntp/client` menu.
---

# Resource: routeros_system_ntp_client

Manages the RouterOS `/system/ntp/client` menu.

## Example Usage

```terraform
resource "routeros_system_ntp_client" "client_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # enabled = false
  # mode = "replace-me"
  # servers = "replace-me"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `enabled` - (Optional) Type: `bool`. RouterOS `enabled`.
* `mode` - (Optional) Type: `string`. RouterOS `mode`.
* `servers` - (Optional) Type: `string`. RouterOS `servers`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `freq_drift` - (Read-only) Type: `number`. RouterOS `freq-drift`.
* `status` - (Read-only) Type: `string`. RouterOS `status`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_system_ntp_client.this 'home'
```
