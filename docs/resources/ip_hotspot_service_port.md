---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_hotspot_service_port"
description: |-
  Manages the RouterOS `/ip/hotspot/service-port` menu.
---

# Resource: routeros_ip_hotspot_service_port

Manages the RouterOS `/ip/hotspot/service-port` menu.

## Example Usage

```terraform
resource "routeros_ip_hotspot_service_port" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # disabled = true
  # name = "replace-me"
  # ports = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `ports` - (Optional) Type: `number`. RouterOS `ports`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_ip_hotspot_service_port.example 'home::*3'
```
