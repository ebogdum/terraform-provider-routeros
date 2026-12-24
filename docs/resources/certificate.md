---
subcategory: "Certificates"
page_title: "RouterOS: routeros_certificate"
description: |-
  Manages the RouterOS `/certificate` menu.
---

# Resource: routeros_certificate

Manages the RouterOS `/certificate` menu.

To issue a certificate, declare it here, then sign it with `routeros_certificate_sign`.

## Example Usage

```terraform
resource "routeros_certificate" "certificate_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # common_name = "replace-me"
  # country = "replace-me"
  # days_valid = 365
  # digest_algorithm = "md5"
  # key_size = "2048"
  # key_usage = "109"
  # locality = "replace-me"
  # name = "tf-example"
  # organization = "replace-me"
  # state = "replace-me"
  # subject_alt_name = "replace-me"
  # trust_store = "4.294967295e+09"
  # trusted = true
  # unit = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `common_name` - (Optional) Type: `string`. RouterOS `common-name`.
* `country` - (Optional) Type: `string`. RouterOS `country`.
* `days_valid` - (Optional) Type: `number`. RouterOS `days-valid`.
* `digest_algorithm` - (Optional) Type: `string`. RouterOS `digest-algorithm`.
* `key_size` - (Optional) Type: `string`. RouterOS `key-size`.
* `key_usage` - (Optional) Type: `string`. RouterOS `key-usage`.
* `locality` - (Optional) Type: `string`. RouterOS `locality`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `organization` - (Optional) Type: `string`. RouterOS `organization`.
* `state` - (Optional) Type: `string`. RouterOS `state`.
* `subject_alt_name` - (Optional) Type: `string`. RouterOS `subject-alt-name`.
* `trust_store` - (Optional) Type: `string`. RouterOS `trust-store`.
* `trusted` - (Optional) Type: `bool`. RouterOS `trusted`.
* `unit` - (Optional) Type: `string`. RouterOS `unit`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `acme` - (Read-only) Type: `bool`. RouterOS `acme`.
* `acme_status` - (Read-only) Type: `string`. RouterOS `acme-status`.
* `add_acme` - (Read-only) Type: `string`. RouterOS `add-acme`.
* `akid` - (Read-only) Type: `string`. RouterOS `akid`.
* `authority` - (Read-only) Type: `bool`. RouterOS `authority`.
* `ca` - (Read-only) Type: `string`. RouterOS `ca`.
* `ca_crl_host` - (Read-only) Type: `string`. RouterOS `ca-crl-host`.
* `ca_fingerprint` - (Read-only) Type: `string`. RouterOS `ca-fingerprint`.
* `card_reinstall` - (Read-only) Type: `string`. RouterOS `card-reinstall`.
* `card_verify` - (Read-only) Type: `string`. RouterOS `card-verify`.
* `create_cert_request` - (Read-only) Type: `string`. RouterOS `create-cert-request`.
* `crl` - (Read-only) Type: `bool`. RouterOS `crl`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `expired` - (Read-only) Type: `bool`. RouterOS `expired`.
* `expires_after` - (Read-only) Type: `string`. RouterOS `expires-after`.
* `export` - (Read-only) Type: `string`. RouterOS `export`.
* `fingerprint` - (Read-only) Type: `string`. RouterOS `fingerprint`.
* `has_acme_status` - (Read-only) Type: `string`. RouterOS `has-acme-status`.
* `import` - (Read-only) Type: `string`. RouterOS `import`.
* `invalid_after` - (Read-only) Type: `string`. RouterOS `invalid-after`.
* `invalid_before` - (Read-only) Type: `string`. RouterOS `invalid-before`.
* `issued` - (Read-only) Type: `bool`. RouterOS `issued`.
* `issuer` - (Read-only) Type: `string`. RouterOS `issuer`.
* `key_type` - (Read-only) Type: `string`. RouterOS `key-type`.
* `notsealed` - (Read-only) Type: `string`. RouterOS `notsealed`.
* `private_key` - (Read-only, Sensitive) Type: `bool`. **Sensitive.**
* `req_fingerprint` - (Read-only) Type: `string`. RouterOS `req-fingerprint`.
* `revoke` - (Read-only) Type: `string`. RouterOS `revoke`.
* `revoked` - (Read-only) Type: `bool`. RouterOS `revoked`.
* `revoked_time` - (Read-only) Type: `string`. RouterOS `revoked-time`.
* `scep_url` - (Read-only) Type: `string`. RouterOS `scep-url`.
* `sealed` - (Read-only) Type: `string`. RouterOS `sealed`.
* `sealed_and_hide` - (Read-only) Type: `string`. RouterOS `sealed-and-hide`.
* `serial_number` - (Read-only) Type: `string`. RouterOS `serial-number`.
* `sign` - (Read-only) Type: `string`. RouterOS `sign`.
* `sign_via_scep` - (Read-only) Type: `string`. RouterOS `sign-via-scep`.
* `skid` - (Read-only) Type: `string`. RouterOS `skid`.
* `smart_card_key` - (Read-only) Type: `bool`. RouterOS `smart-card-key`.
* `type` - (Read-only) Type: `number`. RouterOS `type`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_certificate.example '*3'

# Named router
terraform import routeros_certificate.example 'home/*3'

# By name
terraform import routeros_certificate.example 'home/my-resource-name'
```
