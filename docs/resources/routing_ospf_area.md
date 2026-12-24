---
subcategory: "OSPF"
page_title: "RouterOS: routeros_routing_ospf_area"
description: |-
  Manages the RouterOS `/routing/ospf/area` menu.
---

# Resource: routeros_routing_ospf_area

Manages the RouterOS `/routing/ospf/area` menu.

## Example Usage

```terraform
resource "routeros_routing_ospf_area" "area_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # area_id = "10.99.0.1"
  # default_cost = "replace-me"
  # instance = "replace-me"
  # name = "tf-example"
  # no_summaries = false
  # nssa_translator = "replace-me"
  # type = "default"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `area_id` - (Optional) Type: `string`. RouterOS `area-id`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `default_cost` - (Optional) Type: `string`. RouterOS `default-cost`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `instance` - (Optional) Type: `string`. RouterOS `instance`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `no_summaries` - (Optional) Type: `bool`. RouterOS `no-summaries`.
* `nssa_translator` - (Optional) Type: `string`. RouterOS `nssa-translator`.
* `type` - (Optional) Type: `string`. RouterOS `type`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `transit_capable` - (Read-only) Type: `bool`. RouterOS `transit-capable`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_ospf_area.example '*3'

# Named router
terraform import routeros_routing_ospf_area.example 'home/*3'

# By name
terraform import routeros_routing_ospf_area.example 'home/my-resource-name'
```
