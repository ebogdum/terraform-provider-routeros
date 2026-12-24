---
subcategory: "Wireless"
page_title: "RouterOS: routeros_interface_wifi_provisioning"
description: |-
  Manages the RouterOS `/interface/wifi/provisioning` menu.
---

# Resource: routeros_interface_wifi_provisioning

Manages the RouterOS `/interface/wifi/provisioning` menu.

## Example Usage

```terraform
resource "routeros_interface_wifi_provisioning" "provisioning_example" {
  # router = "my-router"  # which router to target; omit for the default
  action = "create-dynamic-enabled"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address_ranges = "replace-me"
  # common_name_regexp = "replace-me"
  # identity_regexp = "replace-me"
  # master_configuration = "replace-me"
  # multi_link_mode = "replace-me"
  # name_format = "replace-me"
  # radio_mac = "replace-me"
  # slave_configurations = "replace-me"
  # slave_name_format = "replace-me"
  # supported_bands = "replace-me"
  # supported_hw_caps = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `action` - (Required) Type: `string`. RouterOS `action`.
* `address_ranges` - (Optional) Type: `string`. RouterOS `address-ranges`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `common_name_regexp` - (Optional) Type: `string`. RouterOS `common-name-regexp`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `identity_regexp` - (Optional) Type: `string`. RouterOS `identity-regexp`.
* `master_configuration` - (Optional) Type: `string`. RouterOS `master-configuration`.
* `multi_link_mode` - (Optional) Type: `string`. RouterOS `multi-link-mode`.
* `name_format` - (Optional) Type: `string`. RouterOS `name-format`.
* `radio_mac` - (Optional) Type: `string`. RouterOS `radio-mac`.
* `slave_configurations` - (Optional) Type: `string`. RouterOS `slave-configurations`.
* `slave_name_format` - (Optional) Type: `string`. RouterOS `slave-name-format`.
* `supported_bands` - (Optional) Type: `string`. RouterOS `supported-bands`.
* `supported_hw_caps` - (Optional) Type: `string`. RouterOS `supported-hw-caps`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_wifi_provisioning.example '*3'

# Named router
terraform import routeros_interface_wifi_provisioning.example 'home/*3'
```
