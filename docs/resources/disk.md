---
subcategory: "Storage"
page_title: "RouterOS: routeros_disk"
description: |-
  Manages the RouterOS `/disk` menu.
---

# Resource: routeros_disk

Manages the RouterOS `/disk` menu.

Creating a volume usually needs a backing device.

## Example Usage

```terraform
resource "routeros_disk" "disk_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # media_interface = "replace-me"
  # media_sharing = false
  # mount_compress = false
  # mount_filesystem = true
  # mount_point_template = "replace-me"
  # mount_read_only = false
  # parent = "4.294967295e+09"
  # partition_offset = "65536"
  # partition_size = "replace-me"
  # slot = "replace-me"
  # smb_server_encryption = false
  # smb_server_password = "REDACTED"
  # smb_server_user = "replace-me"
  # smb_sharing = false
  # swap = false
  # tmpfs_max_size = "replace-me"
  # type = "6"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `media_interface` - (Optional) Type: `string`. RouterOS `media-interface`.
* `media_sharing` - (Optional) Type: `bool`. RouterOS `media-sharing`.
* `mount_compress` - (Optional) Type: `bool`. Filesystem compression. RouterOS calls this `compress`.
* `mount_filesystem` - (Optional) Type: `bool`. RouterOS `mount-filesystem`.
* `mount_point_template` - (Optional) Type: `string`. Sets the mounting point for the file system. It is possible to set the mount point as the following parameters based on the disk: [slot] (default) - sets the mount point as the slot name. [model] - sets the mount point as the device's model name. [serial] - sets the mount point as the device serial [fw-version] - sets the mount point as the device's firmware version. [fs-label] - sets the mount point as the device's file system label. [fs-uuid] - sets the mount point as the device's UUID [fs] - sets the mount point as the device's file system ros Additionally, it is possible to combine multiple variables to create a single mount point: ros
* `mount_read_only` - (Optional) Type: `bool`. Sets the mounted disk in read only mode when set to yes .
* `parent` - (Optional) Type: `string`. RouterOS `parent`.
* `partition_offset` - (Optional) Type: `string`. RouterOS `partition-offset`.
* `partition_size` - (Optional) Type: `string`. RouterOS `partition-size`.
* `slot` - (Optional) Type: `string`. RouterOS `slot`.
* `smb_server_encryption` - (Optional) Type: `bool`. RouterOS `smb-server-encryption`.
* `smb_server_password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `smb_server_user` - (Optional) Type: `string`. RouterOS `smb-server-user`.
* `smb_sharing` - (Optional) Type: `bool`. RouterOS `smb-sharing`.
* `swap` - (Optional) Type: `bool`. RouterOS `swap`.
* `tmpfs_max_size` - (Optional) Type: `string`. RouterOS `tmpfs-max-size`.
* `type` - (Optional) Type: `string`. RouterOS `type`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `acquired` - (Read-only) Type: `bool`. RouterOS `acquired`.
* `active_time` - (Read-only) Type: `string`. RouterOS `active-time`.
* `available_spare` - (Read-only) Type: `number`. RouterOS `available-spare`.
* `available_spare_threshold` - (Read-only) Type: `number`. RouterOS `available-spare-threshold`.
* `block_device` - (Read-only) Type: `bool`. RouterOS `block-device`.
* `btrfs` - (Read-only) Type: `string`. RouterOS `btrfs`.
* `controller_burst_time` - (Read-only) Type: `string`. RouterOS `controller-burst-time`.
* `critical_temperature` - (Read-only) Type: `number`. RouterOS `critical-temperature`.
* `critical_temperature_time` - (Read-only) Type: `string`. RouterOS `critical-temperature-time`.
* `critical_warning` - (Read-only) Type: `string`. RouterOS `critical-warning`.
* `default_slot` - (Read-only) Type: `string`. RouterOS `default-slot`.
* `discard_bytes` - (Read-only) Type: `string`. RouterOS `discard-bytes`.
* `discard_merges` - (Read-only) Type: `string`. RouterOS `discard-merges`.
* `discard_ops` - (Read-only) Type: `string`. RouterOS `discard-ops`.
* `discard_time` - (Read-only) Type: `string`. RouterOS `discard-time`.
* `eject_drive` - (Read-only) Type: `string`. RouterOS `eject-drive`.
* `empty` - (Read-only) Type: `bool`. RouterOS `empty`.
* `encrypted` - (Read-only) Type: `bool`. RouterOS `encrypted`.
* `flush_ops` - (Read-only) Type: `string`. RouterOS `flush-ops`.
* `flush_time` - (Read-only) Type: `string`. RouterOS `flush-time`.
* `formatting` - (Read-only) Type: `bool`. RouterOS `formatting`.
* `free` - (Read-only) Type: `string`. RouterOS `free`.
* `fs` - (Read-only) Type: `string`. RouterOS `fs`.
* `fw_version` - (Read-only) Type: `string`. RouterOS `fw-version`.
* `guid_partition_table` - (Read-only) Type: `bool`. RouterOS `guid-partition-table`.
* `host_read_bytes` - (Read-only) Type: `string`. RouterOS `host-read-bytes`.
* `host_read_commands` - (Read-only) Type: `string`. RouterOS `host-read-commands`.
* `host_write_bytes` - (Read-only) Type: `string`. RouterOS `host-write-bytes`.
* `host_write_commands` - (Read-only) Type: `string`. RouterOS `host-write-commands`.
* `i_scsi_export` - (Read-only) Type: `bool`. RouterOS `i-scsi-export`.
* `i_scsi_server_iqn` - (Read-only) Type: `string`. RouterOS `i-scsi-server-iqn`.
* `i_scsi_server_port` - (Read-only) Type: `number`. RouterOS `i-scsi-server-port`.
* `in_flight_ops` - (Read-only) Type: `string`. RouterOS `in-flight-ops`.
* `interface` - (Read-only) Type: `string`. RouterOS `interface`.
* `interface_speed` - (Read-only) Type: `string`. RouterOS `interface-speed`.
* `iscsi_sharing` - (Read-only) Type: `string`. RouterOS `iscsi-sharing`.
* `label` - (Read-only) Type: `string`. RouterOS `label`.
* `model` - (Read-only) Type: `string`. RouterOS `model`.
* `mount_point` - (Read-only) Type: `string`. RouterOS `mount-point`.
* `mounted` - (Read-only) Type: `bool`. RouterOS `mounted`.
* `newfileman` - (Read-only) Type: `string`. RouterOS `newfileman`.
* `nfs_sharing` - (Read-only) Type: `bool`. RouterOS `nfs-sharing`.
* `nvme` - (Read-only) Type: `string`. RouterOS `nvme`.
* `nvme_tcp_export` - (Read-only) Type: `bool`. RouterOS `nvme-tcp-export`.
* `nvme_tcp_server_allow_host_name` - (Read-only) Type: `string`. RouterOS `nvme-tcp-server-allow-host-name`.
* `nvme_tcp_server_nqn` - (Read-only) Type: `string`. RouterOS `nvme-tcp-server-nqn`.
* `nvme_tcp_server_password` - (Read-only, Sensitive) Type: `string`. **Sensitive.**
* `nvme_tcp_server_port` - (Read-only) Type: `number`. RouterOS `nvme-tcp-server-port`.
* `nvme_tcp_server_secret` - (Read-only, Sensitive) Type: `string`. **Sensitive.**
* `oldfileman` - (Read-only) Type: `string`. RouterOS `oldfileman`.
* `part` - (Read-only) Type: `string`. RouterOS `part`.
* `partition` - (Read-only) Type: `bool`. RouterOS `partition`.
* `partition_number` - (Read-only) Type: `number`. RouterOS `partition-number`.
* `percentage_used` - (Read-only) Type: `number`. RouterOS `percentage-used`.
* `power_cycles` - (Read-only) Type: `number`. RouterOS `power-cycles`.
* `power_on_time` - (Read-only) Type: `string`. RouterOS `power-on-time`.
* `raid` - (Read-only) Type: `string`. RouterOS `raid`.
* `raid_and_master` - (Read-only) Type: `string`. RouterOS `raid-and-master`.
* `raid_and_type` - (Read-only) Type: `string`. RouterOS `raid-and-type`.
* `raid_master` - (Read-only) Type: `string`. RouterOS `raid-master`.
* `raid_member` - (Read-only) Type: `bool`. RouterOS `raid-member`.
* `raid_member_failed` - (Read-only) Type: `bool`. RouterOS `raid-member-failed`.
* `raid_role` - (Read-only) Type: `string`. RouterOS `raid-role`.
* `raid_scrub` - (Read-only) Type: `string`. RouterOS `raid-scrub`.
* `read_bytes` - (Read-only) Type: `string`. RouterOS `read-bytes`.
* `read_merges` - (Read-only) Type: `string`. RouterOS `read-merges`.
* `read_only` - (Read-only) Type: `bool`. RouterOS `read-only`.
* `read_ops` - (Read-only) Type: `string`. RouterOS `read-ops`.
* `read_ops_per_second` - (Read-only) Type: `string`. RouterOS `read-ops-per-second`.
* `read_rate` - (Read-only) Type: `string`. RouterOS `read-rate`.
* `read_time` - (Read-only) Type: `string`. RouterOS `read-time`.
* `reset_counters` - (Read-only) Type: `string`. RouterOS `reset-counters`.
* `rose` - (Read-only) Type: `string`. RouterOS `rose`.
* `scan` - (Read-only) Type: `string`. RouterOS `scan`.
* `self_encrypted_and_locked` - (Read-only) Type: `bool`. RouterOS `self-encrypted-and-locked`.
* `self_encryption_enabled` - (Read-only) Type: `bool`. RouterOS `self-encryption-enabled`.
* `self_encryption_password` - (Read-only, Sensitive) Type: `string`. **Sensitive.**
* `self_encryption_supported` - (Read-only) Type: `bool`. RouterOS `self-encryption-supported`.
* `serial` - (Read-only) Type: `string`. RouterOS `serial`.
* `size` - (Read-only) Type: `string`. RouterOS `size`.
* `state` - (Read-only) Type: `string`. RouterOS `state`.
* `swap_enabled` - (Read-only) Type: `bool`. RouterOS `swap-enabled`.
* `temperature` - (Read-only) Type: `number`. RouterOS `temperature`.
* `temperatures` - (Read-only) Type: `string`. RouterOS `temperatures`.
* `tmpfs` - (Read-only) Type: `string`. RouterOS `tmpfs`.
* `trim` - (Read-only) Type: `string`. RouterOS `trim`.
* `unrecovered_integrity_errors` - (Read-only) Type: `number`. RouterOS `unrecovered-integrity-errors`.
* `unsafe_shutdown` - (Read-only) Type: `number`. RouterOS `unsafe-shutdown`.
* `use` - (Read-only) Type: `number`. RouterOS `use`.
* `uuid` - (Read-only) Type: `string`. RouterOS `uuid`.
* `wait_time` - (Read-only) Type: `string`. RouterOS `wait-time`.
* `warning_temperature` - (Read-only) Type: `number`. RouterOS `warning-temperature`.
* `warning_temperature_time` - (Read-only) Type: `string`. RouterOS `warning-temperature-time`.
* `write_bytes` - (Read-only) Type: `string`. RouterOS `write-bytes`.
* `write_merges` - (Read-only) Type: `string`. RouterOS `write-merges`.
* `write_ops` - (Read-only) Type: `string`. RouterOS `write-ops`.
* `write_ops_per_second` - (Read-only) Type: `string`. RouterOS `write-ops-per-second`.
* `write_rate` - (Read-only) Type: `string`. RouterOS `write-rate`.
* `write_time` - (Read-only) Type: `string`. RouterOS `write-time`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_disk.example '*3'

# Named router
terraform import routeros_disk.example 'home/*3'
```
