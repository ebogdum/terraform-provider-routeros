---
subcategory: "DHCP"
page_title: "RouterOS: routeros_ip_dhcp_client_option"
description: |-
  Manages the RouterOS `/ip/dhcp-client/option` menu.
---

# Resource: routeros_ip_dhcp_client_option

Manages the RouterOS `/ip/dhcp-client/option` menu.

## Example Usage

```terraform
resource "routeros_ip_dhcp_client_option" "option_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # code = 0
  # name = "tf-example"
  # value = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `code` - (Optional) Type: `string`. RouterOS `code`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `value` - (Optional) Type: `string`. RouterOS `value`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `raw_value` - (Read-only) Type: `string`. RouterOS `raw-value`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dhcp_client_option.example '*3'

# Named router
terraform import routeros_ip_dhcp_client_option.example 'home/*3'

# By name
terraform import routeros_ip_dhcp_client_option.example 'home/my-resource-name'
```
