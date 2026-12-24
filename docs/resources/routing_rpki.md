---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_rpki"
description: |-
  Manages the RouterOS `/routing/rpki` menu.
---

# Resource: routeros_routing_rpki

Manages the RouterOS `/routing/rpki` menu.

## Example Usage

```terraform
resource "routeros_routing_rpki" "rpki_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "replace-me"
  # expire_interval = "replace-me"
  # group = "replace-me"
  # port = "443"
  # preference = "replace-me"
  # refresh_interval = "replace-me"
  # retry_interval = "replace-me"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `expire_interval` - (Optional) Type: `string`. RouterOS `expire-interval`.
* `group` - (Optional) Type: `string`. RouterOS `group`.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `preference` - (Optional) Type: `string`. RouterOS `preference`.
* `refresh_interval` - (Optional) Type: `string`. RouterOS `refresh-interval`.
* `retry_interval` - (Optional) Type: `string`. RouterOS `retry-interval`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_rpki.example '*3'

# Named router
terraform import routeros_routing_rpki.example 'home/*3'
```
