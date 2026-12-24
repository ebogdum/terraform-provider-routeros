---
subcategory: "MPLS"
page_title: "RouterOS: routeros_mpls_interface"
description: |-
  Manages the RouterOS `/mpls/interface` menu.
---

# Resource: routeros_mpls_interface

Manages the RouterOS `/mpls/interface` menu.

## Example Usage

```terraform
resource "routeros_mpls_interface" "interface_example" {
  # router = "my-router"  # which router to target; omit for the default
  interface = "ether1"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # input = "replace-me"
  # mpls_mtu = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `input` - (Optional) Type: `string`. RouterOS `input`.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `mpls_mtu` - (Optional) Type: `string`. RouterOS `mpls-mtu`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `builtin` - (Read-only) Type: `bool`. RouterOS `builtin`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_mpls_interface.example '*3'

# Named router
terraform import routeros_mpls_interface.example 'home/*3'
```
