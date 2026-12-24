---
subcategory: "IPsec"
page_title: "RouterOS: routeros_ip_ipsec_settings"
description: |-
  Manages the RouterOS `/ip/ipsec/settings` menu.
---

# Resource: routeros_ip_ipsec_settings

Manages the RouterOS `/ip/ipsec/settings` menu.

## Example Usage

```terraform
resource "routeros_ip_ipsec_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # accounting = false
  # ddos_cookie_threshold = 0
  # interim_update = "1h"
  # xauth_use_radius = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `accounting` - (Optional) Type: `bool`. RouterOS `accounting`.
* `ddos_cookie_threshold` - (Optional) Type: `number`. RouterOS `ddos-cookie-threshold`.
* `interim_update` - (Optional) Type: `string`. RouterOS `interim-update`.
* `xauth_use_radius` - (Optional) Type: `bool`. RouterOS `xauth-use-radius`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_ipsec_settings.this 'home'
```
