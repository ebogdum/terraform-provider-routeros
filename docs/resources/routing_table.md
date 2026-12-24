---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_table"
description: |-
  Manages the RouterOS `/routing/table` menu.
---

# Resource: routeros_routing_table

Manages the RouterOS `/routing/table` menu.

## Example Usage

```terraform
resource "routeros_routing_table" "table_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # fib = false
  # name = "tf-example"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `fib` - (Optional) Type: `bool`. RouterOS `fib`.
* `name` - (Optional) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `usage` - (Read-only) Type: `number`. RouterOS `usage`.
* `used` - (Read-only) Type: `bool`. RouterOS `used`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_table.example '*3'

# Named router
terraform import routeros_routing_table.example 'home/*3'

# By name
terraform import routeros_routing_table.example 'home/my-resource-name'
```
