---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user_ssh_keys"
description: |-
  Manages the RouterOS `/user/ssh-keys` menu.
---

# Resource: routeros_user_ssh_keys

Manages the RouterOS `/user/ssh-keys` menu.

Set `user` to the owner of the key and `key` to the public key.

## Example Usage

```terraform
resource "routeros_user_ssh_keys" "ssh_keys_example" {
  # router = "my-router"  # which router to target; omit for the default
  user = "admin"
  key  = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAABAgMEBQYHCAkKCwwNDg8QERITFBUWFxgZGhscHR4f admin@laptop"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment. RouterOS cannot change it later, so a new comment replaces the resource.
* `key` - (Optional, Sensitive) Type: `string`. Public key in OpenSSH form (`ssh-ed25519 AAAA... comment`). Required to create the resource. RouterOS never returns it. A changed key replaces the resource.
* `user` - (Required) Type: `string`. User who signs in with this key.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `bits` - (Read-only) Type: `number`. RouterOS `bits`.
* `disabled` - (Read-only) Type: `bool`. Whether the entry is disabled.
* `fingerprint` - (Read-only) Type: `string`. RouterOS `fingerprint`.
* `import_ssh_key` - (Read-only) Type: `string`. RouterOS `import-ssh-key`.
* `info` - (Read-only) Type: `string`. RouterOS `info`.
* `key_type` - (Read-only) Type: `string`. RouterOS `key-type`.
* `newk` - (Read-only) Type: `string`. RouterOS `newk`.
* `oldk` - (Read-only) Type: `string`. RouterOS `oldk`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_user_ssh_keys.example '*3'

# Named router
terraform import routeros_user_ssh_keys.example 'home/*3'

# Import only if the row belongs to this user and holds this key
terraform import routeros_user_ssh_keys.example '{"id":"*3","user":"admin","public_key":"ssh-ed25519 AAAA..."}'
```

The JSON form needs `id` and at least one of `user` and `public_key`. If one of them does not match, nothing is imported.
