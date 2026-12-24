---
subcategory: "Hotspot"
page_title: "RouterOS: routeros_ip_hotspot_walled_garden_ip"
description: |-
  Manages the RouterOS `/ip/hotspot/walled-garden/ip` menu.
---

# Resource: routeros_ip_hotspot_walled_garden_ip

Manages the RouterOS `/ip/hotspot/walled-garden/ip` menu.

## Example Usage

```terraform
resource "routeros_ip_hotspot_walled_garden_ip" "ip_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # action = "accept"
  # dst_address = "10.99.0.0/24"
  # dst_address_list = "my-list"
  # dst_host = "replace-me"
  # dst_port = "443"
  # protocol = "replace-me"
  # server = "replace-me"
  # src_address = "10.99.0.0/24"
  # src_address_list = "my-list"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `action` - (Optional) Type: `string`. RouterOS `action`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dst_address` - (Optional) Type: `string`. RouterOS `dst-address`.
* `dst_address_list` - (Optional) Type: `string`. RouterOS `dst-address-list`.
* `dst_host` - (Optional) Type: `string`. RouterOS `dst-host`.
* `dst_port` - (Optional) Type: `string`. RouterOS `dst-port`.
* `protocol` - (Optional) Type: `string`. RouterOS `protocol`.
* `server` - (Optional) Type: `string`. RouterOS `server`.
* `src_address` - (Optional) Type: `string`. RouterOS `src-address`.
* `src_address_list` - (Optional) Type: `string`. RouterOS `src-address-list`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_hotspot_walled_garden_ip.example '*3'

# Named router
terraform import routeros_ip_hotspot_walled_garden_ip.example 'home/*3'
```
