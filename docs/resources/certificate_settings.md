---
subcategory: "Certificates"
page_title: "RouterOS: routeros_certificate_settings"
description: |-
  Manages the RouterOS `/certificate/settings` menu.
---

# Resource: routeros_certificate_settings

Manages the RouterOS `/certificate/settings` menu.

## Example Usage

```terraform
resource "routeros_certificate_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # builtin_trust_store = "replace-me"
  # crl_download = false
  # crl_store = "replace-me"
  # crl_use = false
  # current_defaults = []
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `builtin_trust_store` - (Optional) Type: `string`. RouterOS `builtin-trust-store`.
* `crl_download` - (Optional) Type: `bool`. RouterOS `crl-download`.
* `crl_store` - (Optional) Type: `string`. RouterOS `crl-store`.
* `crl_use` - (Optional) Type: `bool`. RouterOS `crl-use`.
* `current_defaults` - (Optional) Type: `list`. RouterOS `current-defaults`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_certificate_settings.this 'home'
```
