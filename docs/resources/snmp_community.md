---
subcategory: "SNMP"
page_title: "RouterOS: routeros_snmp_community"
description: |-
  Manages the RouterOS `/snmp/community` menu.
---

# Resource: routeros_snmp_community

Manages the RouterOS `/snmp/community` menu.

## Example Usage

```terraform
resource "routeros_snmp_community" "community_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # addresses = "10.99.0.0/24"
  # authentication_password = "REDACTED"
  # authentication_protocol = "md5"
  # encryption_password = "REDACTED"
  # encryption_protocol = "des"
  # read_access = true
  # security = "none"
  # write_access = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `addresses` - (Optional) Type: `string`. RouterOS `addresses`.
* `authentication_password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `authentication_protocol` - (Optional) Type: `string`. RouterOS `authentication-protocol`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `encryption_password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `encryption_protocol` - (Optional) Type: `string`. RouterOS `encryption-protocol`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `read_access` - (Optional) Type: `bool`. RouterOS `read-access`.
* `security` - (Optional) Type: `string`. RouterOS `security`.
* `write_access` - (Optional) Type: `bool`. RouterOS `write-access`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_snmp_community.example '*3'

# Named router
terraform import routeros_snmp_community.example 'home/*3'

# By name
terraform import routeros_snmp_community.example 'home/my-resource-name'
```
