---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_proxy"
description: |-
  Manages the RouterOS `/ip/proxy` menu.
---

# Resource: routeros_ip_proxy

Manages the RouterOS `/ip/proxy` menu.

## Example Usage

```terraform
resource "routeros_ip_proxy" "proxy_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # always_from_cache = false
  # anonymous = false
  # cache_administrator = "replace-me"
  # cache_hit_dscp = 0
  # cache_on_disk = false
  # cache_path = "replace-me"
  # enabled = false
  # max_cache_object_size = 0
  # max_cache_size = "replace-me"
  # max_client_connections = 0
  # max_fresh_time = "1h"
  # max_server_connections = 0
  # parent_proxy = "10.99.0.1"
  # parent_proxy_port = "443"
  # port = "443"
  # serialize_connections = false
  # src_address = "10.99.0.0/24"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `always_from_cache` - (Optional) Type: `bool`. RouterOS `always-from-cache`.
* `anonymous` - (Optional) Type: `bool`. RouterOS `anonymous`.
* `cache_administrator` - (Optional) Type: `string`. RouterOS `cache-administrator`.
* `cache_hit_dscp` - (Optional) Type: `number`. RouterOS `cache-hit-dscp`.
* `cache_on_disk` - (Optional) Type: `bool`. RouterOS `cache-on-disk`.
* `cache_path` - (Optional) Type: `string`. RouterOS `cache-path`.
* `enabled` - (Optional) Type: `bool`. RouterOS `enabled`.
* `max_cache_object_size` - (Optional) Type: `number`. RouterOS `max-cache-object-size`.
* `max_cache_size` - (Optional) Type: `string`. RouterOS `max-cache-size`.
* `max_client_connections` - (Optional) Type: `number`. RouterOS `max-client-connections`.
* `max_fresh_time` - (Optional) Type: `string`. RouterOS `max-fresh-time`.
* `max_server_connections` - (Optional) Type: `number`. RouterOS `max-server-connections`.
* `parent_proxy` - (Optional) Type: `string`. RouterOS `parent-proxy`.
* `parent_proxy_port` - (Optional) Type: `number`. RouterOS `parent-proxy-port`.
* `port` - (Optional) Type: `number`. RouterOS `port`.
* `serialize_connections` - (Optional) Type: `bool`. RouterOS `serialize-connections`.
* `src_address` - (Optional) Type: `string`. RouterOS `src-address`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_proxy.this 'home'
```
