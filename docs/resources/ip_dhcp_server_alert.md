---
subcategory: "DHCP"
page_title: "RouterOS: routeros_ip_dhcp_server_alert"
description: |-
  Manages the RouterOS `/ip/dhcp-server/alert` menu.
---

# Resource: routeros_ip_dhcp_server_alert

Manages the RouterOS `/ip/dhcp-server/alert` menu.

## Example Usage

```terraform
resource "routeros_ip_dhcp_server_alert" "alert_example" {
  # router = "my-router"  # which router to target; omit for the default
  interface = "ether1"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # alert_timeout = "3600"
  # on_alert = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `alert_timeout` - (Optional) Type: `string`. RouterOS `alert-timeout`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `on_alert` - (Optional) Type: `string`. RouterOS `on-alert`.
* `valid_server` - (Optional) Type: `string`. RouterOS `valid-server`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `reset_alert` - (Read-only) Type: `string`. RouterOS `reset-alert`.
* `unknown_servers` - (Read-only) Type: `string`. RouterOS `unknown-servers`.
* `valid_servers` - (Read-only) Type: `string`. RouterOS `valid-servers`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dhcp_server_alert.example '*3'

# Named router
terraform import routeros_ip_dhcp_server_alert.example 'home/*3'
```
