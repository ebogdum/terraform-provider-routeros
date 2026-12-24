---
subcategory: "System"
page_title: "RouterOS: routeros_system_clock"
description: |-
  Manages the RouterOS `/system/clock` menu.
---

# Resource: routeros_system_clock

Manages the RouterOS `/system/clock` menu.

Changing the clock can break TLS certificate checks on the next request.

## Example Usage

```terraform
resource "routeros_system_clock" "clock_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # date = "replace-me"
  # time = "replace-me"
  # time_zone_autodetect = false
  # time_zone_name = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `date` - (Optional) Type: `string`. RouterOS `date`.
* `time` - (Optional) Type: `string`. RouterOS `time`.
* `time_zone_autodetect` - (Optional) Type: `bool`. RouterOS `time-zone-autodetect`.
* `time_zone_name` - (Optional) Type: `string`. RouterOS `time-zone-name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dst_active` - (Read-only) Type: `bool`. RouterOS `dst-active`.
* `gmt_offset` - (Read-only) Type: `string`. RouterOS `gmt-offset`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_system_clock.this 'home'
```
