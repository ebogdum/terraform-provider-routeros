---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_traffic_flow_target"
description: |-
  Manages the RouterOS `/ip/traffic-flow/target` menu.
---

# Resource: routeros_ip_traffic_flow_target

Manages the RouterOS `/ip/traffic-flow/target` menu.

## Example Usage

```terraform
resource "routeros_ip_traffic_flow_target" "target_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # dst_address = "10.99.0.0/24"
  # port = "443"
  # src_address = "10.99.0.0/24"
  # version = "9"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dst_address` - (Optional) Type: `string`. RouterOS `dst-address`.
* `port` - (Optional) Type: `number`. RouterOS `port`.
* `src_address` - (Optional) Type: `string`. RouterOS `src-address`.
* `v9_template_refresh` - (Optional) Type: `string`. RouterOS `v9-template-refresh`.
* `v9_template_timeout` - (Optional) Type: `string`. RouterOS `v9-template-timeout`.
* `version` - (Optional) Type: `string`. RouterOS `version`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `v9` - (Read-only) Type: `string`. RouterOS `v9`.
* `v9_ipfix_template_refresh` - (Read-only) Type: `number`. RouterOS `v9-ipfix-template-refresh`.
* `v9_ipfix_template_timeout` - (Read-only) Type: `number`. RouterOS `v9-ipfix-template-timeout`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_traffic_flow_target.example '*3'

# Named router
terraform import routeros_ip_traffic_flow_target.example 'home/*3'
```
