---
subcategory: "Wireless"
page_title: "RouterOS: routeros_interface_wifi_access_list"
description: |-
  Manages the RouterOS `/interface/wifi/access-list` menu.
---

# Resource: routeros_interface_wifi_access_list

Manages the RouterOS `/interface/wifi/access-list` menu.

## Example Usage

```terraform
resource "routeros_interface_wifi_access_list" "access_list_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # action = "replace-me"
  # allow_signal_out_of_range = "replace-me"
  # client_isolation = "replace-me"
  # interface = "ether1"
  # mac_address = "10.99.0.0/24"
  # mac_address_mask = "replace-me"
  # multi_passphrase_group = "replace-me"
  # passphrase = "replace-me"
  # radius_accounting = "replace-me"
  # signal_range = "replace-me"
  # ssid_regexp = "replace-me"
  # time = "replace-me"
  # vlan_id = "replace-me"
  # weekdays = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `action` - (Optional) Type: `string`. RouterOS `action`.
* `allow_signal_out_of_range` - (Optional) Type: `string`. RouterOS `allow-signal-out-of-range`.
* `client_isolation` - (Optional) Type: `string`. RouterOS `client-isolation`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `days` - (Optional) Type: `string`. RouterOS `days`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `mac_address_mask` - (Optional) Type: `string`. RouterOS `mac-address-mask`.
* `multi_passphrase_group` - (Optional) Type: `string`. RouterOS `multi-passphrase-group`.
* `passphrase` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `radius_accounting` - (Optional) Type: `string`. RouterOS `radius-accounting`.
* `signal_range` - (Optional) Type: `string`. RouterOS `signal-range`.
* `ssid_regexp` - (Optional) Type: `string`. RouterOS `ssid-regexp`.
* `time` - (Optional) Type: `string`. RouterOS `time`.
* `vlan_id` - (Optional) Type: `string`. RouterOS `vlan-id`.
* `weekdays` - (Optional) Type: `string`. RouterOS `days`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `last_logged_in` - (Read-only) Type: `string`. RouterOS `last-logged-in`.
* `last_logged_out` - (Read-only) Type: `string`. RouterOS `last-logged-out`.
* `times_matched` - (Read-only) Type: `string`. RouterOS `times-matched`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_wifi_access_list.example '*3'

# Named router
terraform import routeros_interface_wifi_access_list.example 'home/*3'
```
