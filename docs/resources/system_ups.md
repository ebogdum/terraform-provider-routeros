---
subcategory: "System"
page_title: "RouterOS: routeros_system_ups"
description: |-
  Manages the RouterOS `/system/ups` menu.
---

# Resource: routeros_system_ups

Manages the RouterOS `/system/ups` menu.

## Example Usage

```terraform
resource "routeros_system_ups" "ups_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # alarm_setting = "immediate"
  # beep = "replace-me"
  # check_capabilities = "replace-me"
  # min_runtime = "replace-me"
  # name = "tf-example"
  # offline_time = "replace-me"
  # port = "443"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `alarm_setting` - (Optional) Type: `string`. UPS sound alarm setting: delayed - alarm is delayed to the on-battery event immediate - alarm immediately after the on-battery event low-battery - alarm only when the battery is low none - do not alarm
* `beep` - (Optional) Type: `string`. RouterOS `beep`.
* `check_capabilities` - (Optional) Type: `string`. Whether to check UPS capabilities before reading information. Disabling it can fix compatibility issues with some UPS models. (Applies to RouterOS version 6, implemented since v6.17)
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `min_runtime` - (Optional) Type: `string`. Minimal run time remaining. After a 'utility' failure, the router will monitor the runtime-left value. When the value reaches the min-runtime value, the router will go to hibernate mode. never - the router will go to hibernate mode when the "battery low" signal is sent indicating that the battery power is below 10% 0s - the router will continue to work as long as the battery is supplying sufficient voltage
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `offline_time` - (Optional) Type: `string`. How long to work on batteries. The router waits that amount of time and then goes into hibernate mode until the UPS reports that the 'utility' power is back 0s - the router will go into hibernate mode according to the min-runtime setting. In this case, the router will wait until the UPS reports that the battery power is below 10%
* `port` - (Optional) Type: `string`. Communication port of the router.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `battery_charge` - (Read-only) Type: `number`. RouterOS `battery-charge`.
* `battery_voltage` - (Read-only) Type: `string`. RouterOS `battery-voltage`.
* `frequency` - (Read-only) Type: `number`. RouterOS `frequency`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `line_voltage` - (Read-only) Type: `string`. RouterOS `line-voltage`.
* `load` - (Read-only) Type: `number`. RouterOS `load`.
* `low_battery` - (Read-only) Type: `bool`. RouterOS `low-battery`.
* `manufacture_date` - (Read-only) Type: `string`. RouterOS `manufacture-date`.
* `model` - (Read-only) Type: `string`. RouterOS `model`.
* `nominal_battery_voltage` - (Read-only) Type: `number`. RouterOS `nominal-battery-voltage`.
* `offline_after` - (Read-only) Type: `string`. RouterOS `offline-after`.
* `on_battery` - (Read-only) Type: `bool`. RouterOS `on-battery`.
* `on_line` - (Read-only) Type: `bool`. RouterOS `on-line`.
* `ouput_voltage` - (Read-only) Type: `string`. RouterOS `ouput-voltage`.
* `overload` - (Read-only) Type: `bool`. RouterOS `overload`.
* `replace_battery` - (Read-only) Type: `bool`. RouterOS `replace-battery`.
* `run_time_left` - (Read-only) Type: `string`. RouterOS `run-time-left`.
* `serial_number` - (Read-only) Type: `string`. RouterOS `serial-number`.
* `smart_boost` - (Read-only) Type: `bool`. RouterOS `smart-boost`.
* `smart_trim` - (Read-only) Type: `bool`. RouterOS `smart-trim`.
* `temperature` - (Read-only) Type: `string`. RouterOS `temperature`.
* `transfer_cause` - (Read-only) Type: `string`. RouterOS `transfer-cause`.
* `version` - (Read-only) Type: `string`. RouterOS `version`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_system_ups.example '*3'

# Named router
terraform import routeros_system_ups.example 'home/*3'

# By name
terraform import routeros_system_ups.example 'home/my-resource-name'
```
