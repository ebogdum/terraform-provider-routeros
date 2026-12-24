---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_mac_server_ping"
description: |-
  Manages the RouterOS `/tool/mac-server/ping` menu.
---

# Resource: routeros_tool_mac_server_ping

Manages the RouterOS `/tool/mac-server/ping` menu.

## Example Usage

```terraform
resource "routeros_tool_mac_server_ping" "ping_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # enabled = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `enabled` - (Optional) Type: `string`. RouterOS `enabled`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_tool_mac_server_ping.this 'home'
```
