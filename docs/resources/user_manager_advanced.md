---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user_manager_advanced"
description: |-
  Manages the RouterOS `/user-manager/advanced` menu.
---

# Resource: routeros_user_manager_advanced

Manages the RouterOS `/user-manager/advanced` menu.

## Example Usage

```terraform
resource "routeros_user_manager_advanced" "advanced_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # paypal_allow = "replace-me"
  # paypal_currency = "replace-me"
  # paypal_password = "REDACTED"
  # paypal_signature = "replace-me"
  # paypal_use_sandbox = "replace-me"
  # paypal_user = "replace-me"
  # web_private_password = "REDACTED"
  # web_private_username = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `paypal_allow` - (Optional) Type: `string`. RouterOS `paypal-allow`.
* `paypal_currency` - (Optional) Type: `string`. RouterOS `paypal-currency`.
* `paypal_password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `paypal_signature` - (Optional) Type: `string`. RouterOS `paypal-signature`.
* `paypal_use_sandbox` - (Optional) Type: `string`. RouterOS `paypal-use-sandbox`.
* `paypal_user` - (Optional) Type: `string`. RouterOS `paypal-user`.
* `web_private_password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `web_private_username` - (Optional) Type: `string`. RouterOS `web-private-username`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_user_manager_advanced.this 'home'
```
