---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_romon"
description: |-
  Manages the RouterOS `/tool/romon` menu.
---

# Resource: routeros_tool_romon

Manages the RouterOS `/tool/romon` menu.

## Example Usage

```terraform
resource "routeros_tool_romon" "romon_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # enabled = false
  # secrets = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `enabled` - (Optional) Type: `bool`. RouterOS `enabled`.
* `secrets` - (Optional, Sensitive) Type: `string`. **Sensitive.**

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_tool_romon.this 'home'
```
