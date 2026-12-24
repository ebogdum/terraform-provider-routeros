---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_arp"
description: |-
  Manages the RouterOS `/ip/arp` menu.
---

# Resource: routeros_ip_arp

Manages the RouterOS `/ip/arp` menu.

## Example Usage

```terraform
resource "routeros_ip_arp" "arp_example" {
  # router = "my-router"  # which router to target; omit for the default
  address = "10.99.0.1"
  interface = "ether1"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # mac_address = "10.99.0.0/24"
  # published = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Required) Type: `string`. RouterOS `address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `published` - (Optional) Type: `bool`. RouterOS `published`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `bridge_port` - (Read-only) Type: `string`. RouterOS `bridge-port`.
* `complete` - (Read-only) Type: `bool`. RouterOS `complete`.
* `dhcp` - (Read-only) Type: `bool`. RouterOS `dhcp`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `host_name` - (Read-only) Type: `string`. RouterOS `host-name`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `ip_address` - (Read-only) Type: `string`. RouterOS `ip-address`.
* `mac_ping` - (Read-only) Type: `string`. RouterOS `mac-ping`.
* `mac_telnet` - (Read-only) Type: `string`. RouterOS `mac-telnet`.
* `make_static` - (Read-only) Type: `string`. RouterOS `make-static`.
* `ping` - (Read-only) Type: `string`. RouterOS `ping`.
* `status` - (Read-only) Type: `string`. RouterOS `status`.
* `telnet` - (Read-only) Type: `string`. RouterOS `telnet`.
* `torch` - (Read-only) Type: `string`. RouterOS `torch`.
* `vrf` - (Read-only) Type: `string`. RouterOS `vrf`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_arp.example '*3'

# Named router
terraform import routeros_ip_arp.example 'home/*3'
```
