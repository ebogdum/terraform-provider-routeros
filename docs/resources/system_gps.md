---
subcategory: "System"
page_title: "RouterOS: routeros_system_gps"
description: |-
  Manages the RouterOS `/system/gps` menu.
---

# Resource: routeros_system_gps

Manages the RouterOS `/system/gps` menu.

Needs the GPS package and hardware.

## Example Usage

```terraform
resource "routeros_system_gps" "gps_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # channel = "replace-me"
  # coordinate_format = "replace-me"
  # enabled = "replace-me"
  # gps_antenna_select = "replace-me"
  # init_channel = "replace-me"
  # init_string = "replace-me"
  # port = "443"
  # set_system_time = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `channel` - (Optional) Type: `string`. Port channel used by the device
* `coordinate_format` - (Optional) Type: `string`. Which coordinate format to use, "Decimal Degrees", "Degrees Minutes Seconds" or "NMEA format DDDMM.MM[MM]"
* `enabled` - (Optional) Type: `string`. Whether GPS is enabled
* `gps_antenna_select` - (Optional) Type: `string`. Depending on the model. Internal antenna can be selected, if the device has one installed.
* `init_channel` - (Optional) Type: `string`. Channel for init-string execution
* `init_string` - (Optional) Type: `string`. AT init string for GPS initialization
* `port` - (Optional) Type: `string`. Name of the USB/Serial port where the GPS receiver is connected
* `set_system_time` - (Optional) Type: `string`. Whether to set the router's date and time to one received from GPS.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_system_gps.example '*3'

# Named router
terraform import routeros_system_gps.example 'home/*3'
```
