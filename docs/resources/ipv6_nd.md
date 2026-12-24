---
subcategory: "IPv6"
page_title: "RouterOS: routeros_ipv6_nd"
description: |-
  Manages the RouterOS `/ipv6/nd` menu.
---

# Resource: routeros_ipv6_nd

Manages the RouterOS `/ipv6/nd` menu.

An interface can have one entry. RouterOS ships one for all interfaces.

## Example Usage

```terraform
resource "routeros_ipv6_nd" "nd_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # advertise_dns = "no"
  # advertise_mac_address = "10.99.0.0/24"
  # hop_limit = 64
  # interface = "ether1"
  # managed_address_configuration = false
  # mtu = 0
  # other_configuration = false
  # ra_delay = "3"
  # ra_interval = "replace-me"
  # ra_lifetime = "1800"
  # ra_preference = "medium"
  # reachable_time = 0
  # retransmit_interval = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `advertise_dns` - (Optional) Type: `string`. RouterOS `advertise-dns`.
* `advertise_mac_address` - (Optional) Type: `bool`. RouterOS `advertise-mac-address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dns` - (Optional) Type: `string`. RouterOS `dns`.
* `hop_limit` - (Optional) Type: `string`. Hop limit advertised in router advertisements. A number, or `unspecified` (the default).
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `managed_address_configuration` - (Optional) Type: `bool`. RouterOS `managed-address-configuration`.
* `mtu` - (Optional) Type: `string`. MTU advertised in router advertisements. A number, or `unspecified` (the default).
* `other_configuration` - (Optional) Type: `bool`. RouterOS `other-configuration`.
* `pref64` - (Optional) Type: `string`. RouterOS `pref64`.
* `ra_delay` - (Optional) Type: `string`. RouterOS `ra-delay`.
* `ra_interval` - (Optional) Type: `string`. RouterOS `ra-interval`.
* `ra_lifetime` - (Optional) Type: `string`. RouterOS `ra-lifetime`.
* `ra_preference` - (Optional) Type: `string`. RouterOS `ra-preference`.
* `reachable_time` - (Optional) Type: `string`. Reachable time advertised in router advertisements. A number, or `unspecified` (the default).
* `retransmit_interval` - (Optional) Type: `string`. Retransmit interval advertised in router advertisements. A number, or `unspecified` (the default).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `dns_servers` - (Read-only) Type: `string`. RouterOS `dns-servers`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `pref64_prefixes` - (Read-only) Type: `string`. RouterOS `pref64-prefixes`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ipv6_nd.example '*3'

# Named router
terraform import routeros_ipv6_nd.example 'home/*3'
```
