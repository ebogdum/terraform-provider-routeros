---
subcategory: "Interface"
page_title: "RouterOS: routeros_interface_lte_settings"
description: |-
  Manages the RouterOS `/interface/lte/settings` menu.
---

# Resource: routeros_interface_lte_settings

Manages the RouterOS `/interface/lte/settings` menu.

## Example Usage

```terraform
resource "routeros_interface_lte_settings" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # esim_channel = "replace-me"
  # firmware_path = "replace-me"
  # link_recovery_timer = 0
  # mode = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `esim_channel` - (Optional) Type: `string`. RouterOS `esim-channel`.
* `firmware_path` - (Optional) Type: `string`. RouterOS `firmware-path`.
* `link_recovery_timer` - (Optional) Type: `number`. RouterOS `link-recovery-timer`.
* `mode` - (Optional) Type: `string`. RouterOS `mode`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_interface_lte_settings.this 'home'
```
