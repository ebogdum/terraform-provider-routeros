---
subcategory: "Bridge"
page_title: "RouterOS: routeros_interface_bridge_host"
description: |-
  Manages the RouterOS `/interface/bridge/host` menu.
---

# Resource: routeros_interface_bridge_host

Manages the RouterOS `/interface/bridge/host` menu.

## Example Usage

```terraform
resource "routeros_interface_bridge_host" "host_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # bridge = "bridge1"
  # interface = "ether1"
  # mac_address = "10.99.0.0/24"
  # vid = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `bridge` - (Optional) Type: `string`. RouterOS `bridge`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `vid` - (Optional) Type: `string`. RouterOS `vid`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `aged` - (Read-only) Type: `bool`. RouterOS `aged`.
* `aged_on_peer` - (Read-only) Type: `bool`. RouterOS `aged-on-peer`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `external_fdb` - (Read-only) Type: `bool`. RouterOS `external-fdb`.
* `local` - (Read-only) Type: `bool`. RouterOS `local`.
* `on_interface` - (Read-only) Type: `string`. RouterOS `on-interface`.
* `remote_ip` - (Read-only) Type: `string`. RouterOS `remote-ip`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_bridge_host.example '*3'

# Named router
terraform import routeros_interface_bridge_host.example 'home/*3'
```
