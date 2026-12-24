---
subcategory: "Hotspot"
page_title: "RouterOS: routeros_ip_hotspot_user"
description: |-
  Manages the RouterOS `/ip/hotspot/user` menu.
---

# Resource: routeros_ip_hotspot_user

Manages the RouterOS `/ip/hotspot/user` menu.

## Example Usage

```terraform
resource "routeros_ip_hotspot_user" "user_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "10.99.0.1"
  # email = "replace-me"
  # limit_bytes_in = "replace-me"
  # limit_bytes_out = "replace-me"
  # limit_bytes_total = "replace-me"
  # limit_uptime = "1h"
  # mac_address = "10.99.0.0/24"
  # otp_secret = "REDACTED"
  # password = "REDACTED"
  # profile = "replace-me"
  # routes = "replace-me"
  # server = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `email` - (Optional) Type: `string`. RouterOS `email`.
* `limit_bytes_in` - (Optional) Type: `string`. RouterOS `limit-bytes-in`.
* `limit_bytes_out` - (Optional) Type: `string`. RouterOS `limit-bytes-out`.
* `limit_bytes_total` - (Optional) Type: `string`. RouterOS `limit-bytes-total`.
* `limit_uptime` - (Optional) Type: `string`. RouterOS `limit-uptime`.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `otp_secret` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `profile` - (Optional) Type: `string`. RouterOS `profile`.
* `routes` - (Optional) Type: `string`. RouterOS `routes`.
* `server` - (Optional) Type: `string`. RouterOS `server`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `bytes_in` - (Read-only) Type: `number`. RouterOS `bytes-in`.
* `bytes_out` - (Read-only) Type: `number`. RouterOS `bytes-out`.
* `def` - (Read-only) Type: `bool`. RouterOS `def`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `default`); RouterOS rejects it. Read-only and ignored on write - use `default`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `default`); RouterOS rejects it. Read-only and ignored on write - use `default`.
* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `nondef` - (Read-only) Type: `string`. RouterOS `nondef`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `default`); RouterOS rejects it. Read-only and ignored on write - use `default`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `default`); RouterOS rejects it. Read-only and ignored on write - use `default`.
* `nondefro` - (Read-only) Type: `string`. RouterOS `nondefro`.
* `packets_in` - (Read-only) Type: `number`. RouterOS `packets-in`.
* `packets_out` - (Read-only) Type: `number`. RouterOS `packets-out`.
* `reset_all_counters` - (Read-only) Type: `string`. RouterOS `reset-all-counters`.
* `reset_counters` - (Read-only) Type: `string`. RouterOS `reset-counters`.
* `uptime` - (Read-only) Type: `string`. RouterOS `uptime`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_hotspot_user.example '*3'

# Named router
terraform import routeros_ip_hotspot_user.example 'home/*3'

# By name
terraform import routeros_ip_hotspot_user.example 'home/my-resource-name'
```
