---
subcategory: "DNS"
page_title: "RouterOS: routeros_ip_dns"
description: |-
  Manages the RouterOS `/ip/dns` menu.
---

# Resource: routeros_ip_dns

Manages the RouterOS `/ip/dns` menu.

## Example Usage

```terraform
resource "routeros_ip_dns" "dns_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # address_list_extra_time = "1h"
  # allow_remote_requests = false
  # cache_max_ttl = "1h"
  # cache_size = 0
  # doh_max_concurrent_queries = 0
  # doh_max_server_connections = 0
  # doh_timeout = "1h"
  # max_concurrent_queries = 0
  # max_concurrent_tcp_sessions = 0
  # max_udp_packet_size = 0
  # mdns_repeat_ifaces = "replace-me"
  # query_server_timeout = "1h"
  # query_total_timeout = "1h"
  # servers = "replace-me"
  # use_doh_server = "replace-me"
  # verify_doh_cert = false
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address_list_extra_time` - (Optional) Type: `string`. RouterOS `address-list-extra-time`.
* `allow_remote_requests` - (Optional) Type: `bool`. RouterOS `allow-remote-requests`.
* `cache_max_ttl` - (Optional) Type: `string`. RouterOS `cache-max-ttl`.
* `cache_size` - (Optional) Type: `number`. RouterOS `cache-size`.
* `doh_max_concurrent_queries` - (Optional) Type: `number`. RouterOS `doh-max-concurrent-queries`.
* `doh_max_server_connections` - (Optional) Type: `number`. RouterOS `doh-max-server-connections`.
* `doh_timeout` - (Optional) Type: `string`. RouterOS `doh-timeout`.
* `max_concurrent_queries` - (Optional) Type: `number`. RouterOS `max-concurrent-queries`.
* `max_concurrent_tcp_sessions` - (Optional) Type: `number`. RouterOS `max-concurrent-tcp-sessions`.
* `max_udp_packet_size` - (Optional) Type: `number`. RouterOS `max-udp-packet-size`.
* `mdns_repeat_ifaces` - (Optional) Type: `string`. RouterOS `mdns-repeat-ifaces`.
* `query_server_timeout` - (Optional) Type: `string`. RouterOS `query-server-timeout`.
* `query_total_timeout` - (Optional) Type: `string`. RouterOS `query-total-timeout`.
* `servers` - (Optional) Type: `string`. RouterOS `servers`.
* `use_doh_server` - (Optional) Type: `string`. RouterOS `use-doh-server`.
* `verify_doh_cert` - (Optional) Type: `bool`. RouterOS `verify-doh-cert`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `cache_used` - (Read-only) Type: `number`. RouterOS `cache-used`.
* `dynamic_servers` - (Read-only) Type: `string`. RouterOS `dynamic-servers`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_dns.this 'home'
```
