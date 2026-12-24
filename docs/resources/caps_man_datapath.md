---
subcategory: "System & misc"
page_title: "RouterOS: routeros_caps_man_datapath"
description: |-
  Manages the RouterOS `/caps-man/datapath` menu.
---

# Resource: routeros_caps_man_datapath

Manages the RouterOS `/caps-man/datapath` menu.

## Example Usage

```terraform
resource "routeros_caps_man_datapath" "datapath_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # arp = "replace-me"
  # bridge = "bridge1"
  # l2mtu = "replace-me"
  # mtu = "replace-me"
  # vlan_id = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `arp` - (Optional) Type: `string`. RouterOS `arp`.
* `bridge` - (Optional) Type: `string`. RouterOS `bridge`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `l2mtu` - (Optional) Type: `string`. RouterOS `l2mtu`.
* `mtu` - (Optional) Type: `string`. RouterOS `mtu`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `vlan_id` - (Optional) Type: `string`. RouterOS `vlan-id`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_caps_man_datapath.example '*3'

# Named router
terraform import routeros_caps_man_datapath.example 'home/*3'

# By name
terraform import routeros_caps_man_datapath.example 'home/my-resource-name'
```
