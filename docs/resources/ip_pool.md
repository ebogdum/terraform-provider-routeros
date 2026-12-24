---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_pool"
description: |-
  Manages the RouterOS `/ip/pool` menu.
---

# Resource: routeros_ip_pool

Manages the RouterOS `/ip/pool` menu.

## Example Usage

```terraform
resource "routeros_ip_pool" "pool_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"
  ranges = "10.99.0.100-10.99.0.200"

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # next_pool = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `name` - (Required) Type: `string`. Unique identifier of the pool
* `next_pool` - (Optional) Type: `string`. When IP address acquisition is performed a pool that has no free addresses, and the next-pool property is set, then IP address will be acquired from next-pool
* `ranges` - (Required) Type: `string`. IP address list of non-overlapping IP address ranges in the form of: from1-to1,from2-to2,...,fromN-toN. For example, 10.0.0.1-10.0.0.27,10.0.0.32-10.0.0.47

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `addresses` - (Read-only) Type: `string`. RouterOS `addresses`.
* `available` - (Read-only) Type: `string`. RouterOS `available`.
* `total` - (Read-only) Type: `string`. RouterOS `total`.
* `used` - (Read-only) Type: `string`. RouterOS `used`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_pool.example '*3'

# Named router
terraform import routeros_ip_pool.example 'home/*3'

# By name
terraform import routeros_ip_pool.example 'home/my-resource-name'
```
