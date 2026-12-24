---
subcategory: "Hotspot"
page_title: "RouterOS: routeros_ip_hotspot_walled_garden"
description: |-
  Manages the RouterOS `/ip/hotspot/walled-garden` menu.
---

# Resource: routeros_ip_hotspot_walled_garden

Manages the RouterOS `/ip/hotspot/walled-garden` menu.

## Example Usage

```terraform
resource "routeros_ip_hotspot_walled_garden" "walled_garden_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # action = "replace-me"
  # dst_port = "443"
  # path = "replace-me"
  # server = "replace-me"
  # src_address = "10.99.0.0/24"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `action` - (Optional) Type: `string`. RouterOS `action`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dst_host` - (Optional) Type: `string`. RouterOS `dst-host`.
* `dst_port` - (Optional) Type: `string`. RouterOS `dst-port`.
* `method` - (Optional) Type: `string`. RouterOS `method`.
* `path` - (Optional) Type: `string`. RouterOS `path`.
* `server` - (Optional) Type: `string`. RouterOS `server`.
* `src_address` - (Optional) Type: `string`. RouterOS `src-address`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_hotspot_walled_garden.example '*3'

# Named router
terraform import routeros_ip_hotspot_walled_garden.example 'home/*3'
```
