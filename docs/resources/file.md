---
subcategory: "Files"
page_title: "RouterOS: routeros_file"
description: |-
  Manages the RouterOS `/file` menu.
---

# Resource: routeros_file

Manages the RouterOS `/file` menu.

## Example Usage

```terraform
resource "routeros_file" "file_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # contents = "replace-me"
  # name = "tf-example"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `contents` - (Optional) Type: `string`. RouterOS `contents`.
* `name` - (Optional) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `backup` - (Read-only) Type: `string`. RouterOS `backup`.
* `basename` - (Read-only) Type: `string`. RouterOS `basename`.
* `container` - (Read-only) Type: `number`. RouterOS `container`.
* `directory` - (Read-only) Type: `string`. RouterOS `directory`.
* `family` - (Read-only) Type: `number`. RouterOS `family`.
* `file_name` - (Read-only) Type: `string`. RouterOS `file-name`.
* `file_share_url` - (Read-only) Type: `string`. RouterOS `file-share-url`.
* `hasvpn` - (Read-only) Type: `string`. RouterOS `hasvpn`.
* `invalid` - (Read-only) Type: `string`. RouterOS `invalid`.
* `invalidfile` - (Read-only) Type: `string`. RouterOS `invalidfile`.
* `last_modified` - (Read-only) Type: `string`. RouterOS `last-modified`.
* `nondir` - (Read-only) Type: `string`. RouterOS `nondir`.
* `restore` - (Read-only) Type: `string`. RouterOS `restore`.
* `share` - (Read-only) Type: `string`. RouterOS `share`.
* `shared` - (Read-only) Type: `bool`. RouterOS `shared`.
* `size` - (Read-only) Type: `string`. RouterOS `size`.
* `type` - (Read-only) Type: `string`. RouterOS `type`.
* `unshare` - (Read-only) Type: `string`. RouterOS `unshare`.
* `valid` - (Read-only) Type: `string`. RouterOS `valid`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_file.example '*3'

# Named router
terraform import routeros_file.example 'home/*3'

# By name
terraform import routeros_file.example 'home/my-resource-name'
```
