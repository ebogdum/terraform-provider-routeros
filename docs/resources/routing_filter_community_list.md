---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_filter_community_list"
description: |-
  Manages the RouterOS `/routing/filter/community-list` menu.
---

# Resource: routeros_routing_filter_community_list

Manages the RouterOS `/routing/filter/community-list` menu.

The properties differ between RouterOS versions.

## Example Usage

```terraform
resource "routeros_routing_filter_community_list" "community_list_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `communities` - (Optional) Type: `string`. RouterOS `communities`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `list` - (Optional) Type: `string`. RouterOS `list`.
* `regexp` - (Optional) Type: `string`. RouterOS `regexp`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_filter_community_list.example '*3'

# Named router
terraform import routeros_routing_filter_community_list.example 'home/*3'
```
