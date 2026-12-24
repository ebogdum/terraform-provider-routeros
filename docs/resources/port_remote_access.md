---
subcategory: "System & misc"
page_title: "RouterOS: routeros_port_remote_access"
description: |-
  Manages the RouterOS `/port/remote-access` menu.
---

# Resource: routeros_port_remote_access

Manages the RouterOS `/port/remote-access` menu.

## Example Usage

```terraform
resource "routeros_port_remote_access" "remote_access_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # channel = "replace-me"
  # local_address = "10.99.0.1"
  # port = "443"
  # protocol = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `channel` - (Optional) Type: `string`. RouterOS `channel`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `ip_port` - (Optional) Type: `string`. RouterOS `ip-port`.
* `local_address` - (Optional) Type: `string`. RouterOS `local-address`.
* `log_file` - (Optional) Type: `string`. RouterOS `log-file`.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `protocol` - (Optional) Type: `string`. RouterOS `protocol`.
* `remote_addresses` - (Optional) Type: `string`. RouterOS `remote-addresses`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_port_remote_access.example '*3'

# Named router
terraform import routeros_port_remote_access.example 'home/*3'
```
