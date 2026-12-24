---
subcategory: "System & misc"
page_title: "RouterOS: routeros_caps_man_provisioning"
description: |-
  Manages the RouterOS `/caps-man/provisioning` menu.
---

# Resource: routeros_caps_man_provisioning

Manages the RouterOS `/caps-man/provisioning` menu.

## Example Usage

```terraform
resource "routeros_caps_man_provisioning" "provisioning_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # action = "none"
  # common_name_regexp = "replace-me"
  # hw_supported_modes = "replace-me"
  # identity_regexp = "replace-me"
  # ip_address_ranges = "replace-me"
  # master_configuration = "replace-me"
  # name_format = "cap"
  # name_prefix = "replace-me"
  # radio_mac = "02:00:00:00:00:01"
  # slave_configuration = "replace-me"
  # slave_configurations = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `action` - (Optional) Type: `string`. RouterOS `action`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `common_name_regexp` - (Optional) Type: `string`. RouterOS `common-name-regexp`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `hw_supported_modes` - (Optional) Type: `string`. RouterOS `hw-supported-modes`.
* `identity_regexp` - (Optional) Type: `string`. RouterOS `identity-regexp`.
* `ip_address_ranges` - (Optional) Type: `string`. RouterOS `ip-address-ranges`.
* `master_configuration` - (Optional) Type: `string`. RouterOS `master-configuration`.
* `name_format` - (Optional) Type: `string`. RouterOS `name-format`.
* `name_prefix` - (Optional) Type: `string`. RouterOS `name-prefix`.
* `radio_mac` - (Optional) Type: `string`. RouterOS `radio-mac`.
* `slave_configuration` - (Optional) Type: `string`. RouterOS `slave-configuration`.
* `slave_configurations` - (Optional) Type: `string`. RouterOS `slave-configurations`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_caps_man_provisioning.example '*3'

# Named router
terraform import routeros_caps_man_provisioning.example 'home/*3'
```
