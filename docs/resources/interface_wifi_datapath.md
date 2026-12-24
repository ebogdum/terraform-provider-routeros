---
subcategory: "Wireless"
page_title: "RouterOS: routeros_interface_wifi_datapath"
description: |-
  Manages the RouterOS `/interface/wifi/datapath` menu.
---

# Resource: routeros_interface_wifi_datapath

Manages the RouterOS `/interface/wifi/datapath` menu.

## Example Usage

```terraform
resource "routeros_interface_wifi_datapath" "datapath_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # bridge = "bridge1"
  # bridge_cost = "replace-me"
  # bridge_horizon = "replace-me"
  # client_isolation = "replace-me"
  # interface_list = "replace-me"
  # traffic_processing = "replace-me"
  # vlan_id = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `bridge` - (Optional) Type: `string`. RouterOS `bridge`.
* `bridge_cost` - (Optional) Type: `string`. RouterOS `bridge-cost`.
* `bridge_horizon` - (Optional) Type: `string`. RouterOS `bridge-horizon`.
* `client_isolation` - (Optional) Type: `string`. RouterOS `client-isolation`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface_list` - (Optional) Type: `string`. RouterOS `interface-list`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `traffic_processing` - (Optional) Type: `string`. RouterOS `traffic-processing`.
* `vlan_id` - (Optional) Type: `string`. RouterOS `vlan-id`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `open_flow_switch` - (Read-only) Type: `string`. RouterOS `open-flow-switch`.
* `openflow` - (Read-only) Type: `string`. RouterOS `openflow`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_wifi_datapath.example '*3'

# Named router
terraform import routeros_interface_wifi_datapath.example 'home/*3'

# By name
terraform import routeros_interface_wifi_datapath.example 'home/my-resource-name'
```
