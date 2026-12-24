---
subcategory: "IPv6"
page_title: "RouterOS: routeros_ipv6_address"
description: |-
  Manages the RouterOS `/ipv6/address` menu.
---

# Resource: routeros_ipv6_address

Manages the RouterOS `/ipv6/address` menu.

## Example Usage

```terraform
resource "routeros_ipv6_address" "address_example" {
  # router = "my-router"  # which router to target; omit for the default
  address = "fd00:db8::1/64"
  interface = "ether1"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # advertise = true
  # auto_link_local = false
  # eui_64 = false
  # from_pool = "replace-me"
  # no_dad = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Required) Type: `string`. RouterOS `address`.
* `advertise` - (Optional) Type: `bool`. RouterOS `advertise`.
* `auto_link_local` - (Optional) Type: `bool`. RouterOS `auto-link-local`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `eui_64` - (Optional) Type: `bool`. RouterOS `eui-64`.
* `from_pool` - (Optional) Type: `string`. RouterOS `from-pool`.
* `from_pool_policy` - (Optional) Type: `string`. RouterOS `from-pool-policy`.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `no_dad` - (Optional) Type: `bool`. RouterOS `no-dad`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `actual_interface` - (Read-only) Type: `string`. RouterOS `actual-interface`.
* `deprecated` - (Read-only) Type: `bool`. RouterOS `deprecated`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `dynglob` - (Read-only) Type: `string`. RouterOS `dynglob`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `link_local` - (Read-only) Type: `bool`. RouterOS `link-local`.
* `preferred` - (Read-only) Type: `string`. RouterOS `preferred`.
* `scope` - (Read-only) Type: `number`. RouterOS `scope`.
* `slave` - (Read-only) Type: `bool`. RouterOS `slave`.
* `valid` - (Read-only) Type: `string`. RouterOS `valid`.
* `vrf` - (Read-only) Type: `string`. RouterOS `vrf`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ipv6_address.example '*3'

# Named router
terraform import routeros_ipv6_address.example 'home/*3'
```
