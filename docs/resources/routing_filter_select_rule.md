---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_filter_select_rule"
description: |-
  Manages the RouterOS `/routing/filter/select-rule` menu.
---

# Resource: routeros_routing_filter_select_rule

Manages the RouterOS `/routing/filter/select-rule` menu.

## Example Usage

```terraform
resource "routeros_routing_filter_select_rule" "select_rule_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # chain = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `chain` - (Optional) Type: `string`. RouterOS `chain`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `do_group_num` - (Optional) Type: `string`. RouterOS `do-group-num`.
* `do_group_prfx` - (Optional) Type: `string`. RouterOS `do-group-prfx`.
* `do_jump` - (Optional) Type: `string`. RouterOS `do-jump`.
* `do_select_num` - (Optional) Type: `string`. RouterOS `do-select-num`.
* `do_select_prfx` - (Optional) Type: `string`. RouterOS `do-select-prfx`.
* `do_take` - (Optional) Type: `string`. RouterOS `do-take`.
* `do_where` - (Optional) Type: `string`. RouterOS `do-where`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `do` - (Read-only) Type: `string`. RouterOS `do`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `type` - (Read-only) Type: `string`. RouterOS `type`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_filter_select_rule.example '*3'

# Named router
terraform import routeros_routing_filter_select_rule.example 'home/*3'
```
