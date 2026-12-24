---
subcategory: "PPP"
page_title: "RouterOS: routeros_ppp_secret"
description: |-
  Manages the RouterOS `/ppp/secret` menu.
---

# Resource: routeros_ppp_secret

Manages the RouterOS `/ppp/secret` menu.

## Example Usage

```terraform
resource "routeros_ppp_secret" "secret_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # caller_id = "replace-me"
  # ipv6_routes = "replace-me"
  # limit_bytes_in = "replace-me"
  # limit_bytes_out = "replace-me"
  # local_address = "10.99.0.1"
  # password = "REDACTED"
  # profile = "replace-me"
  # remote_address = "10.99.0.1"
  # remote_ipv6_prefix = "replace-me"
  # routes = "replace-me"
  # service = "any"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `caller_id` - (Optional) Type: `string`. RouterOS `caller-id`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `ipv6_routes` - (Optional) Type: `string`. RouterOS `ipv6-routes`.
* `limit_bytes_in` - (Optional) Type: `string`. RouterOS `limit-bytes-in`.
* `limit_bytes_out` - (Optional) Type: `string`. RouterOS `limit-bytes-out`.
* `local_address` - (Optional) Type: `string`. RouterOS `local-address`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `profile` - (Optional) Type: `string`. RouterOS `profile`.
* `remote_address` - (Optional) Type: `string`. RouterOS `remote-address`.
* `remote_ipv6_prefix` - (Optional) Type: `string`. RouterOS `remote-ipv6-prefix`.
* `routes` - (Optional) Type: `string`. RouterOS `routes`.
* `service` - (Optional) Type: `string`. RouterOS `service`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `ipv6` - (Read-only) Type: `string`. RouterOS `ipv6`.
* `last_caller_id` - (Read-only) Type: `string`. RouterOS `last-caller-id`.
* `last_disconnect_reason` - (Read-only) Type: `string`. RouterOS `last-disconnect-reason`.
* `last_logged_out` - (Read-only) Type: `string`. RouterOS `last-logged-out`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ppp_secret.example '*3'

# Named router
terraform import routeros_ppp_secret.example 'home/*3'

# By name
terraform import routeros_ppp_secret.example 'home/my-resource-name'
```
