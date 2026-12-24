---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_dot1x_server"
description: |-
  Manages the RouterOS `/interface/dot1x/server` menu.
---

# Resource: routeros_interface_dot1x_server

Manages the RouterOS `/interface/dot1x/server` menu.

Set the interface it attaches to.

## Example Usage

```terraform
resource "routeros_interface_dot1x_server" "server_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # accounting = true
  # auth_timeout = "6000"
  # auth_types = "1"
  # guest_vlan_id = "replace-me"
  # interface = "ether1"
  # interim_update = "1h"
  # mac_auth_mode = "mac-as-username"
  # radius_mac_format = "xx:xx:xx:xx:xx:xx"
  # reauth_timeout = "replace-me"
  # reject_vlan_id = "replace-me"
  # retrans_timeout = "3000"
  # server_fail_vlan_id = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `accounting` - (Optional) Type: `bool`. RouterOS `accounting`.
* `auth_timeout` - (Optional) Type: `string`. RouterOS `auth-timeout`.
* `auth_types` - (Optional) Type: `string`. RouterOS `auth-types`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `guest_vlan_id` - (Optional) Type: `string`. RouterOS `guest-vlan-id`.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `interim_update` - (Optional) Type: `string`. RouterOS `interim-update`.
* `mac_auth_mode` - (Optional) Type: `string`. RouterOS `mac-auth-mode`.
* `radius_mac_format` - (Optional) Type: `string`. RouterOS `radius-mac-format`.
* `reauth_timeout` - (Optional) Type: `string`. RouterOS `reauth-timeout`.
* `reject_vlan_id` - (Optional) Type: `string`. RouterOS `reject-vlan-id`.
* `retrans_timeout` - (Optional) Type: `string`. RouterOS `retrans-timeout`.
* `server_fail_vlan_id` - (Optional) Type: `string`. RouterOS `server-fail-vlan-id`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `mac` - (Read-only) Type: `string`. RouterOS `mac`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_dot1x_server.example '*3'

# Named router
terraform import routeros_interface_dot1x_server.example 'home/*3'
```
