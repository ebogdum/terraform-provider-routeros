---
subcategory: "System"
page_title: "RouterOS: routeros_system_identity"
description: |-
  Manages the RouterOS `/system/identity` menu.
---

# Resource: routeros_system_identity

Manages the RouterOS `/system/identity` menu.

## Example Usage

```terraform
resource "routeros_system_identity" "identity_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # name = "tf-example"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `name` - (Optional) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_system_identity.this 'home'
```
