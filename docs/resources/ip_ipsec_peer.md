---
subcategory: "IPsec"
page_title: "RouterOS: routeros_ip_ipsec_peer"
description: |-
  Manages the RouterOS `/ip/ipsec/peer` menu.
---

# Resource: routeros_ip_ipsec_peer

Manages the RouterOS `/ip/ipsec/peer` menu.

## Example Usage

```terraform
resource "routeros_ip_ipsec_peer" "peer_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "replace-me"
  # exchange_mode = "aggressive"
  # local_address = "10.99.0.1"
  # name = "tf-example"
  # passive = false
  # port = "443"
  # profile = "replace-me"
  # send_initial_contact = true
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `exchange_mode` - (Optional) Type: `string`. RouterOS `exchange-mode`.
* `local_address` - (Optional) Type: `string`. RouterOS `local-address`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `passive` - (Optional) Type: `bool`. RouterOS `passive`.
* `port` - (Optional) Type: `number`. RouterOS `port`.
* `ppk_secret` - (Optional, Sensitive) Type: `string`. RouterOS `ppk-secret`. **Sensitive.**
* `profile` - (Optional) Type: `string`. RouterOS `profile`.
* `send_initial_contact` - (Optional) Type: `bool`. RouterOS `send-initial-contact`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `responder` - (Read-only) Type: `bool`. RouterOS `responder`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_ipsec_peer.example '*3'

# Named router
terraform import routeros_ip_ipsec_peer.example 'home/*3'

# By name
terraform import routeros_ip_ipsec_peer.example 'home/my-resource-name'
```
