---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_cloud_back_to_home_user"
description: |-
  Manages the RouterOS `/ip/cloud/back-to-home-user` menu.
---

# Resource: routeros_ip_cloud_back_to_home_user

Manages the RouterOS `/ip/cloud/back-to-home-user` menu.

## Example Usage

```terraform
resource "routeros_ip_cloud_back_to_home_user" "back_to_home_user_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # allow_lan = false
  # expires = "replace-me"
  # name = "tf-example"
  # private_key = "REDACTED"
  # public_key = "REDACTED"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allow_lan` - (Optional) Type: `bool`. RouterOS `allow-lan`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `expires` - (Optional) Type: `string`. RouterOS `expires`.
* `file_access` - (Optional) Type: `string`. RouterOS `file-access`.
* `file_access_path` - (Optional) Type: `string`. RouterOS `file-access-path`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `private_key` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `public_key` - (Optional) Type: `string`. RouterOS `public-key`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `active` - (Read-only) Type: `bool`. RouterOS `active`.
* `client_address` - (Read-only) Type: `string`. RouterOS `client-address`.
* `client_config` - (Read-only) Type: `string`. RouterOS `client-config`.
* `client_qr` - (Read-only) Type: `string`. RouterOS `client-qr`.
* `file_access_mode` - (Read-only) Type: `string`. RouterOS `file-access-mode`.
* `file_access_token` - (Read-only, Sensitive) Type: `string`. RouterOS `file-access-token`.
* `files` - (Read-only) Type: `string`. RouterOS `files`.
* `newe` - (Read-only) Type: `string`. RouterOS `newe`.
* `newfileman` - (Read-only) Type: `string`. RouterOS `newfileman`.
* `notnew` - (Read-only) Type: `string`. RouterOS `notnew`.
* `oldfileman` - (Read-only) Type: `string`. RouterOS `oldfileman`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_cloud_back_to_home_user.example '*3'

# Named router
terraform import routeros_ip_cloud_back_to_home_user.example 'home/*3'

# By name
terraform import routeros_ip_cloud_back_to_home_user.example 'home/my-resource-name'
```
