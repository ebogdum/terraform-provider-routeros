---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_rule"
description: |-
  Manages the RouterOS `/routing/rule` menu.
---

# Resource: routeros_routing_rule

Manages the RouterOS `/routing/rule` menu.

## Example Usage

```terraform
resource "routeros_routing_rule" "rule_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # action = "lookup"
  # chain = "replace-me"
  # dst_address = "10.99.0.0/24"
  # interface = "ether1"
  # min_prefix = "replace-me"
  # realm = "replace-me"
  # routing_mark = "replace-me"
  # src_address = "10.99.0.0/24"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `action` - (Optional) Type: `string`. RouterOS `action`.
* `chain` - (Optional) Type: `string`. RouterOS `chain`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dst_address` - (Optional) Type: `string`. RouterOS `dst-address`.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `min_prefix` - (Optional) Type: `string`. RouterOS `min-prefix`.
* `realm` - (Optional) Type: `string`. RouterOS `realm`.
* `routing_mark` - (Optional) Type: `string`. RouterOS `routing-mark`.
* `src_address` - (Optional) Type: `string`. RouterOS `src-address`.
* `table` - (Optional) Type: `string`. RouterOS `table`.
* `vrf` - (Optional) Type: `bool`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_rule.example '*3'

# Named router
terraform import routeros_routing_rule.example 'home/*3'
```
