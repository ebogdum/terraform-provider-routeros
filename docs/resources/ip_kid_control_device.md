---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_kid_control_device"
description: |-
  Manages the RouterOS `/ip/kid-control/device` menu.
---

# Resource: routeros_ip_kid_control_device

Manages the RouterOS `/ip/kid-control/device` menu.

Needs an existing kid control profile, see `routeros_ip_kid_control`.

## Example Usage

```terraform
resource "routeros_ip_kid_control_device" "device_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # mac_address = "10.99.0.0/24"
  # name = "tf-example"
  # user = "myuser"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `user` - (Optional) Type: `string`. RouterOS `user`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `activity` - (Read-only) Type: `string`. RouterOS `activity`.
* `blocked` - (Read-only) Type: `bool`. RouterOS `blocked`.
* `bytes` - (Read-only) Type: `string`. RouterOS `bytes`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `ip_address` - (Read-only) Type: `string`. RouterOS `ip-address`.
* `rate_limited` - (Read-only) Type: `bool`. RouterOS `rate-limited`.
* `rate_up_down` - (Read-only) Type: `string`. RouterOS `rate-up-down`.
* `reset_counters` - (Read-only) Type: `string`. RouterOS `reset-counters`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_kid_control_device.example '*3'

# Named router
terraform import routeros_ip_kid_control_device.example 'home/*3'

# By name
terraform import routeros_ip_kid_control_device.example 'home/my-resource-name'
```
