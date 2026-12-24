---
subcategory: "Hotspot"
page_title: "RouterOS: routeros_ip_hotspot_ip_binding"
description: |-
  Manages the RouterOS `/ip/hotspot/ip-binding` menu.
---

# Resource: routeros_ip_hotspot_ip_binding

Manages the RouterOS `/ip/hotspot/ip-binding` menu.

Needs an existing hotspot.

## Example Usage

```terraform
resource "routeros_ip_hotspot_ip_binding" "ip_binding_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "10.99.0.0/24"
  # mac_address = "10.99.0.0/24"
  # server = "replace-me"
  # to_address = "10.99.0.0/24"
  # type = "regular"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `server` - (Optional) Type: `string`. RouterOS `server`.
* `to_address` - (Optional) Type: `string`. RouterOS `to-address`.
* `type` - (Optional) Type: `string`. RouterOS `type`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_hotspot_ip_binding.example '*3'

# Named router
terraform import routeros_ip_hotspot_ip_binding.example 'home/*3'
```
