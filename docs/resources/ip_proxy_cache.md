---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_proxy_cache"
description: |-
  Manages the RouterOS `/ip/proxy/cache` menu.
---

# Resource: routeros_ip_proxy_cache

Manages the RouterOS `/ip/proxy/cache` menu.

## Example Usage

```terraform
resource "routeros_ip_proxy_cache" "cache_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # action = "replace-me"
  # dst_address = "10.99.0.0/24"
  # dst_port = "443"
  # path = "replace-me"
  # src_address = "10.99.0.0/24"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `action` - (Optional) Type: `string`. RouterOS `action`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dst_address` - (Optional) Type: `string`. RouterOS `dst-address`.
* `dst_host` - (Optional) Type: `string`. RouterOS `dst-host`.
* `dst_port` - (Optional) Type: `string`. RouterOS `dst-port`.
* `local_port` - (Optional) Type: `string`. RouterOS `local-port`.
* `method` - (Optional) Type: `string`. RouterOS `method`.
* `path` - (Optional) Type: `string`. RouterOS `path`.
* `src_address` - (Optional) Type: `string`. RouterOS `src-address`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_proxy_cache.example '*3'

# Named router
terraform import routeros_ip_proxy_cache.example 'home/*3'
```
