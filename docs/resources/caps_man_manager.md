---
subcategory: "System & misc"
page_title: "RouterOS: routeros_caps_man_manager"
description: |-
  Manages the RouterOS `/caps-man/manager` menu.
---

# Resource: routeros_caps_man_manager

Manages the RouterOS `/caps-man/manager` menu.

## Example Usage

```terraform
resource "routeros_caps_man_manager" "manager_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # ca_certificate = "replace-me"
  # certificate = "replace-me"
  # enabled = false
  # package_path = "replace-me"
  # require_peer_certificate = false
  # upgrade_policy = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `ca_certificate` - (Optional) Type: `string`. RouterOS `ca-certificate`.
* `certificate` - (Optional) Type: `string`. RouterOS `certificate`.
* `enabled` - (Optional) Type: `bool`. RouterOS `enabled`.
* `package_path` - (Optional) Type: `string`. RouterOS `package-path`.
* `require_peer_certificate` - (Optional) Type: `bool`. RouterOS `require-peer-certificate`.
* `upgrade_policy` - (Optional) Type: `string`. RouterOS `upgrade-policy`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_caps_man_manager.this 'home'
```
