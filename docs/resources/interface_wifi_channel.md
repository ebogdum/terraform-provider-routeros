---
subcategory: "Wireless"
page_title: "RouterOS: routeros_interface_wifi_channel"
description: |-
  Manages the RouterOS `/interface/wifi/channel` menu.
---

# Resource: routeros_interface_wifi_channel

Manages the RouterOS `/interface/wifi/channel` menu.

## Example Usage

```terraform
resource "routeros_interface_wifi_channel" "channel_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # band = "5ghz-ax"
  # deprioritize_unii_3_4 = "replace-me"
  # frequency = "2.412e+06"
  # reselect_interval = "replace-me"
  # reselect_time = "replace-me"
  # secondary_frequency = "replace-me"
  # skip_dfs_channels = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `band` - (Optional) Type: `string`. RouterOS `band`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `deprioritize_unii_3_4` - (Optional) Type: `string`. RouterOS `deprioritize-unii-3-4`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `frequency` - (Optional) Type: `string`. RouterOS `frequency`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `preamble_puncturing` - (Optional) Type: `string`. RouterOS `preamble-puncturing`.
* `reselect_interval` - (Optional) Type: `string`. RouterOS `reselect-interval`.
* `reselect_time` - (Optional) Type: `string`. RouterOS `reselect-time`.
* `secondary_frequency` - (Optional) Type: `string`. RouterOS `secondary-frequency`.
* `skip_dfs_channels` - (Optional) Type: `string`. RouterOS `skip-dfs-channels`.
* `width` - (Optional) Type: `string`. RouterOS `width`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `channel_width` - (Read-only) Type: `string`. RouterOS `channel-width`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_wifi_channel.example '*3'

# Named router
terraform import routeros_interface_wifi_channel.example 'home/*3'

# By name
terraform import routeros_interface_wifi_channel.example 'home/my-resource-name'
```
