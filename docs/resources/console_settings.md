---
subcategory: "System & misc"
page_title: "RouterOS: routeros_console_settings"
description: |-
  Manages the RouterOS `/console/settings` menu.
---

# Resource: routeros_console_settings

Manages the RouterOS `/console/settings` menu.

## Example Usage

```terraform
resource "routeros_console_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # log_script_errors = false
  # sanitize_names = false
  # tab_width = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `log_script_errors` - (Optional) Type: `bool`. RouterOS `log-script-errors`.
* `sanitize_names` - (Optional) Type: `bool`. RouterOS `sanitize-names`.
* `tab_width` - (Optional) Type: `number`. RouterOS `tab-width`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_console_settings.this 'home'
```
