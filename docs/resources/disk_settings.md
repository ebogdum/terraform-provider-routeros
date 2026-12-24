---
subcategory: "Storage"
page_title: "RouterOS: routeros_disk_settings"
description: |-
  Manages the RouterOS `/disk/settings` menu.
---

# Resource: routeros_disk_settings

Manages the RouterOS `/disk/settings` menu.

## Example Usage

```terraform
resource "routeros_disk_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # auto_media_interface = "replace-me"
  # auto_media_sharing = false
  # auto_smb_sharing = false
  # auto_smb_user = "replace-me"
  # default_mount_point_template = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `auto_media_interface` - (Optional) Type: `string`. RouterOS `auto-media-interface`.
* `auto_media_sharing` - (Optional) Type: `bool`. RouterOS `auto-media-sharing`.
* `auto_smb_sharing` - (Optional) Type: `bool`. RouterOS `auto-smb-sharing`.
* `auto_smb_user` - (Optional) Type: `string`. RouterOS `auto-smb-user`.
* `default_mount_point_template` - (Optional) Type: `string`. RouterOS `default-mount-point-template`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_disk_settings.this 'home'
```
