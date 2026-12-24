package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ebogdum/terraform-provider-routeros/internal/client"
	"github.com/ebogdum/terraform-provider-routeros/internal/schemautil"
)

var (
	_ resource.Resource                = &DiskResource{}
	_ resource.ResourceWithImportState = &DiskResource{}
)

type DiskResource struct {
	reg *client.Registry
}

type DiskModel struct {
	ID                         types.String  `tfsdk:"id"`
	Acquired                   types.Bool    `tfsdk:"acquired"`
	ActiveTime                 types.String  `tfsdk:"active_time"`
	AvailableSpare             types.Int64   `tfsdk:"available_spare"`
	AvailableSpareThreshold    types.Int64   `tfsdk:"available_spare_threshold"`
	BlockDevice                types.Bool    `tfsdk:"block_device"`
	Btrfs                      types.String  `tfsdk:"btrfs"`
	Comment                    types.String  `tfsdk:"comment"`
	ControllerBurstTime        durationValue `tfsdk:"controller_burst_time"`
	CriticalTemperature        types.Int64   `tfsdk:"critical_temperature"`
	CriticalTemperatureTime    durationValue `tfsdk:"critical_temperature_time"`
	CriticalWarning            types.String  `tfsdk:"critical_warning"`
	DefaultSlot                types.String  `tfsdk:"default_slot"`
	Disabled                   types.Bool    `tfsdk:"disabled"`
	DiscardBytes               types.String  `tfsdk:"discard_bytes"`
	DiscardMerges              types.String  `tfsdk:"discard_merges"`
	DiscardOps                 types.String  `tfsdk:"discard_ops"`
	DiscardTime                types.String  `tfsdk:"discard_time"`
	EjectDrive                 types.String  `tfsdk:"eject_drive"`
	Empty                      types.Bool    `tfsdk:"empty"`
	Encrypted                  types.Bool    `tfsdk:"encrypted"`
	FlushOps                   types.String  `tfsdk:"flush_ops"`
	FlushTime                  types.String  `tfsdk:"flush_time"`
	Formatting                 types.Bool    `tfsdk:"formatting"`
	Free                       types.String  `tfsdk:"free"`
	Fs                         types.String  `tfsdk:"fs"`
	FwVersion                  types.String  `tfsdk:"fw_version"`
	GuidPartitionTable         types.Bool    `tfsdk:"guid_partition_table"`
	HostReadBytes              types.String  `tfsdk:"host_read_bytes"`
	HostReadCommands           types.String  `tfsdk:"host_read_commands"`
	HostWriteBytes             types.String  `tfsdk:"host_write_bytes"`
	HostWriteCommands          types.String  `tfsdk:"host_write_commands"`
	IScsiExport                types.Bool    `tfsdk:"i_scsi_export"`
	IScsiServerIqn             types.String  `tfsdk:"i_scsi_server_iqn"`
	IScsiServerPort            types.Int64   `tfsdk:"i_scsi_server_port"`
	InFlightOps                types.String  `tfsdk:"in_flight_ops"`
	Interface                  types.String  `tfsdk:"interface"`
	InterfaceSpeed             types.String  `tfsdk:"interface_speed"`
	IscsiSharing               types.String  `tfsdk:"iscsi_sharing"`
	Label                      types.String  `tfsdk:"label"`
	MediaInterface             types.String  `tfsdk:"media_interface"`
	MediaSharing               types.Bool    `tfsdk:"media_sharing"`
	Model                      types.String  `tfsdk:"model"`
	MountCompress              types.Bool    `tfsdk:"mount_compress"`
	MountFilesystem            types.Bool    `tfsdk:"mount_filesystem"`
	MountPoint                 types.String  `tfsdk:"mount_point"`
	MountPointTemplate         types.String  `tfsdk:"mount_point_template"`
	MountReadOnly              types.Bool    `tfsdk:"mount_read_only"`
	Mounted                    types.Bool    `tfsdk:"mounted"`
	Newfileman                 types.String  `tfsdk:"newfileman"`
	NfsSharing                 types.Bool    `tfsdk:"nfs_sharing"`
	Nvme                       types.String  `tfsdk:"nvme"`
	NvmeTCPExport              types.Bool    `tfsdk:"nvme_tcp_export"`
	NvmeTCPServerAllowHostName types.String  `tfsdk:"nvme_tcp_server_allow_host_name"`
	NvmeTCPServerNqn           types.String  `tfsdk:"nvme_tcp_server_nqn"`
	NvmeTCPServerPassword      types.String  `tfsdk:"nvme_tcp_server_password"`
	NvmeTCPServerPort          types.Int64   `tfsdk:"nvme_tcp_server_port"`
	NvmeTCPServerSecret        types.String  `tfsdk:"nvme_tcp_server_secret"`
	Oldfileman                 types.String  `tfsdk:"oldfileman"`
	Parent                     types.String  `tfsdk:"parent"`
	Part                       types.String  `tfsdk:"part"`
	Partition                  types.Bool    `tfsdk:"partition"`
	PartitionNumber            types.Int64   `tfsdk:"partition_number"`
	PartitionOffset            types.String  `tfsdk:"partition_offset"`
	PartitionSize              types.String  `tfsdk:"partition_size"`
	PercentageUsed             types.Int64   `tfsdk:"percentage_used"`
	PowerCycles                types.Int64   `tfsdk:"power_cycles"`
	PowerOnTime                durationValue `tfsdk:"power_on_time"`
	Raid                       types.String  `tfsdk:"raid"`
	RaidAndMaster              types.String  `tfsdk:"raid_and_master"`
	RaidAndType                types.String  `tfsdk:"raid_and_type"`
	RaidMaster                 types.String  `tfsdk:"raid_master"`
	RaidMember                 types.Bool    `tfsdk:"raid_member"`
	RaidMemberFailed           types.Bool    `tfsdk:"raid_member_failed"`
	RaidRole                   types.String  `tfsdk:"raid_role"`
	RaidScrub                  types.String  `tfsdk:"raid_scrub"`
	ReadBytes                  types.String  `tfsdk:"read_bytes"`
	ReadMerges                 types.String  `tfsdk:"read_merges"`
	ReadOnly                   types.Bool    `tfsdk:"read_only"`
	ReadOps                    types.String  `tfsdk:"read_ops"`
	ReadOpsPerSecond           types.String  `tfsdk:"read_ops_per_second"`
	ReadRate                   types.String  `tfsdk:"read_rate"`
	ReadTime                   types.String  `tfsdk:"read_time"`
	ResetCounters              types.String  `tfsdk:"reset_counters"`
	Rose                       types.String  `tfsdk:"rose"`
	Scan                       types.String  `tfsdk:"scan"`
	SelfEncryptedAndLocked     types.Bool    `tfsdk:"self_encrypted_and_locked"`
	SelfEncryptionEnabled      types.Bool    `tfsdk:"self_encryption_enabled"`
	SelfEncryptionPassword     types.String  `tfsdk:"self_encryption_password"`
	SelfEncryptionSupported    types.Bool    `tfsdk:"self_encryption_supported"`
	Serial                     types.String  `tfsdk:"serial"`
	Size                       types.String  `tfsdk:"size"`
	Slot                       types.String  `tfsdk:"slot"`
	SmbServerEncryption        types.Bool    `tfsdk:"smb_server_encryption"`
	SmbServerPassword          types.String  `tfsdk:"smb_server_password"`
	SmbServerUser              types.String  `tfsdk:"smb_server_user"`
	SmbSharing                 types.Bool    `tfsdk:"smb_sharing"`
	State                      types.String  `tfsdk:"state"`
	Swap                       types.Bool    `tfsdk:"swap"`
	SwapEnabled                types.Bool    `tfsdk:"swap_enabled"`
	Temperature                types.Int64   `tfsdk:"temperature"`
	Temperatures               types.String  `tfsdk:"temperatures"`
	Tmpfs                      types.String  `tfsdk:"tmpfs"`
	TmpfsMaxSize               types.String  `tfsdk:"tmpfs_max_size"`
	Trim                       types.String  `tfsdk:"trim"`
	Type                       types.String  `tfsdk:"type"`
	UnrecoveredIntegrityErrors types.Int64   `tfsdk:"unrecovered_integrity_errors"`
	UnsafeShutdown             types.Int64   `tfsdk:"unsafe_shutdown"`
	Use                        types.Int64   `tfsdk:"use"`
	Uuid                       types.String  `tfsdk:"uuid"`
	WaitTime                   types.String  `tfsdk:"wait_time"`
	WarningTemperature         types.Int64   `tfsdk:"warning_temperature"`
	WarningTemperatureTime     durationValue `tfsdk:"warning_temperature_time"`
	WriteBytes                 types.String  `tfsdk:"write_bytes"`
	WriteMerges                types.String  `tfsdk:"write_merges"`
	WriteOps                   types.String  `tfsdk:"write_ops"`
	WriteOpsPerSecond          types.String  `tfsdk:"write_ops_per_second"`
	WriteRate                  types.String  `tfsdk:"write_rate"`
	WriteTime                  types.String  `tfsdk:"write_time"`
	Router                     types.String  `tfsdk:"router"`
}

