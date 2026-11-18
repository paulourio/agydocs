# gcloud compute instance-groups managed instance-configs update

## NAME

gcloud compute instance-groups managed instance-configs update - update per-instance config of a managed instance group

## SYNOPSIS

```bash
gcloud compute instance-groups managed instance-configs update NAME --instance=INSTANCE [--instance-update-minimal-action=INSTANCE_UPDATE_MINIMAL_ACTION; default="none"] [--remove-stateful-disks=DEVICE_NAME,[DEVICE_NAME,...]] [--remove-stateful-external-ips=KEY,[KEY,...]] [--remove-stateful-internal-ips=KEY,[KEY,...]] [--remove-stateful-metadata=KEY,[KEY,...]] [--stateful-disk=[_auto-delete_=AUTO-DELETE],[_device-name_=DEVICE-NAME],[_mode_=MODE],[_source_=SOURCE]] [--stateful-external-ip=[_address_=ADDRESS],[_auto-delete_=AUTO-DELETE],[_interface-name_=INTERFACE-NAME]] [--stateful-internal-ip=[_address_=ADDRESS],[_auto-delete_=AUTO-DELETE],[_interface-name_=INTERFACE-NAME]] [--stateful-metadata=KEY=VALUE,[KEY=VALUE,...]] [--no-update-instance] [--region=REGION | --zone=ZONE] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute instance-groups managed instance-configs update* updates the per-instance config of an instance controlled by
a Compute Engine managed instance group. The command lets you
change the list of instance-specific stateful resources, that is, the
list of resources that are preserved during instance restarts and
recreations.

Changes are applied immediately to the corresponding instances, by
performing the necessary action (for example, REFRESH), unless
overridden by providing the `_--no-update-instance_` flag.

## EXAMPLES

To updates the stateful disk `_my-disk-3_` to the image provided by
`_source_`, and clear `_my-disk1_` and `_my-disk2_` as stateful
disks, and to add stateful metadata `_my-key_`: `_my-value_`, on
instance `_my-instance_`, run:

```bash
gcloud compute instance-groups managed instance-configs update \
    my-group --region=europe-west4 --instance=my-instance \
    --stateful-disk=device-name=my-disk-3,source=projects/\
```

  my-project/zones/us-central1-a/disks/my-disk-3 \
      --remove-stateful-disks=my-disk-1,my-disk-2 \
      --stateful-metadata='my-key=my-value'

If `_my-disk-3_` did not exist previously in the per-instance config,
and if it does not exist in the group's instance template, then the
command adds `_my-disk-3_` to `_my-instance_`. The command also removes
stateful configuration for `_my-disk-1_` and `_my-disk-2_`; if these
disk are not defined in the group's instance template, then they are
detached.

To update a per-instance configuration with a stateful internal IP
`_192.168.0.10_`, on instance `_my-instance_`, run:

```bash
gcloud compute instance-groups managed instance-configs update \
    my-group --region=europe-west4 --instance=my-instance \
    --stateful-internal-ip=address=192.168.0.10,interface-name=nic0
```

To update a per-instance configuration to remove a stateful external IP
that's defined in network interface nic0, on instance my-instance, run:

```bash
gcloud compute instance-groups managed instance-configs update \
    my-group --region=europe-west4 --instance=my-instance \
    --remove-stateful-internal-ips=nic0
