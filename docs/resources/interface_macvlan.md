---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_macvlan"
description: |-
  Manages the RouterOS `/interface/macvlan` menu.
---

# Resource: routeros_interface_macvlan

Manages the RouterOS `/interface/macvlan` menu.

Needs an existing base interface.

## Example Usage

```terraform
resource "routeros_interface_macvlan" "macvlan_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # arp = "replace-me"
  # arp_timeout = "replace-me"
  # mac_address = "10.99.0.0/24"
  # mode = "replace-me"
  # mtu = "replace-me"
  # name = "tf-example"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `arp` - (Optional) Type: `string`. RouterOS `arp`.
* `arp_timeout` - (Optional) Type: `string`. RouterOS `arp-timeout`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `loop_protect` - (Optional) Type: `string`. RouterOS `loop-protect`.
* `loop_protect_disable_time` - (Optional) Type: `string`. RouterOS `loop-protect-disable-time`.
* `loop_protect_send_interval` - (Optional) Type: `string`. RouterOS `loop-protect-send-interval`.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `mode` - (Optional) Type: `string`. RouterOS `mode`.
* `mtu` - (Optional) Type: `string`. RouterOS `mtu`.
* `name` - (Optional) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_macvlan.example '*3'

# Named router
terraform import routeros_interface_macvlan.example 'home/*3'

# By name
terraform import routeros_interface_macvlan.example 'home/my-resource-name'
```
