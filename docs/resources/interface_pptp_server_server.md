---
subcategory: "Interface"
page_title: "RouterOS: routeros_interface_pptp_server_server"
description: |-
  Manages the RouterOS `/interface/pptp-server/server` menu.
---

# Resource: routeros_interface_pptp_server_server

Manages the RouterOS `/interface/pptp-server/server` menu.

## Example Usage

```terraform
resource "routeros_interface_pptp_server_server" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # authentication = "replace-me"
  # default_profile = "replace-me"
  # enabled = true
  # keepalive_timeout = 0
  # max_mru = 0
  # max_mtu = 0
  # mrru = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `authentication` - (Optional) Type: `string`. RouterOS `authentication`.
* `default_profile` - (Optional) Type: `string`. RouterOS `default-profile`.
* `enabled` - (Optional) Type: `bool`. RouterOS `enabled`.
* `keepalive_timeout` - (Optional) Type: `number`. RouterOS `keepalive-timeout`.
* `max_mru` - (Optional) Type: `number`. RouterOS `max-mru`.
* `max_mtu` - (Optional) Type: `number`. RouterOS `max-mtu`.
* `mrru` - (Optional) Type: `string`. RouterOS `mrru`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_interface_pptp_server_server.this 'home'
```
