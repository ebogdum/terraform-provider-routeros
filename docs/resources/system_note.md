---
subcategory: "System"
page_title: "RouterOS: routeros_system_note"
description: |-
  Manages the RouterOS `/system/note` menu.
---

# Resource: routeros_system_note

Manages the RouterOS `/system/note` menu.

## Example Usage

```terraform
resource "routeros_system_note" "note_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # note = "replace-me"
  # show_at_cli_login = false
  # show_at_login = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `note` - (Optional) Type: `string`. RouterOS `note`.
* `show_at_cli_login` - (Optional) Type: `bool`. RouterOS `show-at-cli-login`.
* `show_at_login` - (Optional) Type: `bool`. RouterOS `show-at-login`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_system_note.this 'home'
```
