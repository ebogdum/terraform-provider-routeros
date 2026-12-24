---
subcategory: "MPLS"
page_title: "RouterOS: routeros_mpls_ldp_advertise_filter"
description: |-
  Manages the RouterOS `/mpls/ldp/advertise-filter` menu.
---

# Resource: routeros_mpls_ldp_advertise_filter

Manages the RouterOS `/mpls/ldp/advertise-filter` menu.

## Example Usage

```terraform
resource "routeros_mpls_ldp_advertise_filter" "advertise_filter_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # prefix = "replace-me"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `advertise` - (Optional) Type: `string`. RouterOS `advertise`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `neighbor` - (Optional) Type: `string`. RouterOS `neighbor`.
* `prefix` - (Optional) Type: `string`. RouterOS `prefix`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_mpls_ldp_advertise_filter.example '*3'

# Named router
terraform import routeros_mpls_ldp_advertise_filter.example 'home/*3'
```
