---
subcategory: "System"
page_title: "RouterOS: routeros_system_leds_settings"
description: |-
  Manages the RouterOS `/system/leds/settings` menu.
---

# Resource: routeros_system_leds_settings

Manages the RouterOS `/system/leds/settings` menu.

## Example Usage

```terraform
resource "routeros_system_leds_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # all_leds_off = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `all_leds_off` - (Optional) Type: `string`. RouterOS `all-leds-off`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_system_leds_settings.this 'home'
```
