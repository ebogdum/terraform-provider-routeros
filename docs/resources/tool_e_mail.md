---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_e_mail"
description: |-
  Manages the RouterOS `/tool/e-mail` menu.
---

# Resource: routeros_tool_e_mail

Manages the RouterOS `/tool/e-mail` menu.

## Example Usage

```terraform
resource "routeros_tool_e_mail" "e_mail_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # certificate_verification = "yes-without-crl"
  # from = "replace-me"
  # password = "REDACTED"
  # port = "443"
  # server = "replace-me"
  # tls = "starttls"
  # user = "myuser"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `certificate_verification` - (Optional) Type: `string`. How the SMTP server's certificate is checked: `no`, `yes`, or `yes-without-crl` (verify the chain but skip the CRL check).
* `from` - (Optional) Type: `string`. RouterOS `from`.
* `password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `port` - (Optional) Type: `number`. RouterOS `port`.
* `server` - (Optional) Type: `string`. RouterOS `server`.
* `tls` - (Optional) Type: `string`. Transport security: `no`, `starttls` (upgrade a plain connection via STARTTLS), or `yes` (implicit TLS).
* `user` - (Optional) Type: `string`. RouterOS `user`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_tool_e_mail.this 'home'
```
