---
subcategory: "System & misc"
page_title: "RouterOS: routeros_caps_man_channel"
description: |-
  Manages the RouterOS `/caps-man/channel` menu.
---

# Resource: routeros_caps_man_channel

Manages the RouterOS `/caps-man/channel` menu.

## Example Usage

```terraform
resource "routeros_caps_man_channel" "channel_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # band = "replace-me"
  # frequency = "replace-me"
  # tx_power = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `band` - (Optional) Type: `string`. RouterOS `band`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `frequency` - (Optional) Type: `string`. RouterOS `frequency`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `tx_power` - (Optional) Type: `string`. RouterOS `tx-power`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_caps_man_channel.example '*3'

# Named router
terraform import routeros_caps_man_channel.example 'home/*3'

# By name
terraform import routeros_caps_man_channel.example 'home/my-resource-name'
```
