---
subcategory: "Firewall"
page_title: "RouterOS: routeros_ip_firewall_connection_tracking"
description: |-
  Manages the RouterOS `/ip/firewall/connection/tracking` menu.
---

# Resource: routeros_ip_firewall_connection_tracking

Manages the RouterOS `/ip/firewall/connection/tracking` menu.

## Example Usage

```terraform
resource "routeros_ip_firewall_connection_tracking" "tracking_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # enabled = "replace-me"
  # generic_timeout = "1h"
  # icmp_timeout = "1h"
  # liberal_tcp_tracking = false
  # loose_tcp_tracking = false
  # tcp_close_timeout = "1h"
  # tcp_close_wait_timeout = "1h"
  # tcp_established_timeout = "1h"
  # tcp_fin_wait_timeout = "1h"
  # tcp_last_ack_timeout = "1h"
  # tcp_max_retrans_timeout = "1h"
  # tcp_syn_received_timeout = "1h"
  # tcp_syn_sent_timeout = "1h"
  # tcp_time_wait_timeout = "1h"
  # tcp_unacked_timeout = "1h"
  # udp_stream_timeout = "1h"
  # udp_timeout = "1h"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `enabled` - (Optional) Type: `string`. RouterOS `enabled`.
* `generic_timeout` - (Optional) Type: `string`. RouterOS `generic-timeout`.
* `icmp_timeout` - (Optional) Type: `string`. RouterOS `icmp-timeout`.
* `liberal_tcp_tracking` - (Optional) Type: `bool`. RouterOS `liberal-tcp-tracking`.
* `loose_tcp_tracking` - (Optional) Type: `bool`. RouterOS `loose-tcp-tracking`.
* `tcp_close_timeout` - (Optional) Type: `string`. RouterOS `tcp-close-timeout`.
* `tcp_close_wait_timeout` - (Optional) Type: `string`. RouterOS `tcp-close-wait-timeout`.
* `tcp_established_timeout` - (Optional) Type: `string`. RouterOS `tcp-established-timeout`.
* `tcp_fin_wait_timeout` - (Optional) Type: `string`. RouterOS `tcp-fin-wait-timeout`.
* `tcp_last_ack_timeout` - (Optional) Type: `string`. RouterOS `tcp-last-ack-timeout`.
* `tcp_max_retrans_timeout` - (Optional) Type: `string`. RouterOS `tcp-max-retrans-timeout`.
* `tcp_syn_received_timeout` - (Optional) Type: `string`. RouterOS `tcp-syn-received-timeout`.
* `tcp_syn_sent_timeout` - (Optional) Type: `string`. RouterOS `tcp-syn-sent-timeout`.
* `tcp_time_wait_timeout` - (Optional) Type: `string`. RouterOS `tcp-time-wait-timeout`.
* `tcp_unacked_timeout` - (Optional) Type: `string`. RouterOS `tcp-unacked-timeout`.
* `total_ip4_entries` - (Optional) Type: `number`. RouterOS `total-ip4-entries`.
* `total_ip6_entries` - (Optional) Type: `number`. RouterOS `total-ip6-entries`.
* `udp_stream_timeout` - (Optional) Type: `string`. RouterOS `udp-stream-timeout`.
* `udp_timeout` - (Optional) Type: `string`. RouterOS `udp-timeout`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `active_ipv4` - (Read-only) Type: `bool`. RouterOS `active-ipv4`.
* `active_ipv6` - (Read-only) Type: `bool`. RouterOS `active-ipv6`.
* `max_entries` - (Read-only) Type: `number`. RouterOS `max-entries`.
* `total_entries` - (Read-only) Type: `number`. RouterOS `total-entries`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_firewall_connection_tracking.this 'home'
```
