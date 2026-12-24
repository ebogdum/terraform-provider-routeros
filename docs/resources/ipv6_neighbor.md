---
subcategory: "IPv6"
page_title: "RouterOS: routeros_ipv6_neighbor"
description: |-
  Manages the RouterOS `/ipv6/neighbor` menu.
---

# Resource: routeros_ipv6_neighbor

Manages the RouterOS `/ipv6/neighbor` menu.

Read-only on most devices.

## Example Usage

```terraform
resource "routeros_ipv6_neighbor" "neighbor_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "10.99.0.1"
  # interface = "ether1"
  # mac_address = "10.99.0.0/24"
  # router = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `bridge_port` - (Read-only) Type: `string`. RouterOS `bridge-port`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `host_name` - (Read-only) Type: `string`. RouterOS `host-name`.
* `mac_ping` - (Read-only) Type: `string`. RouterOS `mac-ping`.
* `mac_telnet` - (Read-only) Type: `string`. RouterOS `mac-telnet`.
* `make_static` - (Read-only) Type: `string`. RouterOS `make-static`.
* `ping` - (Read-only) Type: `string`. RouterOS `ping`.
* `router_ros` - (Read-only) Type: `bool`. RouterOS `router`.
* `status` - (Read-only) Type: `string`. RouterOS `status`.
* `telnet` - (Read-only) Type: `string`. RouterOS `telnet`.
* `torch` - (Read-only) Type: `string`. RouterOS `torch`.
* `vrf` - (Read-only) Type: `string`. RouterOS `vrf`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ipv6_neighbor.example '*3'

# Named router
terraform import routeros_ipv6_neighbor.example 'home/*3'
```
