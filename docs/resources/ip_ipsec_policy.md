---
subcategory: "IPsec"
page_title: "RouterOS: routeros_ip_ipsec_policy"
description: |-
  Manages the RouterOS `/ip/ipsec/policy` menu.
---

# Resource: routeros_ip_ipsec_policy

Manages the RouterOS `/ip/ipsec/policy` menu.

## Example Usage

```terraform
resource "routeros_ip_ipsec_policy" "policy_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # action = "encrypt"
  # dst_address = "10.99.0.0/24"
  # dst_port = "443"
  # group = "replace-me"
  # ipsec_protocols = "esp"
  # level = "unique"
  # peer = "replace-me"
  # proposal = "replace-me"
  # protocol = "icmp"
  # src_address = "10.99.0.0/24"
  # src_port = "443"
  # template = false
  # tunnel = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `action` - (Optional) Type: `string`. RouterOS `action`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dst_address` - (Optional) Type: `string`. RouterOS `dst-address`.
* `dst_port` - (Optional) Type: `number`. RouterOS `dst-port`.
* `group` - (Optional) Type: `string`. RouterOS `group`.
* `ipsec_protocols` - (Optional) Type: `string`. RouterOS `ipsec-protocols`.
* `level` - (Optional) Type: `string`. RouterOS `level`.
* `peer` - (Optional) Type: `string`. RouterOS `peer`.
* `proposal` - (Optional) Type: `string`. RouterOS `proposal`.
* `protocol` - (Optional) Type: `string`. RouterOS `protocol`.
* `src_address` - (Optional) Type: `string`. RouterOS `src-address`.
* `src_port` - (Optional) Type: `number`. RouterOS `src-port`.
* `template` - (Optional) Type: `bool`. RouterOS `template`.
* `tunnel` - (Optional) Type: `bool`. RouterOS `tunnel`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `active` - (Read-only) Type: `bool`. RouterOS `active`.
* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `nopeer` - (Read-only) Type: `string`. RouterOS `nopeer`.
* `notemplate` - (Read-only) Type: `string`. RouterOS `notemplate`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `template`); RouterOS rejects it. Read-only and ignored on write - use `template`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `template`); RouterOS rejects it. Read-only and ignored on write - use `template`.
* `ph2_count` - (Read-only) Type: `number`. RouterOS `ph2-count`.
* `ph2_state` - (Read-only) Type: `string`. RouterOS `ph2-state`.
* `sa_dst_address` - (Read-only) Type: `string`. RouterOS `sa-dst-address`.
* `sa_src_address` - (Read-only) Type: `string`. RouterOS `sa-src-address`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_ipsec_policy.example '*3'

# Named router
terraform import routeros_ip_ipsec_policy.example 'home/*3'
```
