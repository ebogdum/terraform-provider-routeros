---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_media"
description: |-
  Manages the RouterOS `/ip/media` menu.
---

# Resource: routeros_ip_media

Manages the RouterOS `/ip/media` menu.

## Example Usage

```terraform
resource "routeros_ip_media" "media_example" {
  # router = "my-router"  # which router to target; omit for the default
  interface = "ether1"

  disabled = false

  # Optional attributes (uncomment as needed):
  # path = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allowed_hostname` - (Optional) Type: `string`. RouterOS `allowed-hostname`.
* `allowed_ip` - (Optional) Type: `string`. RouterOS `allowed-ip`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `friendly_name` - (Optional) Type: `string`. RouterOS `friendly-name`.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `path` - (Optional) Type: `string`. RouterOS `path`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_media.example '*3'

# Named router
terraform import routeros_ip_media.example 'home/*3'
```
