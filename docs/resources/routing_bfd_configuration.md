---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_bfd_configuration"
description: |-
  Manages the RouterOS `/routing/bfd/configuration` menu.
---

# Resource: routeros_routing_bfd_configuration

Manages the RouterOS `/routing/bfd/configuration` menu.

## Example Usage

```terraform
resource "routeros_routing_bfd_configuration" "configuration_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address_list = "replace-me"
  # addresses = "replace-me"
  # forbid_bfd = "replace-me"
  # interfaces = "replace-me"
  # min_rx = "replace-me"
  # min_tx = "replace-me"
  # multiplier = "replace-me"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address_list` - (Optional) Type: `string`. RouterOS `address-list`.
* `addresses` - (Optional) Type: `string`. RouterOS `addresses`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `forbid_bfd` - (Optional) Type: `string`. RouterOS `forbid-bfd`.
* `interfaces` - (Optional) Type: `string`. RouterOS `interfaces`.
* `min_rx` - (Optional) Type: `string`. RouterOS `min-rx`.
* `min_tx` - (Optional) Type: `string`. RouterOS `min-tx`.
* `multiplier` - (Optional) Type: `string`. RouterOS `multiplier`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `inactive` - (Read-only) Type: `bool`. RouterOS `inactive`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_bfd_configuration.example '*3'

# Named router
terraform import routeros_routing_bfd_configuration.example 'home/*3'
```
