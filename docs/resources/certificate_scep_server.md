---
subcategory: "Certificates"
page_title: "RouterOS: routeros_certificate_scep_server"
description: |-
  Manages the RouterOS `/certificate/scep-server` menu.
---

# Resource: routeros_certificate_scep_server

Manages the RouterOS `/certificate/scep-server` menu.

Needs a CA certificate that is already on the router.

## Example Usage

```terraform
resource "routeros_certificate_scep_server" "scep_server_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # days_valid = 1
  # path = "replace-me"
  # request_lifetime = "3600"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `ca_cert` - (Optional) Type: `string`. RouterOS `ca-cert`.
* `days_valid` - (Optional) Type: `number`. RouterOS `days-valid`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `next_ca_cert` - (Optional) Type: `string`. RouterOS `next-ca-cert`.
* `path` - (Optional) Type: `string`. RouterOS `path`.
* `request_lifetime` - (Optional) Type: `string`. RouterOS `request-lifetime`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `ca_certificate` - (Read-only) Type: `string`. RouterOS `ca-certificate`.
* `next_ca_certificate` - (Read-only) Type: `string`. RouterOS `next-ca-certificate`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_certificate_scep_server.example '*3'

# Named router
terraform import routeros_certificate_scep_server.example 'home/*3'
```
