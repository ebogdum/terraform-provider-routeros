---
subcategory: "MPLS"
page_title: "RouterOS: routeros_mpls_ldp_neighbor"
description: |-
  Manages the RouterOS `/mpls/ldp/neighbor` menu.
---

# Resource: routeros_mpls_ldp_neighbor

Manages the RouterOS `/mpls/ldp/neighbor` menu.

Needs an existing LDP instance.

## Example Usage

```terraform
resource "routeros_mpls_ldp_neighbor" "neighbor_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `send_targeted` - (Optional) Type: `string`. RouterOS `send-targeted`.
* `transport` - (Optional) Type: `string`. RouterOS `transport`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_mpls_ldp_neighbor.example '*3'

# Named router
terraform import routeros_mpls_ldp_neighbor.example 'home/*3'
```
