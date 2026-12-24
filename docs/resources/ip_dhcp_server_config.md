---
subcategory: "DHCP"
page_title: "RouterOS: routeros_ip_dhcp_server_config"
description: |-
  Manages the RouterOS `/ip/dhcp-server/config` menu.
---

# Resource: routeros_ip_dhcp_server_config

Manages the RouterOS `/ip/dhcp-server/config` menu.

## Example Usage

```terraform
resource "routeros_ip_dhcp_server_config" "config_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # accounting = false
  # interim_update = "1h"
  # radius_password = "REDACTED"
  # store_leases_disk = "1h"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `accounting` - (Optional) Type: `bool`. RouterOS `accounting`.
* `interim_update` - (Optional) Type: `string`. RouterOS `interim-update`.
* `radius_password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `store_leases_disk` - (Optional) Type: `string`. RouterOS `store-leases-disk`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_dhcp_server_config.this 'home'
```
