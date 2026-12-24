---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_tftp"
description: |-
  Manages the RouterOS `/ip/tftp` menu.
---

# Resource: routeros_ip_tftp

Manages the RouterOS `/ip/tftp` menu.

## Example Usage

```terraform
resource "routeros_ip_tftp" "tftp_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # allow = true
  # ip_addresses = "replace-me"
  # read_only = true
  # real_filename = "replace-me"
  # req_filename = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allow` - (Optional) Type: `bool`. RouterOS `allow`.
* `allow_overwrite` - (Optional) Type: `string`. RouterOS `allow-overwrite`.
* `allow_rollover` - (Optional) Type: `string`. RouterOS `allow-rollover`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `ip_addresses` - (Optional) Type: `string`. RouterOS `ip-addresses`.
* `read_only` - (Optional) Type: `bool`. RouterOS `read-only`.
* `reading_window_size` - (Optional) Type: `string`. RouterOS `reading-window-size`.
* `real_filename` - (Optional) Type: `string`. RouterOS `real-filename`.
* `req_filename` - (Optional) Type: `string`. RouterOS `req-filename`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `hits` - (Read-only) Type: `number`. RouterOS `hits`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_tftp.example '*3'

# Named router
terraform import routeros_ip_tftp.example 'home/*3'
```
