---
subcategory: "Hotspot"
page_title: "RouterOS: routeros_ip_hotspot"
description: |-
  Manages the RouterOS `/ip/hotspot` menu.
---

# Resource: routeros_ip_hotspot

Manages the RouterOS `/ip/hotspot` menu.

## Example Usage

```terraform
resource "routeros_ip_hotspot" "hotspot_example" {
  # router = "my-router"  # which router to target; omit for the default
  interface = "ether1"
  name = "tf-example"

  disabled = false

  # Optional attributes (uncomment as needed):
  # keepalive_timeout = "replace-me"
  # profile = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address_pool` - (Optional) Type: `string`. RouterOS `address-pool`.
* `addresses_per_mac` - (Optional) Type: `string`. RouterOS `addresses-per-mac`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `idle_timeout` - (Optional) Type: `string`. RouterOS `idle-timeout`.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `keepalive_timeout` - (Optional) Type: `string`. RouterOS `keepalive-timeout`.
* `login_timeout` - (Optional) Type: `string`. RouterOS `login-timeout`.
* `name` - (Required) Type: `string`. Descriptive name of the profile
* `profile` - (Optional) Type: `string`. RouterOS `profile`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_hotspot.example '*3'

# Named router
terraform import routeros_ip_hotspot.example 'home/*3'

# By name
terraform import routeros_ip_hotspot.example 'home/my-resource-name'
```
