---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_radius_incoming"
description: |-
  Manages the RouterOS `/radius/incoming` menu.
---

# Resource: routeros_radius_incoming

Manages the RouterOS `/radius/incoming` menu.

## Example Usage

```terraform
resource "routeros_radius_incoming" "incoming_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # accept = false
  # port = "443"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `accept` - (Optional) Type: `bool`. RouterOS `accept`.
* `port` - (Optional) Type: `number`. RouterOS `port`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_radius_incoming.this 'home'
```
