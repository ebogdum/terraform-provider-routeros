---
subcategory: "MPLS"
page_title: "RouterOS: routeros_mpls_settings"
description: |-
  Manages the RouterOS `/mpls/settings` menu.
---

# Resource: routeros_mpls_settings

Manages the RouterOS `/mpls/settings` menu.

## Example Usage

```terraform
resource "routeros_mpls_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # allow_fast_path = false
  # dynamic_label_range = "replace-me"
  # propagate_ttl = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allow_fast_path` - (Optional) Type: `bool`. RouterOS `allow-fast-path`.
* `dynamic_label_range` - (Optional) Type: `string`. RouterOS `dynamic-label-range`.
* `propagate_ttl` - (Optional) Type: `bool`. RouterOS `propagate-ttl`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `mpls_fast_path_bytes` - (Read-only) Type: `number`. RouterOS `mpls-fast-path-bytes`.
* `mpls_fast_path_packets` - (Read-only) Type: `number`. RouterOS `mpls-fast-path-packets`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_mpls_settings.this 'home'
```