func NewDiskResource() resource.Resource { return &DiskResource{} }

func (r *DiskResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_disk"
}

func (r *DiskResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	reg, diags := configureRegistry(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if reg != nil {
		r.reg = reg
	}
}

func (r *DiskResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the RouterOS `/disk` menu. Creating a volume usually needs a backing device.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "RouterOS `.id` of the row.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"acquired": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `acquired`.",
			},
			"active_time": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `active-time`.",
			},
			"available_spare": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `available-spare`.",
			},
			"available_spare_threshold": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `available-spare-threshold`.",
			},
			"block_device": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `block-device`.",
			},
			"btrfs": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `btrfs`.",
			},
			"comment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Free-form comment.",
			},
			"controller_burst_time": schema.StringAttribute{
				CustomType:  durationType{},
				Computed:    true,
				Description: "RouterOS `controller-burst-time`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"critical_temperature": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `critical-temperature`.",
			},
			"critical_temperature_time": schema.StringAttribute{
				CustomType:  durationType{},
				Computed:    true,
				Description: "RouterOS `critical-temperature-time`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"critical_warning": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `critical-warning`.",
			},
			"default_slot": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `default-slot`.",
			},
			"disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the entry is disabled.",
			},
			"discard_bytes": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `discard-bytes`.",
			},
			"discard_merges": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `discard-merges`.",
			},
			"discard_ops": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `discard-ops`.",
			},
			"discard_time": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `discard-time`.",
			},
			"eject_drive": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `eject-drive`.",
			},
			"empty": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `empty`.",
			},
			"encrypted": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `encrypted`.",
			},
			"flush_ops": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `flush-ops`.",
			},
			"flush_time": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `flush-time`.",
			},
			"formatting": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `formatting`.",
			},
			"free": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `free`.",
			},
			"fs": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `fs`.",
				Validators:  []validator.String{schemautil.OneOf([]string{"fat32", "ext4", "btrfs", "nfs", "smb", "wipe", "tmpfs", "exfat", "ntfs", "wipe-quck", "sshfs", "squashfs", "iso", "discard", "discard-secure", "xfs", "unknown"}...)},
			},
			"fw_version": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `fw-version`.",
			},
			"guid_partition_table": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `guid-partition-table`.",
			},
			"host_read_bytes": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `host-read-bytes`.",
			},
			"host_read_commands": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `host-read-commands`.",
			},
			"host_write_bytes": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `host-write-bytes`.",
			},
			"host_write_commands": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `host-write-commands`.",
			},
			"i_scsi_export": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `i-scsi-export`.",
			},
			"i_scsi_server_iqn": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `i-scsi-server-iqn`.",
			},
			"i_scsi_server_port": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `i-scsi-server-port`.",
			},
			"in_flight_ops": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `in-flight-ops`.",
			},
			"interface": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `interface`.",
			},
			"interface_speed": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `interface-speed`.",
			},
			"iscsi_sharing": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `iscsi-sharing`.",
			},
			"label": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `label`.",
			},
			"media_interface": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `media-interface`.",
			},
			"media_sharing": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `media-sharing`.",
			},
			"model": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `model`.",
			},
			"mount_compress": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Filesystem compression. RouterOS calls this `compress`.",
			},
			"mount_filesystem": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `mount-filesystem`.",
			},
			"mount_point": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `mount-point`.",
			},
			"mount_point_template": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Sets the mounting point for the file system. It is possible to set the mount point as the following parameters based on the disk: [slot] (default) - sets the mount point as the slot name. [model] - sets the mount point as the device's model name. [serial] - sets the mount point as the device serial [fw-version] - sets the mount point as the device's firmware version. [fs-label] - sets the mount point as the device's file system label. [fs-uuid] - sets the mount point as the device's UUID [fs] - sets the mount point as the device's file system ros Additionally, it is possible to combine multiple variables to create a single mount point: ros",
			},
			"mount_read_only": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Sets the mounted disk in read only mode when set to yes .",
			},
			"mounted": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `mounted`.",
			},
			"newfileman": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `newfileman`.",
			},
			"nfs_sharing": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `nfs-sharing`.",
			},
			"nvme": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `nvme`.",
			},
			"nvme_tcp_export": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `nvme-tcp-export`.",
			},
			"nvme_tcp_server_allow_host_name": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `nvme-tcp-server-allow-host-name`.",
			},
			"nvme_tcp_server_nqn": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `nvme-tcp-server-nqn`.",
			},
			"nvme_tcp_server_password": schema.StringAttribute{
				Sensitive:   true,
				Computed:    true,
				Description: "RouterOS `nvme-tcp-server-password`.",
			},
			"nvme_tcp_server_port": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `nvme-tcp-server-port`.",
			},
			"nvme_tcp_server_secret": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "RouterOS `nvme-tcp-server-secret`.",
			},
			"oldfileman": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `oldfileman`.",
			},
			"parent": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `parent`.",
			},
			"part": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `part`.",
			},
			"partition": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `partition`.",
			},
			"partition_number": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `partition-number`.",
			},
			"partition_offset": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `partition-offset`.",
			},
			"partition_size": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `partition-size`.",
			},
			"percentage_used": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `percentage-used`.",
			},
			"power_cycles": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `power-cycles`.",
			},
			"power_on_time": schema.StringAttribute{
				CustomType:  durationType{},
				Computed:    true,
				Description: "RouterOS `power-on-time`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"raid": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `raid`.",
			},
			"raid_and_master": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `raid-and-master`.",
			},
			"raid_and_type": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `raid-and-type`.",
			},
			"raid_master": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `raid-master`.",
			},
			"raid_member": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `raid-member`.",
			},
			"raid_member_failed": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `raid-member-failed`.",
			},
			"raid_role": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `raid-role`.",
			},
			"raid_scrub": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `raid-scrub`.",
			},
			"read_bytes": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `read-bytes`.",
			},
			"read_merges": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `read-merges`.",
			},
			"read_only": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `read-only`.",
			},
			"read_ops": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `read-ops`.",
			},
			"read_ops_per_second": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `read-ops-per-second`.",
			},
			"read_rate": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `read-rate`.",
			},
			"read_time": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `read-time`.",
			},
			"reset_counters": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `reset-counters`.",
			},
			"rose": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `rose`.",
			},
			"scan": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `scan`.",
			},
			"self_encrypted_and_locked": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `self-encrypted-and-locked`.",
			},
			"self_encryption_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `self-encryption-enabled`.",
			},
			"self_encryption_password": schema.StringAttribute{
				Sensitive:   true,
				Computed:    true,
				Description: "RouterOS `self-encryption-password`.",
			},
			"self_encryption_supported": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `self-encryption-supported`.",
			},
			"serial": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `serial`.",
			},
			"size": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `size`.",
			},
			"slot": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `slot`.",
			},
			"smb_server_encryption": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `smb-server-encryption`.",
			},
			"smb_server_password": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				Description: "RouterOS `smb-server-password`.",
			},
			"smb_server_user": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `smb-server-user`.",
			},
			"smb_sharing": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `smb-sharing`.",
			},
			"state": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `state`.",
			},
			"swap": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `swap`.",
			},
			"swap_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "RouterOS `swap-enabled`.",
			},
			"temperature": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `temperature`.",
			},
			"temperatures": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `temperatures`.",
			},
			"tmpfs": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `tmpfs`.",
			},
			"tmpfs_max_size": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `tmpfs-max-size`.",
			},
			"trim": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `trim`.",
			},
			"type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "RouterOS `type`.",
			},
			"unrecovered_integrity_errors": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `unrecovered-integrity-errors`.",
			},
			"unsafe_shutdown": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `unsafe-shutdown`.",
			},
			"use": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `use`.",
			},
			"uuid": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `uuid`.",
			},
			"wait_time": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `wait-time`.",
			},
			"warning_temperature": schema.Int64Attribute{
				Computed:    true,
				Description: "RouterOS `warning-temperature`.",
			},
			"warning_temperature_time": schema.StringAttribute{
				CustomType:  durationType{},
				Computed:    true,
				Description: "RouterOS `warning-temperature-time`.",
				Validators:  []validator.String{schemautil.IsDurationRouterOS()},
			},
			"write_bytes": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `write-bytes`.",
			},
			"write_merges": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `write-merges`.",
			},
			"write_ops": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `write-ops`.",
			},
			"write_ops_per_second": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `write-ops-per-second`.",
			},
			"write_rate": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `write-rate`.",
			},
			"write_time": schema.StringAttribute{
				Computed:    true,
				Description: "RouterOS `write-time`.",
			},
			"router": schema.StringAttribute{
				Optional:      true,
				Description:   "Name of the router, as in the `routers` map. Omit to use the default router.",
				PlanModifiers: []planmodifier.String{replaceOnRouterChange()},
			},
		},
	}
}

