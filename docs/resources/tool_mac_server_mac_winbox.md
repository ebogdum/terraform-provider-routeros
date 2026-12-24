---
subcategory: "Tool"
page_title: "RouterOS: routeros_tool_mac_server_mac_winbox"
description: |-
  Manages the RouterOS `/tool/mac-server/mac-winbox` menu.
---

# Resource: routeros_tool_mac_server_mac_winbox

Manages the RouterOS `/tool/mac-server/mac-winbox` menu.

## Example Usage

```terraform
resource "routeros_tool_mac_server_mac_winbox" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # allowed_interface_list = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allowed_interface_list` - (Optional) Type: `string`. RouterOS `allowed-interface-list`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_tool_mac_server_mac_winbox.this 'home'
```
