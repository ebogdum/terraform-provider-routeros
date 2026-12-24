---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_detect_internet"
description: |-
  Manages the RouterOS `/interface/detect-internet` menu.
---

# Resource: routeros_interface_detect_internet

Manages the RouterOS `/interface/detect-internet` menu.

## Example Usage

```terraform
resource "routeros_interface_detect_internet" "detect_internet_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # detect_interface_list = "replace-me"
  # internet_interface_list = "replace-me"
  # lan_interface_list = "replace-me"
  # request_interval = "1h"
  # wan_interface_list = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `detect_interface_list` - (Optional) Type: `string`. RouterOS `detect-interface-list`.
* `internet_interface_list` - (Optional) Type: `string`. RouterOS `internet-interface-list`.
* `lan_interface_list` - (Optional) Type: `string`. RouterOS `lan-interface-list`.
* `request_interval` - (Optional) Type: `string`. RouterOS `request-interval`.
* `wan_interface_list` - (Optional) Type: `string`. RouterOS `wan-interface-list`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_interface_detect_internet.this 'home'
```