func (r *DiskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DiskModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !(plan.Comment.IsNull() || plan.Comment.IsUnknown()) {
		body["comment"] = plan.Comment.ValueString()
	}
	if !(plan.Disabled.IsNull() || plan.Disabled.IsUnknown()) {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !(plan.MediaInterface.IsNull() || plan.MediaInterface.IsUnknown()) {
		body["media-interface"] = plan.MediaInterface.ValueString()
	}
	if !(plan.MediaSharing.IsNull() || plan.MediaSharing.IsUnknown()) {
		body["media-sharing"] = client.FormatBool(plan.MediaSharing.ValueBool())
	}
	if !(plan.MountCompress.IsNull() || plan.MountCompress.IsUnknown()) {
		body["compress"] = client.FormatBool(plan.MountCompress.ValueBool())
	}
	if !(plan.MountFilesystem.IsNull() || plan.MountFilesystem.IsUnknown()) {
		body["mount-filesystem"] = client.FormatBool(plan.MountFilesystem.ValueBool())
	}
	if !(plan.MountPointTemplate.IsNull() || plan.MountPointTemplate.IsUnknown()) {
		body["mount-point-template"] = plan.MountPointTemplate.ValueString()
	}
	if !(plan.MountReadOnly.IsNull() || plan.MountReadOnly.IsUnknown()) {
		body["mount-read-only"] = client.FormatBool(plan.MountReadOnly.ValueBool())
	}
	if !(plan.Parent.IsNull() || plan.Parent.IsUnknown()) {
		body["parent"] = plan.Parent.ValueString()
	}
	if !(plan.PartitionOffset.IsNull() || plan.PartitionOffset.IsUnknown()) {
		body["partition-offset"] = plan.PartitionOffset.ValueString()
	}
	if !(plan.PartitionSize.IsNull() || plan.PartitionSize.IsUnknown()) {
		body["partition-size"] = plan.PartitionSize.ValueString()
	}
	if !(plan.Slot.IsNull() || plan.Slot.IsUnknown()) {
		body["slot"] = plan.Slot.ValueString()
	}
	if !(plan.SmbServerEncryption.IsNull() || plan.SmbServerEncryption.IsUnknown()) {
		body["smb-server-encryption"] = client.FormatBool(plan.SmbServerEncryption.ValueBool())
	}
	if !(plan.SmbServerPassword.IsNull() || plan.SmbServerPassword.IsUnknown()) {
		body["smb-server-password"] = plan.SmbServerPassword.ValueString()
	}
	if !(plan.SmbServerUser.IsNull() || plan.SmbServerUser.IsUnknown()) {
		body["smb-server-user"] = plan.SmbServerUser.ValueString()
	}
	if !(plan.SmbSharing.IsNull() || plan.SmbSharing.IsUnknown()) {
		body["smb-sharing"] = client.FormatBool(plan.SmbSharing.ValueBool())
	}
	if !(plan.Swap.IsNull() || plan.Swap.IsUnknown()) {
		body["swap"] = client.FormatBool(plan.Swap.ValueBool())
	}
	if !(plan.TmpfsMaxSize.IsNull() || plan.TmpfsMaxSize.IsUnknown()) {
		body["tmpfs-max-size"] = plan.TmpfsMaxSize.ValueString()
	}
	if !(plan.Type.IsNull() || plan.Type.IsUnknown()) {
		body["type"] = plan.Type.ValueString()
	}
	obj, err := c.Add(ctx, "/disk", body)
	if err != nil {
		resp.Diagnostics.AddError("Create /disk failed", err.Error())
		return
	}
	diskApply(ctx, obj, &plan)
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DiskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DiskModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	obj, err := c.GetByID(ctx, "/disk", state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Read /disk failed", err.Error())
		return
	}
	diskApply(ctx, obj, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *DiskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DiskModel
	if diags := req.Plan.Get(ctx, &plan); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, plan.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	body := client.Object{}
	if !plan.Comment.Equal(state.Comment) && !plan.Comment.IsUnknown() {
		body["comment"] = plan.Comment.ValueString()
	}
	if !plan.Disabled.Equal(state.Disabled) && !plan.Disabled.IsUnknown() {
		body["disabled"] = client.FormatBool(plan.Disabled.ValueBool())
	}
	if !plan.MediaInterface.Equal(state.MediaInterface) && !plan.MediaInterface.IsUnknown() {
		body["media-interface"] = plan.MediaInterface.ValueString()
	}
	if !plan.MediaSharing.Equal(state.MediaSharing) && !plan.MediaSharing.IsUnknown() {
		body["media-sharing"] = client.FormatBool(plan.MediaSharing.ValueBool())
	}
	if !plan.MountCompress.Equal(state.MountCompress) && !plan.MountCompress.IsUnknown() {
		body["compress"] = client.FormatBool(plan.MountCompress.ValueBool())
	}
	if !plan.MountFilesystem.Equal(state.MountFilesystem) && !plan.MountFilesystem.IsUnknown() {
		body["mount-filesystem"] = client.FormatBool(plan.MountFilesystem.ValueBool())
	}
	if !plan.MountPointTemplate.Equal(state.MountPointTemplate) && !plan.MountPointTemplate.IsUnknown() {
		body["mount-point-template"] = plan.MountPointTemplate.ValueString()
	}
	if !plan.MountReadOnly.Equal(state.MountReadOnly) && !plan.MountReadOnly.IsUnknown() {
		body["mount-read-only"] = client.FormatBool(plan.MountReadOnly.ValueBool())
	}
	if !plan.Parent.Equal(state.Parent) && !plan.Parent.IsUnknown() {
		body["parent"] = plan.Parent.ValueString()
	}
	if !plan.PartitionOffset.Equal(state.PartitionOffset) && !plan.PartitionOffset.IsUnknown() {
		body["partition-offset"] = plan.PartitionOffset.ValueString()
	}
	if !plan.PartitionSize.Equal(state.PartitionSize) && !plan.PartitionSize.IsUnknown() {
		body["partition-size"] = plan.PartitionSize.ValueString()
	}
	if !plan.Slot.Equal(state.Slot) && !plan.Slot.IsUnknown() {
		body["slot"] = plan.Slot.ValueString()
	}
	if !plan.SmbServerEncryption.Equal(state.SmbServerEncryption) && !plan.SmbServerEncryption.IsUnknown() {
		body["smb-server-encryption"] = client.FormatBool(plan.SmbServerEncryption.ValueBool())
	}
	if !plan.SmbServerPassword.Equal(state.SmbServerPassword) && !plan.SmbServerPassword.IsUnknown() {
		body["smb-server-password"] = plan.SmbServerPassword.ValueString()
	}
	if !plan.SmbServerUser.Equal(state.SmbServerUser) && !plan.SmbServerUser.IsUnknown() {
		body["smb-server-user"] = plan.SmbServerUser.ValueString()
	}
	if !plan.SmbSharing.Equal(state.SmbSharing) && !plan.SmbSharing.IsUnknown() {
		body["smb-sharing"] = client.FormatBool(plan.SmbSharing.ValueBool())
	}
	if !plan.Swap.Equal(state.Swap) && !plan.Swap.IsUnknown() {
		body["swap"] = client.FormatBool(plan.Swap.ValueBool())
	}
	if !plan.TmpfsMaxSize.Equal(state.TmpfsMaxSize) && !plan.TmpfsMaxSize.IsUnknown() {
		body["tmpfs-max-size"] = plan.TmpfsMaxSize.ValueString()
	}
	if !plan.Type.Equal(state.Type) && !plan.Type.IsUnknown() {
		body["type"] = plan.Type.ValueString()
	}
	if len(body) > 0 {
		obj, err := c.Set(ctx, "/disk", state.ID.ValueString(), body)
		if err != nil {
			resp.Diagnostics.AddError("Update /disk failed", err.Error())
			return
		}
		diskApply(ctx, obj, &plan)
	} else {
		plan.ID = state.ID
	}
	nullifyUnknownAttrs(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DiskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DiskModel
	if diags := req.State.Get(ctx, &state); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	c := pickClient(r.reg, state.Router, &resp.Diagnostics)
	if c == nil {
		return
	}
	if err := c.Remove(ctx, "/disk", state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete /disk failed", err.Error())
	}
}

func (r *DiskResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import formats accepted:
	//   *<id>                            -> bare RouterOS .id on the default router
	//   <router>/*<id>                   -> .id on the named router
	//   <router>/<naturalkey>            -> resolved via List + filter
	//   <naturalkey>                     -> resolved on the default router
	routerName, id := parseImportID(r.reg, req.ID)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("router"), types.StringValue(routerName))...)
	if strings.HasPrefix(id, "*") {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		return
	}
	c := pickClient(r.reg, types.StringValue(routerName), &resp.Diagnostics)
	if c == nil {
		return
	}
	rows, err := diskLookupByNaturalKey(ctx, c, id)
	if err != nil {
		resp.Diagnostics.AddError("Import lookup failed", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.Diagnostics.AddError("Import not found", fmt.Sprintf("no /disk matches %q", id))
		return
	}
	if len(rows) > 1 {
		resp.Diagnostics.AddError("Import is ambiguous", ambiguousImport(id, rows))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(rows[0][".id"]))...)
}

// diskLookupByNaturalKey searches for a record whose natural
// keys match id. The strategy: try every key declared in the schema overlay's
// natural_keys list (or fall back to "name") with equality matching.
func diskLookupByNaturalKey(ctx context.Context, c *client.Client, id string) ([]client.Object, error) {
	return lookupByNaturalKey(ctx, c, "/disk", id)
}

func diskApply(ctx context.Context, obj client.Object, m *DiskModel) {
	_ = ctx
	m.ID = types.StringValue(obj[".id"])
	if v, ok := obj["acquired"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Acquired = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Acquired = types.BoolValue(true)
		} else {
			m.Acquired = types.BoolNull()
		}
	}
	if v, ok := obj["active-time"]; ok {
		if v != "" {
			m.ActiveTime = types.StringValue(v)
		} else {
			m.ActiveTime = types.StringNull()
		}
	}
	if v, ok := obj["available-spare"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.AvailableSpare = types.Int64Value(n)
		} else {
			m.AvailableSpare = types.Int64Null()
		}
	} else {
		m.AvailableSpare = types.Int64Null()
	}
	if v, ok := obj["available-spare-threshold"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.AvailableSpareThreshold = types.Int64Value(n)
		} else {
			m.AvailableSpareThreshold = types.Int64Null()
		}
	} else {
		m.AvailableSpareThreshold = types.Int64Null()
	}
	if v, ok := obj["block-device"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.BlockDevice = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.BlockDevice = types.BoolValue(true)
		} else {
			m.BlockDevice = types.BoolNull()
		}
	}
	if v, ok := obj["btrfs"]; ok {
		if v != "" {
			m.Btrfs = types.StringValue(v)
		} else {
			m.Btrfs = types.StringNull()
		}
	}
	if v, ok := obj["comment"]; ok {
		if v != "" {
			m.Comment = types.StringValue(v)
		} else {
			m.Comment = types.StringNull()
		}
	}
	if v, ok := obj["controller-burst-time"]; ok {
		if v != "" {
			m.ControllerBurstTime = newDurationValue(v)
		} else {
			m.ControllerBurstTime = newDurationNull()
		}
	}
	if v, ok := obj["critical-temperature"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.CriticalTemperature = types.Int64Value(n)
		} else {
			m.CriticalTemperature = types.Int64Null()
		}
	} else {
		m.CriticalTemperature = types.Int64Null()
	}
	if v, ok := obj["critical-temperature-time"]; ok {
		if v != "" {
			m.CriticalTemperatureTime = newDurationValue(v)
		} else {
			m.CriticalTemperatureTime = newDurationNull()
		}
	}
	if v, ok := obj["critical-warning"]; ok {
		if v != "" {
			m.CriticalWarning = types.StringValue(v)
		} else {
			m.CriticalWarning = types.StringNull()
		}
	}
	if v, ok := obj["default-slot"]; ok {
		if v != "" {
			m.DefaultSlot = types.StringValue(v)
		} else {
			m.DefaultSlot = types.StringNull()
		}
	}
	if v, ok := obj["disabled"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Disabled = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Disabled = types.BoolValue(true)
		} else {
			m.Disabled = types.BoolNull()
		}
	}
	if v, ok := obj["discard-bytes"]; ok {
		if v != "" {
			m.DiscardBytes = types.StringValue(v)
		} else {
			m.DiscardBytes = types.StringNull()
		}
	}
	if v, ok := obj["discard-merges"]; ok {
		if v != "" {
			m.DiscardMerges = types.StringValue(v)
		} else {
			m.DiscardMerges = types.StringNull()
		}
	}
	if v, ok := obj["discard-ops"]; ok {
		if v != "" {
			m.DiscardOps = types.StringValue(v)
		} else {
			m.DiscardOps = types.StringNull()
		}
	}
	if v, ok := obj["discard-time"]; ok {
		if v != "" {
			m.DiscardTime = types.StringValue(v)
		} else {
			m.DiscardTime = types.StringNull()
		}
	}
	if v, ok := obj["eject-drive"]; ok {
		if v != "" {
			m.EjectDrive = types.StringValue(v)
		} else {
			m.EjectDrive = types.StringNull()
		}
	}
	if v, ok := obj["empty"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Empty = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Empty = types.BoolValue(true)
		} else {
			m.Empty = types.BoolNull()
		}
	}
	if v, ok := obj["encrypted"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Encrypted = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Encrypted = types.BoolValue(true)
		} else {
			m.Encrypted = types.BoolNull()
		}
	}
	if v, ok := obj["flush-ops"]; ok {
		if v != "" {
			m.FlushOps = types.StringValue(v)
		} else {
			m.FlushOps = types.StringNull()
		}
	}
	if v, ok := obj["flush-time"]; ok {
		if v != "" {
			m.FlushTime = types.StringValue(v)
		} else {
			m.FlushTime = types.StringNull()
		}
	}
	if v, ok := obj["formatting"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Formatting = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Formatting = types.BoolValue(true)
		} else {
			m.Formatting = types.BoolNull()
		}
	}
	if v, ok := obj["free"]; ok {
		if v != "" {
			m.Free = types.StringValue(v)
		} else {
			m.Free = types.StringNull()
		}
	}
	if v, ok := obj["fs"]; ok {
		if v != "" {
			m.Fs = types.StringValue(v)
		} else {
			m.Fs = types.StringNull()
		}
	}
	if v, ok := obj["fw-version"]; ok {
		if v != "" {
			m.FwVersion = types.StringValue(v)
		} else {
			m.FwVersion = types.StringNull()
		}
	}
	if v, ok := obj["guid-partition-table"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.GuidPartitionTable = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.GuidPartitionTable = types.BoolValue(true)
		} else {
			m.GuidPartitionTable = types.BoolNull()
		}
	}
	if v, ok := obj["host-read-bytes"]; ok {
		if v != "" {
			m.HostReadBytes = types.StringValue(v)
		} else {
			m.HostReadBytes = types.StringNull()
		}
	}
	if v, ok := obj["host-read-commands"]; ok {
		if v != "" {
			m.HostReadCommands = types.StringValue(v)
		} else {
			m.HostReadCommands = types.StringNull()
		}
	}
	if v, ok := obj["host-write-bytes"]; ok {
		if v != "" {
			m.HostWriteBytes = types.StringValue(v)
		} else {
			m.HostWriteBytes = types.StringNull()
		}
	}
	if v, ok := obj["host-write-commands"]; ok {
		if v != "" {
			m.HostWriteCommands = types.StringValue(v)
		} else {
			m.HostWriteCommands = types.StringNull()
		}
	}
	if v, ok := obj["i-scsi-export"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.IScsiExport = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.IScsiExport = types.BoolValue(true)
		} else {
			m.IScsiExport = types.BoolNull()
		}
	}
	if v, ok := obj["i-scsi-server-iqn"]; ok {
		if v != "" {
			m.IScsiServerIqn = types.StringValue(v)
		} else {
			m.IScsiServerIqn = types.StringNull()
		}
	}
	if v, ok := obj["i-scsi-server-port"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.IScsiServerPort = types.Int64Value(n)
		} else {
			m.IScsiServerPort = types.Int64Null()
		}
	} else {
		m.IScsiServerPort = types.Int64Null()
	}
	if v, ok := obj["in-flight-ops"]; ok {
		if v != "" {
			m.InFlightOps = types.StringValue(v)
		} else {
			m.InFlightOps = types.StringNull()
		}
	}
	if v, ok := obj["interface"]; ok {
		if v != "" {
			m.Interface = types.StringValue(v)
		} else {
			m.Interface = types.StringNull()
		}
	}
	if v, ok := obj["interface-speed"]; ok {
		if v != "" {
			m.InterfaceSpeed = types.StringValue(v)
		} else {
			m.InterfaceSpeed = types.StringNull()
		}
	}
	if v, ok := obj["iscsi-sharing"]; ok {
		if v != "" {
			m.IscsiSharing = types.StringValue(v)
		} else {
			m.IscsiSharing = types.StringNull()
		}
	}
	if v, ok := obj["label"]; ok {
		if v != "" {
			m.Label = types.StringValue(v)
		} else {
			m.Label = types.StringNull()
		}
	}
	if v, ok := obj["media-interface"]; ok {
		if v != "" {
			m.MediaInterface = types.StringValue(v)
		} else {
			m.MediaInterface = types.StringNull()
		}
	}
	if v, ok := obj["media-sharing"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.MediaSharing = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.MediaSharing = types.BoolValue(true)
		} else {
			m.MediaSharing = types.BoolNull()
		}
	}
	if v, ok := obj["model"]; ok {
		if v != "" {
			m.Model = types.StringValue(v)
		} else {
			m.Model = types.StringNull()
		}
	}
	if v, ok := obj["compress"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.MountCompress = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.MountCompress = types.BoolValue(true)
		} else {
			m.MountCompress = types.BoolNull()
		}
	}
	if v, ok := obj["mount-filesystem"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.MountFilesystem = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.MountFilesystem = types.BoolValue(true)
		} else {
			m.MountFilesystem = types.BoolNull()
		}
	}
	if v, ok := obj["mount-point"]; ok {
		if v != "" {
			m.MountPoint = types.StringValue(v)
		} else {
			m.MountPoint = types.StringNull()
		}
	}
	if v, ok := obj["mount-point-template"]; ok {
		if v != "" {
			m.MountPointTemplate = types.StringValue(v)
		} else {
			m.MountPointTemplate = types.StringNull()
		}
	}
	if v, ok := obj["mount-read-only"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.MountReadOnly = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.MountReadOnly = types.BoolValue(true)
		} else {
			m.MountReadOnly = types.BoolNull()
		}
	}
	if v, ok := obj["mounted"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Mounted = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Mounted = types.BoolValue(true)
		} else {
			m.Mounted = types.BoolNull()
		}
	}
	if v, ok := obj["newfileman"]; ok {
		if v != "" {
			m.Newfileman = types.StringValue(v)
		} else {
			m.Newfileman = types.StringNull()
		}
	}
	if v, ok := obj["nfs-sharing"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.NfsSharing = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.NfsSharing = types.BoolValue(true)
		} else {
			m.NfsSharing = types.BoolNull()
		}
	}
	if v, ok := obj["nvme"]; ok {
		if v != "" {
			m.Nvme = types.StringValue(v)
		} else {
			m.Nvme = types.StringNull()
		}
	}
	if v, ok := obj["nvme-tcp-export"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.NvmeTCPExport = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.NvmeTCPExport = types.BoolValue(true)
		} else {
			m.NvmeTCPExport = types.BoolNull()
		}
	}
	if v, ok := obj["nvme-tcp-server-allow-host-name"]; ok {
		if v != "" {
			m.NvmeTCPServerAllowHostName = types.StringValue(v)
		} else {
			m.NvmeTCPServerAllowHostName = types.StringNull()
		}
	}
	if v, ok := obj["nvme-tcp-server-nqn"]; ok {
		if v != "" {
			m.NvmeTCPServerNqn = types.StringValue(v)
		} else {
			m.NvmeTCPServerNqn = types.StringNull()
		}
	}
	if v, ok := obj["nvme-tcp-server-password"]; ok {
		if v != "" {
			m.NvmeTCPServerPassword = types.StringValue(v)
		} else {
			m.NvmeTCPServerPassword = types.StringNull()
		}
	}
	if v, ok := obj["nvme-tcp-server-port"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.NvmeTCPServerPort = types.Int64Value(n)
		} else {
			m.NvmeTCPServerPort = types.Int64Null()
		}
	} else {
		m.NvmeTCPServerPort = types.Int64Null()
	}
	if v, ok := obj["nvme-tcp-server-secret"]; ok {
		if v != "" {
			m.NvmeTCPServerSecret = types.StringValue(v)
		} else {
			m.NvmeTCPServerSecret = types.StringNull()
		}
	}
	if v, ok := obj["oldfileman"]; ok {
		if v != "" {
			m.Oldfileman = types.StringValue(v)
		} else {
			m.Oldfileman = types.StringNull()
		}
	}
	if v, ok := obj["parent"]; ok {
		if v != "" {
			m.Parent = types.StringValue(v)
		} else {
			m.Parent = types.StringNull()
		}
	}
	if v, ok := obj["part"]; ok {
		if v != "" {
			m.Part = types.StringValue(v)
		} else {
			m.Part = types.StringNull()
		}
	}
	if v, ok := obj["partition"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Partition = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Partition = types.BoolValue(true)
		} else {
			m.Partition = types.BoolNull()
		}
	}
	if v, ok := obj["partition-number"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.PartitionNumber = types.Int64Value(n)
		} else {
			m.PartitionNumber = types.Int64Null()
		}
	} else {
		m.PartitionNumber = types.Int64Null()
	}
	if v, ok := obj["partition-offset"]; ok {
		if v != "" {
			m.PartitionOffset = types.StringValue(v)
		} else {
			m.PartitionOffset = types.StringNull()
		}
	}
	if v, ok := obj["partition-size"]; ok {
		if v != "" {
			m.PartitionSize = types.StringValue(v)
		} else {
			m.PartitionSize = types.StringNull()
		}
	}
	if v, ok := obj["percentage-used"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.PercentageUsed = types.Int64Value(n)
		} else {
			m.PercentageUsed = types.Int64Null()
		}
	} else {
		m.PercentageUsed = types.Int64Null()
	}
	if v, ok := obj["power-cycles"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.PowerCycles = types.Int64Value(n)
		} else {
			m.PowerCycles = types.Int64Null()
		}
	} else {
		m.PowerCycles = types.Int64Null()
	}
	if v, ok := obj["power-on-time"]; ok {
		if v != "" {
			m.PowerOnTime = newDurationValue(v)
		} else {
			m.PowerOnTime = newDurationNull()
		}
	}
	if v, ok := obj["raid"]; ok {
		if v != "" {
			m.Raid = types.StringValue(v)
		} else {
			m.Raid = types.StringNull()
		}
	}
	if v, ok := obj["raid-and-master"]; ok {
		if v != "" {
			m.RaidAndMaster = types.StringValue(v)
		} else {
			m.RaidAndMaster = types.StringNull()
		}
	}
	if v, ok := obj["raid-and-type"]; ok {
		if v != "" {
			m.RaidAndType = types.StringValue(v)
		} else {
			m.RaidAndType = types.StringNull()
		}
	}
	if v, ok := obj["raid-master"]; ok {
		if v != "" {
			m.RaidMaster = types.StringValue(v)
		} else {
			m.RaidMaster = types.StringNull()
		}
	}
	if v, ok := obj["raid-member"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.RaidMember = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.RaidMember = types.BoolValue(true)
		} else {
			m.RaidMember = types.BoolNull()
		}
	}
	if v, ok := obj["raid-member-failed"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.RaidMemberFailed = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.RaidMemberFailed = types.BoolValue(true)
		} else {
			m.RaidMemberFailed = types.BoolNull()
		}
	}
	if v, ok := obj["raid-role"]; ok {
		if v != "" {
			m.RaidRole = types.StringValue(v)
		} else {
			m.RaidRole = types.StringNull()
		}
	}
	if v, ok := obj["raid-scrub"]; ok {
		if v != "" {
			m.RaidScrub = types.StringValue(v)
		} else {
			m.RaidScrub = types.StringNull()
		}
	}
	if v, ok := obj["read-bytes"]; ok {
		if v != "" {
			m.ReadBytes = types.StringValue(v)
		} else {
			m.ReadBytes = types.StringNull()
		}
	}
	if v, ok := obj["read-merges"]; ok {
		if v != "" {
			m.ReadMerges = types.StringValue(v)
		} else {
			m.ReadMerges = types.StringNull()
		}
	}
	if v, ok := obj["read-only"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.ReadOnly = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.ReadOnly = types.BoolValue(true)
		} else {
			m.ReadOnly = types.BoolNull()
		}
	}
	if v, ok := obj["read-ops"]; ok {
		if v != "" {
			m.ReadOps = types.StringValue(v)
		} else {
			m.ReadOps = types.StringNull()
		}
	}
	if v, ok := obj["read-ops-per-second"]; ok {
		if v != "" {
			m.ReadOpsPerSecond = types.StringValue(v)
		} else {
			m.ReadOpsPerSecond = types.StringNull()
		}
	}
	if v, ok := obj["read-rate"]; ok {
		if v != "" {
			m.ReadRate = types.StringValue(v)
		} else {
			m.ReadRate = types.StringNull()
		}
	}
	if v, ok := obj["read-time"]; ok {
		if v != "" {
			m.ReadTime = types.StringValue(v)
		} else {
			m.ReadTime = types.StringNull()
		}
	}
	if v, ok := obj["reset-counters"]; ok {
		if v != "" {
			m.ResetCounters = types.StringValue(v)
		} else {
			m.ResetCounters = types.StringNull()
		}
	}
	if v, ok := obj["rose"]; ok {
		if v != "" {
			m.Rose = types.StringValue(v)
		} else {
			m.Rose = types.StringNull()
		}
	}
	if v, ok := obj["scan"]; ok {
		if v != "" {
			m.Scan = types.StringValue(v)
		} else {
			m.Scan = types.StringNull()
		}
	}
	if v, ok := obj["self-encrypted-and-locked"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.SelfEncryptedAndLocked = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.SelfEncryptedAndLocked = types.BoolValue(true)
		} else {
			m.SelfEncryptedAndLocked = types.BoolNull()
		}
	}
	if v, ok := obj["self-encryption-enabled"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.SelfEncryptionEnabled = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.SelfEncryptionEnabled = types.BoolValue(true)
		} else {
			m.SelfEncryptionEnabled = types.BoolNull()
		}
	}
	if v, ok := obj["self-encryption-password"]; ok {
		if v != "" {
			m.SelfEncryptionPassword = types.StringValue(v)
		} else {
			m.SelfEncryptionPassword = types.StringNull()
		}
	}
	if v, ok := obj["self-encryption-supported"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.SelfEncryptionSupported = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.SelfEncryptionSupported = types.BoolValue(true)
		} else {
			m.SelfEncryptionSupported = types.BoolNull()
		}
	}
	if v, ok := obj["serial"]; ok {
		if v != "" {
			m.Serial = types.StringValue(v)
		} else {
			m.Serial = types.StringNull()
		}
	}
	if v, ok := obj["size"]; ok {
		if v != "" {
			m.Size = types.StringValue(v)
		} else {
			m.Size = types.StringNull()
		}
	}
	if v, ok := obj["slot"]; ok {
		if v != "" {
			m.Slot = types.StringValue(v)
		} else {
			m.Slot = types.StringNull()
		}
	}
	if v, ok := obj["smb-server-encryption"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.SmbServerEncryption = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.SmbServerEncryption = types.BoolValue(true)
		} else {
			m.SmbServerEncryption = types.BoolNull()
		}
	}
	// Sensitive: RouterOS scrubs the value on read. If the server returned
	// a value, decode it. Otherwise the plan value (user input) is what's
	// in m.SmbServerPassword already -- but if the user left it unset, resolve
	// the unknown to null so the framework accepts the state.
	if v, ok := obj["smb-server-password"]; ok && v != "" {
		if v != "" {
			m.SmbServerPassword = types.StringValue(v)
		} else {
			m.SmbServerPassword = types.StringNull()
		}
	} else if m.SmbServerPassword.IsUnknown() {
		m.SmbServerPassword = types.StringNull()
	}
	if v, ok := obj["smb-server-user"]; ok {
		if v != "" {
			m.SmbServerUser = types.StringValue(v)
		} else {
			m.SmbServerUser = types.StringNull()
		}
	}
	if v, ok := obj["smb-sharing"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.SmbSharing = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.SmbSharing = types.BoolValue(true)
		} else {
			m.SmbSharing = types.BoolNull()
		}
	}
	if v, ok := obj["state"]; ok {
		if v != "" {
			m.State = types.StringValue(v)
		} else {
			m.State = types.StringNull()
		}
	}
	if v, ok := obj["swap"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.Swap = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.Swap = types.BoolValue(true)
		} else {
			m.Swap = types.BoolNull()
		}
	}
	if v, ok := obj["swap-enabled"]; ok {
		if b, err := client.ParseBool(v); err == nil {
			m.SwapEnabled = types.BoolValue(b)
		} else if strings.TrimSpace(v) == "" {
			m.SwapEnabled = types.BoolValue(true)
		} else {
			m.SwapEnabled = types.BoolNull()
		}
	}
	if v, ok := obj["temperature"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.Temperature = types.Int64Value(n)
		} else {
			m.Temperature = types.Int64Null()
		}
	} else {
		m.Temperature = types.Int64Null()
	}
	if v, ok := obj["temperatures"]; ok {
		if v != "" {
			m.Temperatures = types.StringValue(v)
		} else {
			m.Temperatures = types.StringNull()
		}
	}
	if v, ok := obj["tmpfs"]; ok {
		if v != "" {
			m.Tmpfs = types.StringValue(v)
		} else {
			m.Tmpfs = types.StringNull()
		}
	}
	if v, ok := obj["tmpfs-max-size"]; ok {
		if v != "" {
			m.TmpfsMaxSize = types.StringValue(v)
		} else {
			m.TmpfsMaxSize = types.StringNull()
		}
	}
	if v, ok := obj["trim"]; ok {
		if v != "" {
			m.Trim = types.StringValue(v)
		} else {
			m.Trim = types.StringNull()
		}
	}
	if v, ok := obj["type"]; ok {
		if v != "" {
			m.Type = types.StringValue(v)
		} else {
			m.Type = types.StringNull()
		}
	}
	if v, ok := obj["unrecovered-integrity-errors"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.UnrecoveredIntegrityErrors = types.Int64Value(n)
		} else {
			m.UnrecoveredIntegrityErrors = types.Int64Null()
		}
	} else {
		m.UnrecoveredIntegrityErrors = types.Int64Null()
	}
	if v, ok := obj["unsafe-shutdown"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.UnsafeShutdown = types.Int64Value(n)
		} else {
			m.UnsafeShutdown = types.Int64Null()
		}
	} else {
		m.UnsafeShutdown = types.Int64Null()
	}
	if v, ok := obj["use"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.Use = types.Int64Value(n)
		} else {
			m.Use = types.Int64Null()
		}
	} else {
		m.Use = types.Int64Null()
	}
	if v, ok := obj["uuid"]; ok {
		if v != "" {
			m.Uuid = types.StringValue(v)
		} else {
			m.Uuid = types.StringNull()
		}
	}
	if v, ok := obj["wait-time"]; ok {
		if v != "" {
			m.WaitTime = types.StringValue(v)
		} else {
			m.WaitTime = types.StringNull()
		}
	}
	if v, ok := obj["warning-temperature"]; ok {
		if n, err := client.ParseInt64(v); err == nil {
			m.WarningTemperature = types.Int64Value(n)
		} else {
			m.WarningTemperature = types.Int64Null()
		}
	} else {
		m.WarningTemperature = types.Int64Null()
	}
	if v, ok := obj["warning-temperature-time"]; ok {
		if v != "" {
			m.WarningTemperatureTime = newDurationValue(v)
		} else {
			m.WarningTemperatureTime = newDurationNull()
		}
	}
	if v, ok := obj["write-bytes"]; ok {
		if v != "" {
			m.WriteBytes = types.StringValue(v)
		} else {
			m.WriteBytes = types.StringNull()
		}
	}
	if v, ok := obj["write-merges"]; ok {
		if v != "" {
			m.WriteMerges = types.StringValue(v)
		} else {
			m.WriteMerges = types.StringNull()
		}
	}
	if v, ok := obj["write-ops"]; ok {
		if v != "" {
			m.WriteOps = types.StringValue(v)
		} else {
			m.WriteOps = types.StringNull()
		}
	}
	if v, ok := obj["write-ops-per-second"]; ok {
		if v != "" {
			m.WriteOpsPerSecond = types.StringValue(v)
		} else {
			m.WriteOpsPerSecond = types.StringNull()
		}
	}
	if v, ok := obj["write-rate"]; ok {
		if v != "" {
			m.WriteRate = types.StringValue(v)
		} else {
			m.WriteRate = types.StringNull()
		}
	}
	if v, ok := obj["write-time"]; ok {
		if v != "" {
			m.WriteTime = types.StringValue(v)
		} else {
			m.WriteTime = types.StringNull()
		}
	}
}
