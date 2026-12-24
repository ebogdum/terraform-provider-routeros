---
subcategory: "Hotspot"
page_title: "RouterOS: routeros_ip_hotspot_user_profile"
description: |-
  Manages the RouterOS `/ip/hotspot/user/profile` menu.
---

# Resource: routeros_ip_hotspot_user_profile

Manages the RouterOS `/ip/hotspot/user/profile` menu.

## Example Usage

```terraform
resource "routeros_ip_hotspot_user_profile" "profile_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # add_mac_cookie = false
  # address_list = "replace-me"
  # idle_timeout = "replace-me"
  # keepalive_timeout = "1h"
  # mac_cookie_timeout = "1h"
  # name = "tf-example"
  # shared_users = 0
  # status_autorefresh = "1h"
  # transparent_proxy = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `add_mac_cookie` - (Optional) Type: `bool`. RouterOS `add-mac-cookie`.
* `address_list` - (Optional) Type: `string`. RouterOS `address-list`.
* `idle_timeout` - (Optional) Type: `string`. RouterOS `idle-timeout`.
* `keepalive_timeout` - (Optional) Type: `string`. RouterOS `keepalive-timeout`.
* `mac_cookie_timeout` - (Optional) Type: `string`. RouterOS `mac-cookie-timeout`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `shared_users` - (Optional) Type: `string`. A number, or `unlimited`.
* `status_autorefresh` - (Optional) Type: `string`. RouterOS `status-autorefresh`.
* `transparent_proxy` - (Optional) Type: `bool`. RouterOS `transparent-proxy`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_hotspot_user_profile.example '*3'

# Named router
terraform import routeros_ip_hotspot_user_profile.example 'home/*3'

# By name
terraform import routeros_ip_hotspot_user_profile.example 'home/my-resource-name'
```
