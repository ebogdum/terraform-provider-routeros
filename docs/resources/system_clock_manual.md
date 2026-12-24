---
subcategory: "System"
page_title: "RouterOS: routeros_system_clock_manual"
description: |-
  Manages the RouterOS `/system/clock/manual` menu.
---

# Resource: routeros_system_clock_manual

Manages the RouterOS `/system/clock/manual` menu.

Changing the clock can break TLS certificate checks on the next request.

## Example Usage

```terraform
resource "routeros_system_clock_manual" "manual_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # dst_delta = "replace-me"
  # dst_end = "replace-me"
  # dst_start = "replace-me"
  # time_zone = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `dst_delta` - (Optional) Type: `string`. RouterOS `dst-delta`.
* `dst_end` - (Optional) Type: `string`. RouterOS `dst-end`.
* `dst_start` - (Optional) Type: `string`. RouterOS `dst-start`.
* `time_zone` - (Optional) Type: `string`. RouterOS `time-zone`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_system_clock_manual.this 'home'
```
