---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_socksify"
description: |-
  Manages the RouterOS `/ip/socksify` menu.
---

# Resource: routeros_ip_socksify

Manages the RouterOS `/ip/socksify` menu.

## Example Usage

```terraform
resource "routeros_ip_socksify" "socksify_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # port = "443"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `connection_timeout` - (Optional) Type: `string`. RouterOS `connection-timeout`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `port` - (Optional) Type: `number`. RouterOS `port`.
* `socks5_password` - (Optional, Sensitive) Type: `string`. RouterOS `socks5-password`. **Sensitive.**
* `socks5_port` - (Optional) Type: `string`. RouterOS `socks5-port`.
* `socks5_server` - (Optional) Type: `string`. RouterOS `socks5-server`.
* `socks5_user` - (Optional) Type: `string`. RouterOS `socks5-user`.
* `comment` - (Optional) Type: `string`. Free-form comment.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_socksify.example '*3'

# Named router
terraform import routeros_ip_socksify.example 'home/*3'

# By name
terraform import routeros_ip_socksify.example 'home/my-resource-name'
```
