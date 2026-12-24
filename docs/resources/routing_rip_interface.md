---
subcategory: "RIP"
page_title: "RouterOS: routeros_routing_rip_interface"
description: |-
  Manages the RouterOS `/routing/rip/interface` menu.
---

# Resource: routeros_routing_rip_interface

Manages the RouterOS `/routing/rip/interface` menu.

Manages one existing interface, selected by `name`. RouterOS creates the rows.

## Example Usage

```terraform
resource "routeros_routing_rip_interface" "interface_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # cost = "replace-me"
  # instance = "replace-me"
  # interfaces = "replace-me"
  # key_chain = "replace-me"
  # mode = "replace-me"
  # name = "tf-example"
  # password = "REDACTED"
  # poison_reverse = "replace-me"
  # source_addresses = "replace-me"
  # split_horizon = "replace-me"
  # use_bfd = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `cost` - (Optional) Type: `string`. RouterOS `cost`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `instance` - (Optional) Type: `string`. RouterOS `instance`.
* `interfaces` - (Optional) Type: `string`. RouterOS `interfaces`.
* `key_chain` - (Optional) Type: `string`. RouterOS `key-chain`.
* `mode` - (Optional) Type: `string`. RouterOS `mode`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `poison_reverse` - (Optional) Type: `string`. RouterOS `poison-reverse`.
* `source_addresses` - (Optional) Type: `string`. RouterOS `source-addresses`.
* `split_horizon` - (Optional) Type: `string`. RouterOS `split-horizon`.
* `use_bfd` - (Optional) Type: `string`. RouterOS `use-bfd`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_rip_interface.example '*3'

# Named router
terraform import routeros_routing_rip_interface.example 'home/*3'

# By name
terraform import routeros_routing_rip_interface.example 'home/my-resource-name'
```
