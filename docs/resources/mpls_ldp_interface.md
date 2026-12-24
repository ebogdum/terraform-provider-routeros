---
subcategory: "MPLS"
page_title: "RouterOS: routeros_mpls_ldp_interface"
description: |-
  Manages the RouterOS `/mpls/ldp/interface` menu.
---

# Resource: routeros_mpls_ldp_interface

Manages the RouterOS `/mpls/ldp/interface` menu.

## Example Usage

```terraform
resource "routeros_mpls_ldp_interface" "interface_example" {
  # router = "my-router"  # which router to target; omit for the default
  interface = "ether1"

  comment = "managed by terraform"
  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `accept_dynamic_neighbors` - (Optional) Type: `string`. RouterOS `accept-dynamic-neighbors`.
* `afi` - (Optional) Type: `string`. RouterOS `afi`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `hello_interval` - (Optional) Type: `string`. RouterOS `hello-interval`.
* `hold_time` - (Optional) Type: `string`. RouterOS `hold-time`.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `transport_addresses` - (Optional) Type: `string`. RouterOS `transport-addresses`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_mpls_ldp_interface.example '*3'

# Named router
terraform import routeros_mpls_ldp_interface.example 'home/*3'
```
