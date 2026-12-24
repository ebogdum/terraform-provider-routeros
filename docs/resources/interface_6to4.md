---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_6to4"
description: |-
  Manages the RouterOS `/interface/6to4` menu.
---

# Resource: routeros_interface_6to4

Manages the RouterOS `/interface/6to4` menu.

## Example Usage

```terraform
resource "routeros_interface_6to4" "ex_6to4_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # clamp_tcp_mss = false
  # dont_fragment = "no"
  # dscp = "replace-me"
  # local_address = "10.99.0.1"
  # mtu = "replace-me"
  # name = "tf-example"
  # remote_address = "10.99.0.1"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `clamp_tcp_mss` - (Optional) Type: `bool`. RouterOS `clamp-tcp-mss`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dont_fragment` - (Optional) Type: `string`. Fragmentation policy for the tunnel: `no` or `inherit` (copy the Don't Fragment bit from the inner packet).
* `dscp` - (Optional) Type: `string`. RouterOS `dscp`.
* `ipsec_secret` - (Optional, Sensitive) Type: `string`. RouterOS `ipsec-secret`. **Sensitive.**
* `keepalive` - (Optional) Type: `string`. RouterOS `keepalive`.
* `local_address` - (Optional) Type: `string`. RouterOS `local-address`.
* `mtu` - (Optional) Type: `string`. RouterOS `mtu`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `remote_address` - (Optional) Type: `string`. RouterOS `remote-address`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_6to4.example '*3'

# Named router
terraform import routeros_interface_6to4.example 'home/*3'

# By name
terraform import routeros_interface_6to4.example 'home/my-resource-name'
```
