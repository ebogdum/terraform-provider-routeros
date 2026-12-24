---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_rpki_session"
description: |-
  Manages the RouterOS `/routing/rpki/session` menu.
---

# Resource: routeros_routing_rpki_session

Manages the RouterOS `/routing/rpki/session` menu.

Read-only: RouterOS creates these rows itself, so they can only be imported.

## Example Usage

```terraform
resource "routeros_routing_rpki_session" "session_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # address = "replace-me"
  # expires = "1h"
  # group = "replace-me"
  # port = "443"
  # serial = 0
  # session = 0
  # state = "idle"
  # version = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `expires` - (Optional) Type: `string`. RouterOS `expires`.
* `group` - (Optional) Type: `string`. RouterOS `group`.
* `port` - (Optional) Type: `number`. RouterOS `port`.
* `serial` - (Optional) Type: `number`. RouterOS `serial`.
* `session` - (Optional) Type: `number`. RouterOS `session`.
* `state` - (Optional) Type: `string`. RouterOS `state`.
* `version` - (Optional) Type: `number`. RouterOS `version`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_rpki_session.example '*3'

# Named router
terraform import routeros_routing_rpki_session.example 'home/*3'
```
