---
subcategory: "IPv6"
page_title: "RouterOS: routeros_ipv6_nd_prefix"
description: |-
  Manages the RouterOS `/ipv6/nd/prefix` menu.
---

# Resource: routeros_ipv6_nd_prefix

Manages the RouterOS `/ipv6/nd/prefix` menu.

## Example Usage

```terraform
resource "routeros_ipv6_nd_prefix" "prefix_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # x6to4_interface = "4.294967295e+09"
  # autonomous = true
  # interface = "ether1"
  # on_link = true
  # preferred_lifetime = "604800"
  # prefix = "replace-me"
  # valid_lifetime = "2.592e+06"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `autonomous` - (Optional) Type: `bool`. RouterOS `autonomous`.
* `dhcp6_pd_preferred` - (Optional) Type: `string`. RouterOS `dhcp6-pd-preferred`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `on_link` - (Optional) Type: `bool`. RouterOS `on-link`.
* `preferred_lifetime` - (Optional) Type: `string`. RouterOS `preferred-lifetime`.
* `prefix` - (Optional) Type: `string`. RouterOS `prefix`.
* `valid_lifetime` - (Optional) Type: `string`. RouterOS `valid-lifetime`.
* `x6to4_interface` - (Optional) Type: `string`. RouterOS `6to4-interface`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dhcpv6_pd_preferred` - (Read-only) Type: `bool`. RouterOS `dhcpv6-pd-preferred`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `no6to4` - (Read-only) Type: `string`. RouterOS `no6to4`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ipv6_nd_prefix.example '*3'

# Named router
terraform import routeros_ipv6_nd_prefix.example 'home/*3'
```
