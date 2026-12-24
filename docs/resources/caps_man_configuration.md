---
subcategory: "System & misc"
page_title: "RouterOS: routeros_caps_man_configuration"
description: |-
  Manages the RouterOS `/caps-man/configuration` menu.
---

# Resource: routeros_caps_man_configuration

Manages the RouterOS `/caps-man/configuration` menu.

## Example Usage

```terraform
resource "routeros_caps_man_configuration" "configuration_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # channel = "replace-me"
  # country = "replace-me"
  # distance = "replace-me"
  # mode = "replace-me"
  # ssid = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `channel` - (Optional) Type: `string`. RouterOS `channel`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `country` - (Optional) Type: `string`. RouterOS `country`.
* `datapath` - (Optional) Type: `string`. Name of a `/caps-man/datapath` profile to apply.
* `distance` - (Optional) Type: `string`. RouterOS `distance`.
* `mode` - (Optional) Type: `string`. RouterOS `mode`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `rates` - (Optional) Type: `string`. Name of a `/caps-man/rates` profile to apply.
* `security` - (Optional) Type: `string`. Name of a `/caps-man/security` profile to apply.
* `ssid` - (Optional) Type: `string`. RouterOS `ssid`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_caps_man_configuration.example '*3'

# Named router
terraform import routeros_caps_man_configuration.example 'home/*3'

# By name
terraform import routeros_caps_man_configuration.example 'home/my-resource-name'
```
