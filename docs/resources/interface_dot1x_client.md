---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_dot1x_client"
description: |-
  Manages the RouterOS `/interface/dot1x/client` menu.
---

# Resource: routeros_interface_dot1x_client

Manages the RouterOS `/interface/dot1x/client` menu.

Set the interface it attaches to.

## Example Usage

```terraform
resource "routeros_interface_dot1x_client" "client_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # anon_identity = "replace-me"
  # certificate = "replace-me"
  # eap_methods = "replace-me"
  # identity = "replace-me"
  # interface = "ether1"
  # password = "REDACTED"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `anon_identity` - (Optional) Type: `string`. RouterOS `anon-identity`.
* `certificate` - (Optional) Type: `string`. RouterOS `certificate`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `eap_methods` - (Optional) Type: `string`. RouterOS `eap-methods`.
* `identity` - (Optional) Type: `string`. RouterOS `identity`.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `password` - (Optional, Sensitive) Type: `string`. **Sensitive.**

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_dot1x_client.example '*3'

# Named router
terraform import routeros_interface_dot1x_client.example 'home/*3'
```
