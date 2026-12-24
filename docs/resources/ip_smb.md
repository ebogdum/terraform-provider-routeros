---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_smb"
description: |-
  Manages the RouterOS `/ip/smb` menu.
---

# Resource: routeros_ip_smb

Manages the RouterOS `/ip/smb` menu.

Needs the SMB package.

## Example Usage

```terraform
resource "routeros_ip_smb" "smb_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # domain = "example.local"
  # enabled = "replace-me"
  # interfaces = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Set comment for the server
* `domain` - (Optional) Type: `string`. Name of Windows Workgroup
* `enabled` - (Optional) Type: `string`. The default value is 'auto.' This means that the SMB server will automatically be enabled when the first non-disabled SMB share is configured under '/ip smb share'
* `interfaces` - (Optional) Type: `string`. RouterOS `interfaces`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `interface` - (Read-only) Type: `string`. List of interfaces on which SMB service will be running. all - SMB will be available on all interfaces.
* `status` - (Read-only) Type: `string`. RouterOS `status`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_smb.this 'home'
```
