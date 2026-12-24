---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_id"
description: |-
  Manages the RouterOS `/routing/id` menu.
---

# Resource: routeros_routing_id

Manages the RouterOS `/routing/id` menu.

## Example Usage

```terraform
resource "routeros_routing_id" "id_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # name = "tf-example"
  # select_dynamic_id = "only-static"
  # select_from_vrf = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `select_dynamic_id` - (Optional) Type: `string`. RouterOS `select-dynamic-id`.
* `select_from_vrf` - (Optional) Type: `string`. RouterOS `select-from-vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `dynamic_id` - (Read-only) Type: `string`. RouterOS `dynamic-id`.
* `inactive` - (Read-only) Type: `bool`. RouterOS `inactive`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_id.example '*3'

# Named router
terraform import routeros_routing_id.example 'home/*3'

# By name
terraform import routeros_routing_id.example 'home/my-resource-name'
```
