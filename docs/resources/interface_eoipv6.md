---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_eoipv6"
description: |-
  Manages the RouterOS `/interface/eoipv6` menu.
---

# Resource: routeros_interface_eoipv6

Manages the RouterOS `/interface/eoipv6` menu.

## Example Usage

```terraform
resource "routeros_interface_eoipv6" "eoipv6_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"
  remote_address = "10.99.0.1"
  tunnel_id = "1"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # arp = "replace-me"
  # arp_timeout = "replace-me"
  # ipsec_secret = "REDACTED"
  # local_address = "10.99.0.1"
  # mac_address = "10.99.0.0/24"
  # mtu = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `arp` - (Optional) Type: `string`. RouterOS `arp`.
* `arp_timeout` - (Optional) Type: `string`. RouterOS `arp-timeout`.
* `clamp_tcp_mss` - (Optional) Type: `string`. RouterOS `clamp-tcp-mss`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dont_fragment` - (Optional) Type: `string`. RouterOS `dont-fragment`.
* `dscp` - (Optional) Type: `string`. RouterOS `dscp`.
* `ipsec_secret` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `keepalive` - (Optional) Type: `string`. RouterOS `keepalive`.
* `local_address` - (Optional) Type: `string`. RouterOS `local-address`.
* `loop_protect` - (Optional) Type: `string`. RouterOS `loop-protect`.
* `loop_protect_disable_time` - (Optional) Type: `string`. RouterOS `loop-protect-disable-time`.
* `loop_protect_send_interval` - (Optional) Type: `string`. RouterOS `loop-protect-send-interval`.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `mtu` - (Optional) Type: `string`. RouterOS `mtu`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `remote_address` - (Required) Type: `string`. RouterOS `remote-address`.
* `tunnel_id` - (Required) Type: `string`. RouterOS `tunnel-id`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_eoipv6.example '*3'

# Named router
terraform import routeros_interface_eoipv6.example 'home/*3'

# By name
terraform import routeros_interface_eoipv6.example 'home/my-resource-name'
```
