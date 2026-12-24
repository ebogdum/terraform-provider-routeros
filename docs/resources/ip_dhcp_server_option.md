---
subcategory: "DHCP"
page_title: "RouterOS: routeros_ip_dhcp_server_option"
description: |-
  Manages the RouterOS `/ip/dhcp-server/option` menu.
---

# Resource: routeros_ip_dhcp_server_option

Manages the RouterOS `/ip/dhcp-server/option` menu.

## Example Usage

```terraform
resource "routeros_ip_dhcp_server_option" "option_example" {
  # router = "my-router"  # which router to target; omit for the default
  code = 60
  name = "tf-example"
  value = "'tf-acc'"

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # force = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `code` - (Required) Type: `number`. RouterOS `code`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `force` - (Optional) Type: `bool`. RouterOS `force`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `value` - (Required) Type: `string`. RouterOS `value`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `raw_value` - (Read-only) Type: `string`. RouterOS `raw-value`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dhcp_server_option.example '*3'

# Named router
terraform import routeros_ip_dhcp_server_option.example 'home/*3'

# By name
terraform import routeros_ip_dhcp_server_option.example 'home/my-resource-name'
```
