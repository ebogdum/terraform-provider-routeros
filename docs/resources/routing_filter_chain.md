---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_filter_chain"
description: |-
  Manages the RouterOS `/routing/filter/chain` menu.
---

# Resource: routeros_routing_filter_chain

Manages the RouterOS `/routing/filter/chain` menu.

Manages one existing chain, selected by `name`. Chains appear when a rule uses them.

## Example Usage

```terraform
resource "routeros_routing_filter_chain" "chain_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # name = "tf-example"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `name` - (Optional) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_filter_chain.example '*3'

# Named router
terraform import routeros_routing_filter_chain.example 'home/*3'

# By name
terraform import routeros_routing_filter_chain.example 'home/my-resource-name'
```
