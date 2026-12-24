---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_address"
description: |-
  Manages the RouterOS `/ip/address` menu.
---

# Resource: routeros_ip_address

Manages the RouterOS `/ip/address` menu.

## Example Usage

```terraform
resource "routeros_ip_address" "address_example" {
  # router = "my-router"  # which router to target; omit for the default
  address = "10.99.0.0/24"
  interface = "ether1"

  comment = "managed by terraform"
  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Required) Type: `string`. RouterOS `address`.
* `broadcast` - (Optional) Type: `string`. RouterOS `broadcast`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `netmask` - (Optional) Type: `string`. RouterOS `netmask`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `actual_interface` - (Read-only) Type: `string`. RouterOS `actual-interface`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `network` - (Read-only) Type: `string`. RouterOS `network`.
* `slave` - (Read-only) Type: `bool`. RouterOS `slave`.
* `vrf` - (Read-only) Type: `string`. RouterOS `vrf`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_address.example '*3'

# Named router
terraform import routeros_ip_address.example 'home/*3'
```
