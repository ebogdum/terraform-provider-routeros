---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_vpls"
description: |-
  Manages the RouterOS `/interface/vpls` menu.
---

# Resource: routeros_interface_vpls

Manages the RouterOS `/interface/vpls` menu.

Needs a working MPLS and LDP setup.

## Example Usage

```terraform
resource "routeros_interface_vpls" "vpls_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # arp = "enabled"
  # arp_timeout = "1h"
  # bridge = "bridge1"
  # bridge_cost = "replace-me"
  # bridge_horizon = "replace-me"
  # bridge_pvid = "replace-me"
  # cisco_static_id = "replace-me"
  # mac_address = "10.99.0.0/24"
  # mtu = 1500
  # pw_control_word = "replace-me"
  # pw_l2mtu = "replace-me"
  # pw_type = "replace-me"
  # vpls_id = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `arp` - (Optional) Type: `string`. RouterOS `arp`.
* `arp_timeout` - (Optional) Type: `string`. RouterOS `arp-timeout`.
* `bridge` - (Optional) Type: `string`. RouterOS `bridge`.
* `bridge_cost` - (Optional) Type: `string`. RouterOS `bridge-cost`.
* `bridge_horizon` - (Optional) Type: `string`. RouterOS `bridge-horizon`.
* `bridge_pvid` - (Optional) Type: `string`. RouterOS `bridge-pvid`.
* `cisco_static_id` - (Optional) Type: `string`. RouterOS `cisco-static-id`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disable_running_check` - (Optional) Type: `string`. RouterOS `disable-running-check`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `mtu` - (Optional) Type: `number`. RouterOS `mtu`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `peer` - (Optional) Type: `string`. RouterOS `peer`.
* `pw_control_word` - (Optional) Type: `string`. RouterOS `pw-control-word`.
* `pw_l2mtu` - (Optional) Type: `string`. RouterOS `pw-l2mtu`.
* `pw_type` - (Optional) Type: `string`. RouterOS `pw-type`.
* `vpls_id` - (Optional) Type: `string`. RouterOS `vpls-id`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `bgp_signaled` - (Read-only) Type: `bool`. RouterOS `bgp-signaled`.
* `bgp_vpls` - (Read-only) Type: `string`. RouterOS `bgp-vpls`.
* `bgp_vpls_prefix` - (Read-only) Type: `string`. RouterOS `bgp-vpls-prefix`.
* `cisco_bgp_signaled` - (Read-only) Type: `bool`. RouterOS `cisco-bgp-signaled`.
* `local_label` - (Read-only) Type: `number`. RouterOS `local-label`.
* `remote_group` - (Read-only) Type: `number`. RouterOS `remote-group`.
* `remote_label` - (Read-only) Type: `number`. RouterOS `remote-label`.
* `remote_peer` - (Read-only) Type: `string`. RouterOS `remote-peer`.
* `remote_status` - (Read-only) Type: `string`. RouterOS `remote-status`.
* `te_tunnel` - (Read-only) Type: `number`. RouterOS `te-tunnel`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_vpls.example '*3'

# Named router
terraform import routeros_interface_vpls.example 'home/*3'

# By name
terraform import routeros_interface_vpls.example 'home/my-resource-name'
```
