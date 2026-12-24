---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_ipsec_key_qkd"
description: |-
  Manages the RouterOS `/ip/ipsec/key/qkd` menu.
---

# Resource: routeros_ip_ipsec_key_qkd

Manages the RouterOS `/ip/ipsec/key/qkd` menu.

## Example Usage

```terraform
resource "routeros_ip_ipsec_key_qkd" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # address = "replace-me"
  # cache_size = 0
  # certificate = "replace-me"
  # enabled = true
  # key_size = 0
  # kme_id = "replace-me"
  # peer_sae_id = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `cache_size` - (Optional) Type: `number`. RouterOS `cache-size`.
* `certificate` - (Optional) Type: `string`. RouterOS `certificate`.
* `enabled` - (Optional) Type: `bool`. RouterOS `enabled`.
* `key_size` - (Optional) Type: `number`. RouterOS `key-size`.
* `kme_id` - (Optional) Type: `string`. RouterOS `kme-id`.
* `peer_sae_id` - (Optional) Type: `string`. RouterOS `peer-sae-id`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_ip_ipsec_key_qkd.example 'home::*3'
```
