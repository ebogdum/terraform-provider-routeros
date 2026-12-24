---
subcategory: "DNS"
page_title: "RouterOS: routeros_ip_dns_forwarders"
description: |-
  Manages the RouterOS `/ip/dns/forwarders` menu.
---

# Resource: routeros_ip_dns_forwarders

Manages the RouterOS `/ip/dns/forwarders` menu.

## Example Usage

```terraform
resource "routeros_ip_dns_forwarders" "forwarders_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment  = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # dns_servers = "replace-me"
  # do_h_servers = "replace-me"
  # name = "tf-example"
  # verify_do_h_certificate = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dns_servers` - (Optional) Type: `string`. RouterOS `dns-servers`.
* `doh_servers` - (Optional) Type: `string`. RouterOS `doh-servers`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `verify_doh_cert` - (Optional) Type: `string`. RouterOS `verify-doh-cert`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dns_forwarders.example '*3'

# Named router
terraform import routeros_ip_dns_forwarders.example 'home/*3'

# By name
terraform import routeros_ip_dns_forwarders.example 'home/my-resource-name'
```
