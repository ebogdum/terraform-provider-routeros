---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user_manager"
description: |-
  Manages the RouterOS `/user-manager` menu.
---

# Resource: routeros_user_manager

Manages the RouterOS `/user-manager` menu.

## Example Usage

```terraform
resource "routeros_user_manager" "user_manager_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # accounting_port = "443"
  # authentication_port = "443"
  # certificate = "replace-me"
  # enabled = "replace-me"
  # radsec_certificate = "replace-me"
  # require_message_auth = "replace-me"
  # use_profiles = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `accounting_port` - (Optional) Type: `string`. RouterOS `accounting-port`.
* `authentication_port` - (Optional) Type: `string`. RouterOS `authentication-port`.
* `certificate` - (Optional) Type: `string`. RouterOS `certificate`.
* `enabled` - (Optional) Type: `string`. RouterOS `enabled`.
* `radsec_certificate` - (Optional) Type: `string`. RouterOS `radsec-certificate`.
* `require_message_auth` - (Optional) Type: `string`. RouterOS `require-message-auth`.
* `use_profiles` - (Optional) Type: `string`. RouterOS `use-profiles`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_user_manager.this 'home'
```
