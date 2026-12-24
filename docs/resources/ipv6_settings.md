---
subcategory: "IPv6"
page_title: "RouterOS: routeros_ipv6_settings"
description: |-
  Manages the RouterOS `/ipv6/settings` menu.
---

# Resource: routeros_ipv6_settings

Manages the RouterOS `/ipv6/settings` menu.

## Example Usage

```terraform
resource "routeros_ipv6_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # accept_redirects = "replace-me"
  # accept_router_advertisements = "replace-me"
  # accept_router_advertisements_on = "replace-me"
  # allow_fast_path = false
  # disable_ipv6 = false
  # disable_link_local_address = "10.99.0.0/24"
  # forward = false
  # max_neighbor_entries = 0
  # min_neighbor_entries = 0
  # multipath_hash_policy = "replace-me"
  # soft_max_neighbor_entries = 0
  # stale_neighbor_detect_interval = 0
  # stale_neighbor_timeout = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `accept_redirects` - (Optional) Type: `string`. RouterOS `accept-redirects`.
* `accept_router_advertisements` - (Optional) Type: `string`. RouterOS `accept-router-advertisements`.
* `accept_router_advertisements_on` - (Optional) Type: `string`. RouterOS `accept-router-advertisements-on`.
* `allow_fast_path` - (Optional) Type: `bool`. RouterOS `allow-fast-path`.
* `disable_ipv6` - (Optional) Type: `bool`. RouterOS `disable-ipv6`.
* `disable_link_local_address` - (Optional) Type: `bool`. RouterOS `disable-link-local-address`.
* `forward` - (Optional) Type: `bool`. RouterOS `forward`.
* `ipv6_fasttrack_bytes` - (Optional) Type: `number`. RouterOS `ipv6-fasttrack-bytes`.
* `ipv6_fasttrack_packets` - (Optional) Type: `number`. RouterOS `ipv6-fasttrack-packets`.
* `max_neighbor_entries` - (Optional) Type: `number`. RouterOS `max-neighbor-entries`.
* `min_neighbor_entries` - (Optional) Type: `number`. RouterOS `min-neighbor-entries`.
* `multipath_hash_policy` - (Optional) Type: `string`. RouterOS `multipath-hash-policy`.
* `soft_max_neighbor_entries` - (Optional) Type: `number`. RouterOS `soft-max-neighbor-entries`.
* `stale_neighbor_detect_interval` - (Optional) Type: `number`. RouterOS `stale-neighbor-detect-interval`.
* `stale_neighbor_timeout` - (Optional) Type: `number`. RouterOS `stale-neighbor-timeout`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `ipv6_fast_path_active` - (Read-only) Type: `bool`. RouterOS `ipv6-fast-path-active`.
* `ipv6_fast_path_bytes` - (Read-only) Type: `number`. RouterOS `ipv6-fast-path-bytes`.
* `ipv6_fast_path_packets` - (Read-only) Type: `number`. RouterOS `ipv6-fast-path-packets`.
* `ipv6_fasttrack_active` - (Read-only) Type: `bool`. RouterOS `ipv6-fasttrack-active`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ipv6_settings.this 'home'
```
