---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_settings"
description: |-
  Manages the RouterOS `/ip/settings` menu.
---

# Resource: routeros_ip_settings

Manages the RouterOS `/ip/settings` menu.

## Example Usage

```terraform
resource "routeros_ip_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # accept_redirects = false
  # accept_source_route = false
  # allow_fast_path = false
  # arp_timeout = "1h"
  # icmp_errors_use_inbound_interface_address = "10.99.0.0/24"
  # icmp_rate_limit = 0
  # icmp_rate_mask = 0
  # ip_forward = false
  # ipv4_multipath_hash_policy = "replace-me"
  # max_neighbor_entries = 0
  # rp_filter = "no"
  # secure_redirects = false
  # send_redirects = false
  # tcp_syncookies = false
  # tcp_timestamps = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `accept_redirects` - (Optional) Type: `bool`. RouterOS `accept-redirects`.
* `accept_source_route` - (Optional) Type: `bool`. RouterOS `accept-source-route`.
* `allow_fast_path` - (Optional) Type: `bool`. RouterOS `allow-fast-path`.
* `arp_timeout` - (Optional) Type: `string`. RouterOS `arp-timeout`.
* `icmp_errors_use_inbound_interface_address` - (Optional) Type: `bool`. RouterOS `icmp-errors-use-inbound-interface-address`.
* `icmp_rate_limit` - (Optional) Type: `number`. RouterOS `icmp-rate-limit`.
* `icmp_rate_mask` - (Optional) Type: `number`. RouterOS `icmp-rate-mask`.
* `ip_forward` - (Optional) Type: `bool`. RouterOS `ip-forward`.
* `ipv4_fasttrack_bytes` - (Optional) Type: `number`. RouterOS `ipv4-fasttrack-bytes`.
* `ipv4_fasttrack_packets` - (Optional) Type: `number`. RouterOS `ipv4-fasttrack-packets`.
* `ipv4_fragment_time` - (Optional) Type: `string`. RouterOS `ipv4-fragment-time`.
* `ipv4_high_fragment_thresh` - (Optional) Type: `string`. RouterOS `ipv4-high-fragment-thresh`.
* `ipv4_multipath_hash_policy` - (Optional) Type: `string`. RouterOS `ipv4-multipath-hash-policy`.
* `max_neighbor_entries` - (Optional) Type: `number`. RouterOS `max-neighbor-entries`.
* `rp_filter` - (Optional) Type: `string`. Reverse path filtering: `no`, `loose` (RFC 3704 loose mode) or `strict` (drop packets arriving on an asymmetric path).
* `secure_redirects` - (Optional) Type: `bool`. RouterOS `secure-redirects`.
* `send_redirects` - (Optional) Type: `bool`. RouterOS `send-redirects`.
* `tcp_syncookies` - (Optional) Type: `bool`. RouterOS `tcp-syncookies`.
* `tcp_timestamps` - (Optional) Type: `string`. RouterOS `tcp-timestamps`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `ipv4_fast_path_active` - (Read-only) Type: `bool`. RouterOS `ipv4-fast-path-active`.
* `ipv4_fast_path_bytes` - (Read-only) Type: `number`. RouterOS `ipv4-fast-path-bytes`.
* `ipv4_fast_path_packets` - (Read-only) Type: `number`. RouterOS `ipv4-fast-path-packets`.
* `ipv4_fasttrack_active` - (Read-only) Type: `bool`. RouterOS `ipv4-fasttrack-active`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_settings.this 'home'
```
