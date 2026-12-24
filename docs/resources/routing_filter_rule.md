---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_filter_rule"
description: |-
  Manages the RouterOS `/routing/filter/rule` menu.
---

# Resource: routeros_routing_filter_rule

Manages the RouterOS `/routing/filter/rule` menu.

## Example Usage

```terraform
resource "routeros_routing_filter_rule" "rule_example" {
  # router = "my-router"  # which router to target; omit for the default
  chain = "tf_acc_chain"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # rule = "accept"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `chain` - (Required) Type: `string`. RouterOS `chain`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `rule` - (Optional) Type: `string`. RouterOS `rule`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_filter_rule.example '*3'

# Named router
terraform import routeros_routing_filter_rule.example 'home/*3'
```
