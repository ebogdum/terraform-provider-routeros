---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_gmp"
description: |-
  Manages the RouterOS `/routing/gmp` menu.
---

# Resource: routeros_routing_gmp

Manages the RouterOS `/routing/gmp` menu.

## Example Usage

```terraform
resource "routeros_routing_gmp" "gmp_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # exclude = false
  # interfaces = "replace-me"
  # sources = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `exclude` - (Optional) Type: `bool`. RouterOS `exclude`.
* `groups` - (Optional) Type: `string`. RouterOS `groups`.
* `interfaces` - (Optional) Type: `string`. RouterOS `interfaces`.
* `sources` - (Optional) Type: `string`. RouterOS `sources`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `group` - (Read-only) Type: `string`. RouterOS `group`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_gmp.example '*3'

# Named router
terraform import routeros_routing_gmp.example 'home/*3'
```
