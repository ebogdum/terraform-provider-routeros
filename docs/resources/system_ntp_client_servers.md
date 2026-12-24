---
subcategory: "NTP"
page_title: "RouterOS: routeros_system_ntp_client_servers"
description: |-
  Manages the RouterOS `/system/ntp/client/servers` menu.
---

# Resource: routeros_system_ntp_client_servers

Manages the RouterOS `/system/ntp/client/servers` menu.

## Example Usage

```terraform
resource "routeros_system_ntp_client_servers" "servers_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "replace-me"
  # auth_key = "REDACTED"
  # iburst = true
  # max_poll = 10
  # min_poll = 6
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `auth_key` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `iburst` - (Optional) Type: `bool`. RouterOS `iburst`.
* `max_poll` - (Optional) Type: `number`. RouterOS `max-poll`.
* `min_poll` - (Optional) Type: `number`. RouterOS `min-poll`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `keys` - (Read-only) Type: `string`. RouterOS `keys`.
* `resolved_address` - (Read-only) Type: `string`. RouterOS `resolved-address`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_system_ntp_client_servers.example '*3'

# Named router
terraform import routeros_system_ntp_client_servers.example 'home/*3'
```
