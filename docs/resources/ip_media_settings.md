---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_media_settings"
description: |-
  Manages the RouterOS `/ip/media/settings` menu.
---

# Resource: routeros_ip_media_settings

Manages the RouterOS `/ip/media/settings` menu.

## Example Usage

```terraform
resource "routeros_ip_media_settings" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # thumbnails = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `thumbnails` - (Optional) Type: `string`. RouterOS `thumbnails`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_media_settings.this 'home'
```
