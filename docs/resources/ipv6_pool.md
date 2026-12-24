---
subcategory: "IPv6"
page_title: "RouterOS: routeros_ipv6_pool"
description: |-
  Manages the RouterOS `/ipv6/pool` menu.
---

# Resource: routeros_ipv6_pool

Manages the RouterOS `/ipv6/pool` menu.

## Example Usage

```terraform
resource "routeros_ipv6_pool" "pool_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"
  prefix = "fd00:db8::/56"
  prefix_length = 64

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # from_pool = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `from_pool` - (Optional) Type: `string`. RouterOS `from-pool`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `prefix` - (Required) Type: `string`. RouterOS `prefix`.
* `prefix_length` - (Required) Type: `number`. RouterOS `prefix-length`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `actual_prefix` - (Read-only) Type: `string`. RouterOS `actual-prefix`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `preferred_lifetime` - (Read-only) Type: `string`. RouterOS `preferred-lifetime`.
* `valid_lifetime` - (Read-only) Type: `string`. RouterOS `valid-lifetime`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ipv6_pool.example '*3'

# Named router
terraform import routeros_ipv6_pool.example 'home/*3'

# By name
terraform import routeros_ipv6_pool.example 'home/my-resource-name'
```
