---
subcategory: "Certificates"
page_title: "RouterOS: routeros_certificate_crl"
description: |-
  Manages the RouterOS `/certificate/crl` menu.
---

# Resource: routeros_certificate_crl

Manages the RouterOS `/certificate/crl` menu.

## Example Usage

```terraform
resource "routeros_certificate_crl" "crl_example" {
  # router = "my-router"  # which router to target; omit for the default
  url = "https://example.com"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `url` - (Required) Type: `string`. RouterOS `url`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `akid` - (Read-only) Type: `string`. RouterOS `akid`.
* `certificate` - (Read-only) Type: `string`. RouterOS `certificate`.
* `download` - (Read-only) Type: `string`. RouterOS `download`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `expired` - (Read-only) Type: `bool`. RouterOS `expired`.
* `flush` - (Read-only) Type: `string`. RouterOS `flush`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `last_update` - (Read-only) Type: `string`. RouterOS `last-update`.
* `next_update` - (Read-only) Type: `string`. RouterOS `next-update`.
* `num` - (Read-only) Type: `number`. RouterOS `num`.
* `revoked` - (Read-only) Type: `number`. RouterOS `revoked`.
* `signature` - (Read-only) Type: `string`. RouterOS `signature`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_certificate_crl.example '*3'

# Named router
terraform import routeros_certificate_crl.example 'home/*3'
```
