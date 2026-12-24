---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_upnp"
description: |-
  Manages the RouterOS `/ip/upnp` menu.
---

# Resource: routeros_ip_upnp

Manages the RouterOS `/ip/upnp` menu.

## Example Usage

```terraform
resource "routeros_ip_upnp" "upnp_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # allow_disable_external_interface = false
  # enabled = false
  # show_dummy_rule = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allow_disable_external_interface` - (Optional) Type: `bool`. RouterOS `allow-disable-external-interface`.
* `enabled` - (Optional) Type: `bool`. RouterOS `enabled`.
* `show_dummy_rule` - (Optional) Type: `bool`. RouterOS `show-dummy-rule`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_upnp.this 'home'
```
