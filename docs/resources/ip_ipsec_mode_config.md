---
subcategory: "IPsec"
page_title: "RouterOS: routeros_ip_ipsec_mode_config"
description: |-
  Manages the RouterOS `/ip/ipsec/mode-config` menu.
---

# Resource: routeros_ip_ipsec_mode_config

Manages the RouterOS `/ip/ipsec/mode-config` menu.

## Example Usage

```terraform
resource "routeros_ip_ipsec_mode_config" "mode_config_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  # Optional attributes (uncomment as needed):
  # address = "10.99.0.1"
  # address_pool = "4.294967295e+09"
  # address_prefix_length = 24
  # connection_mark = "replace-me"
  # responder = false
  # split_dns = "replace-me"
  # split_include = "replace-me"
  # src_address_list = "my-list"
  # static_dns = "replace-me"
  # system_dns = false
  # use_responder_dns = "exclusively"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `address_pool` - (Optional) Type: `string`. RouterOS `address-pool`.
* `address_prefix_length` - (Optional) Type: `number`. RouterOS `address-prefix-length`.
* `connection_mark` - (Optional) Type: `string`. RouterOS `connection-mark`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `responder` - (Optional) Type: `bool`. RouterOS `responder`.
* `split_dns` - (Optional) Type: `string`. RouterOS `split-dns`.
* `split_include` - (Optional) Type: `string`. RouterOS `split-include`.
* `src_address_list` - (Optional) Type: `string`. RouterOS `src-address-list`.
* `static_dns` - (Optional) Type: `string`. RouterOS `static-dns`.
* `system_dns` - (Optional) Type: `bool`. RouterOS `system-dns`.
* `use_responder_dns` - (Optional) Type: `string`. RouterOS `use-responder-dns`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `nonresp` - (Read-only) Type: `string`. RouterOS `nonresp`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `responder`); RouterOS rejects it. Read-only and ignored on write - use `responder`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `responder`); RouterOS rejects it. Read-only and ignored on write - use `responder`.
* `pool` - (Read-only) Type: `string`. RouterOS `pool`.
* `resp` - (Read-only) Type: `string`. RouterOS `resp`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `responder`); RouterOS rejects it. Read-only and ignored on write - use `responder`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `responder`); RouterOS rejects it. Read-only and ignored on write - use `responder`.
* `sdns` - (Read-only) Type: `string`. RouterOS `sdns`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_ipsec_mode_config.example '*3'

# Named router
terraform import routeros_ip_ipsec_mode_config.example 'home/*3'

# By name
terraform import routeros_ip_ipsec_mode_config.example 'home/my-resource-name'
```
