---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_bandwidth_server"
description: |-
  Manages the RouterOS `/tool/bandwidth-server` menu.
---

# Resource: routeros_tool_bandwidth_server

Manages the RouterOS `/tool/bandwidth-server` menu.

## Example Usage

```terraform
resource "routeros_tool_bandwidth_server" "bandwidth_server_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # allocate_udp_ports_from = 0
  # allowed_addresses4 = "replace-me"
  # allowed_addresses6 = "replace-me"
  # authenticate = false
  # enabled = false
  # max_sessions = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allocate_udp_ports_from` - (Optional) Type: `number`. Beginning of UDP port range
* `allowed_addresses4` - (Optional) Type: `string`. RouterOS `allowed-addresses4`.
* `allowed_addresses6` - (Optional) Type: `string`. RouterOS `allowed-addresses6`.
* `authenticate` - (Optional) Type: `bool`. Communicate only with authenticated clients
* `enabled` - (Optional) Type: `bool`. Defines whether bandwidth server is enabled or not
* `max_sessions` - (Optional) Type: `number`. Maximal simultaneous test count

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_tool_bandwidth_server.this 'home'
```
