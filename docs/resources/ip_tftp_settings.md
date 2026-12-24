---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_tftp_settings"
description: |-
  Manages the RouterOS `/ip/tftp/settings` menu.
---

# Resource: routeros_ip_tftp_settings

Manages the RouterOS `/ip/tftp/settings` menu.

## Example Usage

```terraform
resource "routeros_ip_tftp_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # max_block_size = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `max_block_size` - (Optional) Type: `string`. RouterOS `max-block-size`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_tftp_settings.this 'home'
```
