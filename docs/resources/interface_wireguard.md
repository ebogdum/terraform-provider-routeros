---
subcategory: "WireGuard"
page_title: "RouterOS: routeros_interface_wireguard"
description: |-
  Manages the RouterOS `/interface/wireguard` menu.
---

# Resource: routeros_interface_wireguard

Manages the RouterOS `/interface/wireguard` menu.

RouterOS generates the private key when you leave it out.

## Example Usage

```terraform
resource "routeros_interface_wireguard" "wireguard_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment  = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # l2_mtu = 1500
  # listen_port = "443"
  # mtu = 1420
  # name = "tf-example"
  # private_key = "REDACTED"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `listen_port` - (Optional) Type: `number`. RouterOS `listen-port`.
* `mtu` - (Optional) Type: `string`. A number, or `auto`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `private_key` - (Optional, Sensitive) Type: `string`. 32-byte WireGuard private key (base64). Leave unset to have RouterOS generate one.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `public_key` - (Read-only) Type: `string`. Derived public key, exposed by RouterOS.
* `wg_export` - (Read-only) Type: `string`. RouterOS `wg-export`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_wireguard.example '*3'

# Named router
terraform import routeros_interface_wireguard.example 'home/*3'

# By name
terraform import routeros_interface_wireguard.example 'home/my-resource-name'
```