```

## POSITIONAL ARGUMENTS

- `NAME`

Name of the managed instance group to update per-instance config for.

## REQUIRED FLAGS

- `--instance=INSTANCE`

URI/name of an existing instance in the managed instance group.

## OPTIONAL FLAGS

- **--instance-update-minimal-action**=_INSTANCE_UPDATE_MINIMAL_ACTION_; default="none"

Perform at least this action on the instance while updating, if
`--update-instance` is set to `true`. _INSTANCE_UPDATE_MINIMAL_ACTION_ must be one of:

- **none**: No action
- **refresh**: Apply the new configuration without stopping VMs, if possible. For example, use ``refresh`` to apply changes that only affect metadata or additional disks.
- **restart**: Apply the new configuration without replacing VMs, if possible. For example, stopping VMs and starting them again is sufficient to apply changes to machine type.
- **replace**: Replace old VMs according to the --replacement-method flag.
:::

- `--remove-stateful-disks=DEVICE_NAME,[DEVICE_NAME,...]`

Remove stateful configuration for the specified disks from the instance's configuration.

- `--remove-stateful-external-ips=KEY,[KEY,...]`

List of all stateful IP network interface names to remove from
the instance's per-instance configuration.

- `--remove-stateful-internal-ips=KEY,[KEY,...]`

List of all stateful IP network interface names to remove from
the instance's per-instance configuration.

- `--remove-stateful-metadata=KEY,[KEY,...]`

Remove stateful configuration for the specified metadata keys from the instance's configuration.

- `--stateful-disk=[auto-delete=AUTO-DELETE],[device-name=DEVICE-NAME],[mode=MODE],[source=SOURCE]`

Disks considered stateful by the instance group. Managed instance groups
preserve and reattach stateful disks on VM autohealing, update, and
recreate events.

You can also attach and preserve disks, not defined in the group's
instance template, to a given instance.

The same disk can be attached to more than one instance but only in
read-only mode.

Use this argument multiple times to update multiple disks.

If stateful disk with given `device-name` exists in current instance
configuration, its properties will be replaced by the newly provided ones.
In other case new stateful disk definition will be added to the instance
configuration.

- **device-name**: Name under which disk is or will be attached.

- **source**: Optional argument used to specify the URI of an existing
persistent disk to attach under specified `device-name`.

- **mode**: Specifies the mode of the disk to attach. Supported options are
`ro` for read-only and `rw` for read-write. If omitted when source is
specified, `rw` is used as a default. `mode` can only be specified if
`source` is given.

- **auto-delete**: (Optional) Specifies the auto deletion policy of the
stateful disk. The following options are available:
- `_never_`: (Default) Never delete this disk. Instead, detach the disk
    when its instance is deleted.
- `_on-permanent-instance-deletion_`: Delete the stateful disk when the
    instance that it's attached to is permanently deleted from the group;
    for example, when the instance is deleted manually or when the group
    size is decreased.

- `--stateful-external-ip=[address=ADDRESS],[auto-delete=AUTO-DELETE],[interface-name=INTERFACE-NAME]`

Managed instance groups preserve stateful IPs on VM autohealing, update,
and recreate events.

You can preserve the IP address that's specified in a network interface
for a specific managed instance, even if that network interface is not
defined in the group's instance template.

Use this argument multiple times to update multiple IPs.

If a stateful IP with the given network interface name exists in the
current per-instance configuration, its properties are replaced by
the newly provided ones. Otherwise, a new stateful IP definition is
added to the per-instance configuration.

- **interface-name**: (Optional) Network interface name. If omitted,
the default network interface named `_nic0_` is assumed.

- **address**: (Optional) Static IP address to assign to the instance in
one of the following formats:

+ Address: URL of a static IP address reservation. For example:
`_projects/example-project/regions/us-east1/addresses/example-ip-name_`.

+ Literal: For example: `_130.211.181.55_`.

If the provided IP address is not yet reserved, the managed instance group
automatically creates the corresponding IP address reservation. If the
provided IP address is reserved, the group assigns the reservation to
the instance.

The `_address_` flag is optional if an address is already defined in
the instance's per-instance configuration. Otherwise it is required.

If omitted, the currently configured address remains unchanged.

- **auto-delete**: (Optional) Prescribes what should happen to an associated
static Address resource when a VM instance is permanently deleted.
Regardless of the value of the delete rule, stateful IP addresses are
always preserved on instance autohealing, update, and recreation
operations. The following options are available:
- `_never_`: (Default) Never delete the static IP address. Instead,
    unassign the address when its instance is permanently deleted and
    keep the address reserved.
- `_on-permanent-instance-deletion_`: Delete the static IP
    address reservation when the instance that it's assigned to is
    permanently deleted from the instance group; for example, when the
    instance is deleted manually or when the group size is decreased.

- `--stateful-internal-ip=[address=ADDRESS],[auto-delete=AUTO-DELETE],[interface-name=INTERFACE-NAME]`

Managed instance groups preserve stateful IPs on VM autohealing, update,
and recreate events.

You can preserve the IP address that's specified in a network interface
for a specific managed instance, even if that network interface is not
defined in the group's instance template.

Use this argument multiple times to update multiple IPs.

If a stateful IP with the given network interface name exists in the
current per-instance configuration, its properties are replaced by
the newly provided ones. Otherwise, a new stateful IP definition is
added to the per-instance configuration.

- **interface-name**: (Optional) Network interface name. If omitted,
the default network interface named `_nic0_` is assumed.

- **address**: (Optional) Static IP address to assign to the instance in
one of the following formats:

+ Address: URL of a static IP address reservation. For example:
`_projects/example-project/regions/us-east1/addresses/example-ip-name_`.

+ Literal: For example: `_130.211.181.55_`.

If the provided IP address is not yet reserved, the managed instance group
automatically creates the corresponding IP address reservation. If the
provided IP address is reserved, the group assigns the reservation to
the instance.

The `_address_` flag is optional if an address is already defined in
the instance's per-instance configuration. Otherwise it is required.

If omitted, the currently configured address remains unchanged.

- **auto-delete**: (Optional) Prescribes what should happen to an associated
static Address resource when a VM instance is permanently deleted.
Regardless of the value of the delete rule, stateful IP addresses are
always preserved on instance autohealing, update, and recreation
operations. The following options are available:
- `_never_`: (Default) Never delete the static IP address. Instead,
    unassign the address when its instance is permanently deleted and
    keep the address reserved.
- `_on-permanent-instance-deletion_`: Delete the static IP
    address reservation when the instance that it's assigned to is
    permanently deleted from the instance group; for example, when the
    instance is deleted manually or when the group size is decreased.

- `--stateful-metadata=KEY=VALUE,[KEY=VALUE,...]`

Additional metadata to be made available to the guest operating system
in addition to the metadata defined in the instance template.

Stateful metadata may be used to define a key/value pair specific for
the one given instance to differentiate it from the other instances in
the managed instance group.

Stateful metadata key/value pairs are preserved on instance recreation,
autohealing, updates, and any other lifecycle transitions of the
instance.

Stateful metadata have priority over the metadata defined in the
instance template. This means that stateful metadata that is defined for a
key that already exists in the instance template overrides the instance
template value.

Each metadata entry is a key/value pair separated by an equals sign.
Metadata keys must be unique and less than 128 bytes in length. Multiple
entries can be passed to this flag, e.g.,
`_--stateful-metadata key-1=value-1,key-2=value-2,key-3=value-3_`.

If stateful metadata with the given key exists in current instance
configuration, its value will be overridden with the newly provided one.
If the key does not exist in the current instance configuration, a new
key/value pair will be added.

- `--update-instance`

Apply the configuration changes immediately to the instance. If you
disable this flag, the managed instance group will apply the
configuration update when you next recreate or update the instance.

Example: say you have an instance with a disk attached to it and you
created a stateful configuration for the disk. If you decide to
delete the stateful configuration for the disk and you provide this
flag, the group immediately refreshes the instance and removes the
stateful configuration for the disk. Similarly if you have attached
a new disk or changed its definition, with this flag the group
immediately refreshes the instance with the new configuration.

Enabled by default, use *--no-update-instance* to disable.

> **Argument Group:** At most one of these can be specified:

- `--region=REGION`

Region of the managed instance group to update per-instance config for. If not specified, you might be prompted to select a region (interactive mode
only).

A list of regions can be fetched by running:

```bash
gcloud compute regions list
```

Overrides the default *compute/region* property value for this command invocation.

- `--zone=ZONE`

Zone of the managed instance group to update per-instance config for. If not specified, you might be prompted to select a zone (interactive mode
only).

A list of zones can be fetched by running:

```bash
gcloud compute zones list
```

Overrides the default *compute/zone* property value for this command invocation.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
