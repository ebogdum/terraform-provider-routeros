---
subcategory: "PPP"
page_title: "RouterOS: routeros_ppp_aaa"
description: |-
  Manages the RouterOS `/ppp/aaa` menu.
---

# Resource: routeros_ppp_aaa

Manages the RouterOS `/ppp/aaa` menu.

## Example Usage

```terraform
resource "routeros_ppp_aaa" "aaa_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # accounting = false
  # enable_ipv6_accounting = false
  # interim_update = "1h"
  # use_circuit_id_in_nas_port_id = false
  # use_radius = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `accounting` - (Optional) Type: `bool`. RouterOS `accounting`.
* `enable_ipv6_accounting` - (Optional) Type: `bool`. RouterOS `enable-ipv6-accounting`.
* `interim_update` - (Optional) Type: `string`. RouterOS `interim-update`.
* `use_circuit_id_in_nas_port_id` - (Optional) Type: `bool`. RouterOS `use-circuit-id-in-nas-port-id`.
* `use_radius` - (Optional) Type: `bool`. RouterOS `use-radius`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ppp_aaa.this 'home'
```
