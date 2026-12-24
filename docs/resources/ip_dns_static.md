---
subcategory: "DNS"
page_title: "RouterOS: routeros_ip_dns_static"
description: |-
  Manages the RouterOS `/ip/dns/static` menu.
---

# Resource: routeros_ip_dns_static

Manages the RouterOS `/ip/dns/static` menu.

Set either `name` or `regexp`.

## Example Usage

```terraform
resource "routeros_ip_dns_static" "static_example" {
  # router = "my-router"  # which router to target; omit for the default
  address = "127.0.0.1"
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address_list = "replace-me"
  # cname = "replace-me"
  # forward_to = "replace-me"
  # match_subdomain = "replace-me"
  # mx_exchange = "replace-me"
  # mx_preference = "replace-me"
  # ns = "replace-me"
  # regexp = "replace-me"
  # srv_port = "443"
  # srv_priority = "replace-me"
  # srv_target = "replace-me"
  # srv_weight = "replace-me"
  # text = "replace-me"
  # ttl = "replace-me"
  # type = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. IPv4/IPv6 address to return. Required when `type` is `"A"` or `"AAAA"` (the default); must be left unset for other types (`CNAME`, `FWD`, `MX`, `NS`, `SRV`, `TXT`, or a `regexp` entry).
* `address_list` - (Optional) Type: `string`. RouterOS `address-list`.
* `cname` - (Optional) Type: `string`. RouterOS `cname`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `forward_to` - (Optional) Type: `string`. RouterOS `forward-to`.
* `match_subdomain` - (Optional) Type: `string`. RouterOS `match-subdomain`.
* `mx_exchange` - (Optional) Type: `string`. RouterOS `mx-exchange`.
* `mx_preference` - (Optional) Type: `string`. RouterOS `mx-preference`.
* `name` - (Optional) Type: `string`. FQDN matched against incoming queries. Provide this or `regexp`, not both.
* `ns` - (Optional) Type: `string`. RouterOS `ns`.
* `regexp` - (Optional) Type: `string`. RouterOS `regexp`.
* `srv_port` - (Optional) Type: `string`. RouterOS `srv-port`.
* `srv_priority` - (Optional) Type: `string`. RouterOS `srv-priority`.
* `srv_target` - (Optional) Type: `string`. RouterOS `srv-target`.
* `srv_weight` - (Optional) Type: `string`. RouterOS `srv-weight`.
* `text` - (Optional) Type: `string`. RouterOS `text`.
* `ttl` - (Optional) Type: `string`. RouterOS `ttl`.
* `type` - (Optional) Type: `string`. Record type. Defaults to `A`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dns_static.example '*3'

# Named router
terraform import routeros_ip_dns_static.example 'home/*3'

# By name
terraform import routeros_ip_dns_static.example 'home/my-resource-name'
```
