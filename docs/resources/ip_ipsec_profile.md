---
subcategory: "IPsec"
page_title: "RouterOS: routeros_ip_ipsec_profile"
description: |-
  Manages the RouterOS `/ip/ipsec/profile` menu.
---

# Resource: routeros_ip_ipsec_profile

Manages the RouterOS `/ip/ipsec/profile` menu.

## Example Usage

```terraform
resource "routeros_ip_ipsec_profile" "profile_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  # Optional attributes (uncomment as needed):
  # dh_group = ["16388"]
  # dpd_interval = "disable-dpd"
  # dpd_maximum_failures = 4
  # enc_algorithm = []
  # hash_algorithm = "replace-me"
  # lifebytes = 0
  # lifetime = "86400"
  # nat_traversal = true
  # ppk = "no"
  # proposal_check = "obey"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `dh_group` - (Optional) Type: `set`. RouterOS `dh-group`.
* `dpd_interval` - (Optional) Type: `string`. RouterOS `dpd-interval`.
* `dpd_maximum_failures` - (Optional) Type: `number`. RouterOS `dpd-maximum-failures`.
* `enc_algorithm` - (Optional) Type: `set`. RouterOS `enc-algorithm`.
* `hash_algorithm` - (Optional) Type: `string`. RouterOS `hash-algorithm`.
* `lifebytes` - (Optional) Type: `number`. RouterOS `lifebytes`.
* `lifetime` - (Optional) Type: `string`. RouterOS `lifetime`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `nat_traversal` - (Optional) Type: `bool`. RouterOS `nat-traversal`.
* `ppk` - (Optional) Type: `string`. RouterOS `ppk`.
* `prf_algorithm` - (Optional) Type: `string`. RouterOS `prf-algorithm`.
* `proposal_check` - (Optional) Type: `string`. RouterOS `proposal-check`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `encryption_algorithm` - (Read-only) Type: `string`. RouterOS `encryption-algorithm`.
* `hash_algorithms` - (Read-only) Type: `string`. RouterOS `hash-algorithms`.
* `prf_algorithms` - (Read-only) Type: `string`. RouterOS `prf-algorithms`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_ipsec_profile.example '*3'

# Named router
terraform import routeros_ip_ipsec_profile.example 'home/*3'

# By name
terraform import routeros_ip_ipsec_profile.example 'home/my-resource-name'
```
