---
subcategory: "System"
page_title: "RouterOS: routeros_system_leds"
description: |-
  Manages the RouterOS `/system/leds` menu.
---

# Resource: routeros_system_leds

Manages the RouterOS `/system/leds` menu.

The values accepted for `type` and `leds` depend on the LEDs of the board.

## Example Usage

```terraform
resource "routeros_system_leds" "leds_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # interface = "ether1"
  # leds = "replace-me"
  # type = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `color` - (Optional) Type: `string`. RouterOS `color`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Optional) Type: `string`. Name of the interface which will be used for led status. Applicable only if   type   is interface specific.
* `leds` - (Optional) Type: `string`. List of led names used for a status report. For example, wireless signal strength will require more than one led.
* `modem_signal_threshold` - (Optional) Type: `string`. RouterOS `modem-signal-threshold`.
* `type` - (Optional) Type: `string`. Type of the status: align-down   - light the led if the w60g device needs to be aligned downwards for the best signal quality align-left   - light the led if the w60g device needs to be aligned to the left align-right   - light the led if the w60g device needs to be aligned to the right align-up   - light the led if the w60g device needs to be aligned upwards ap-cap   - blink on CAP initializing with CAPsMAN, steady on once connected fan-fault   - light the led when any of the devices controlled fans stop working flash-access   - blink the led on flash access interface-activity   - blink the led on interface (traffic) activity interface-receive   - blink the led on interface received a traffic interface-speed   - light the led when interface works in 10Gbit rate interface-speed-1G   - light the led when interface works in 1Gbit rate interface-speed-25G   - light the led when interface works in 25Gbit rate interface-speed-100G - light the led when interface works in 100Gbit rate interface-status   - light the led on interface status change interface-transmit   - blink the led on interface transmitted traffic modem-signal   - blink the led on 3G modem signal (either USB or miniPCIe) modem-technology   - turns on LEDs in order of modem technology generation: GSM; 3G; LTE; single led turns on only when LTE is active. off   - turn off the led on   - turn on the led poe-fault   - light the led when PoE out budget is close to the maximum supported limit poe-out   - light the led when interface PoE out turns on wireless-signal-strength   - light the leds displaying wireless signal (requires more than one led) wireless-status   - light the led on wireless status change.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_system_leds.example '*3'

# Named router
terraform import routeros_system_leds.example 'home/*3'
```
