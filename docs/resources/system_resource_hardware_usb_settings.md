---
subcategory: "System"
page_title: "RouterOS: routeros_system_resource_hardware_usb_settings"
description: |-
  Manages the RouterOS `/system/resource/hardware/usb-settings` menu.
---

# Resource: routeros_system_resource_hardware_usb_settings

Manages the RouterOS `/system/resource/hardware/usb-settings` menu.

## Example Usage

```terraform
resource "routeros_system_resource_hardware_usb_settings" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # authorization = true
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `authorization` - (Optional) Type: `bool`. RouterOS `authorization`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_system_resource_hardware_usb_settings.this 'home'
```
