# gcloud spanner instances move

## NAME

gcloud spanner instances move - move the Cloud Spanner instance to the specified instance configuration

## SYNOPSIS

```bash
gcloud spanner instances move INSTANCE --target-config=TARGET_CONFIG [--target-database-move-configs=[^:^_database-id_=DATABASE_ID:_kms-key-names_=KEY1,KEY2,...]] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Move the Cloud Spanner instance to the specified instance configuration.

## EXAMPLES

To move the Cloud Spanner instance, which has two CMEK-enabled
databases db1 and db2 and a database db3 with Google-managed
encryption keys, to the target instance configuration nam3
(us-east4, us-east1, us-central1), run:
$ gcloud spanner instances move my-instance-id \
      --target-config=nam3 \
      --target-database-move-configs=^:^database-id=db1:kms-key-names=\
  projects/myproject/locations/us-east4/keyRings/mykeyring/\
  cryptoKeys/cmek-key,projects/myproject/locations/us-east1/keyRings/\
  mykeyring/cryptoKeys/cmek-key,projects/myproject/locations/\
  us-central1/keyRings/mykeyring/cryptoKeys/cmek-key \
      --target-database-move-configs=^:^database-id=db2:kms-key-names=\
  projects/myproject/locations/us-east4/keyRings/mykeyring/\
  cryptoKeys/cmek-key,projects/myproject/locations/us-east1/keyRings/\
  mykeyring/cryptoKeys/cmek-key,projects/myproject/locations/\
  us-central1/keyRings/mykeyring/cryptoKeys/cmek-key

## POSITIONAL ARGUMENTS

- `INSTANCE`

Cloud Spanner instance ID.

## REQUIRED FLAGS

- `--target-config=TARGET_CONFIG`

Target Instance configuration to move the instances.

## OPTIONAL FLAGS

*--target-database-move-configs*=[^:^_database-id_=_DATABASE_ID_:_kms-key-names_=_KEY1_,_KEY2_,...]::

Database level configurations for each database to be moved. Currently only used for CMEK-enabled databases to specificy the target database KMS keys. Sets `target_database_move_configs` value.

- **database-id**

Required, sets `database-id` value.

- **kms-key-names**

Sets `kms-key-names` value.

:::
*Shorthand Example:*

```
+
--target-database-move-configs=database-id=string,kms-key-names=string --target-database-move-configs=database-id=string,kms-key-names=string
+
```

*JSON Example:*

```
+
--target-database-move-configs='[{"database-id": "string", "kms-key-names": "string"}]'
+
```

*File Example:*

```
+
--target-database-move-configs=path_to_file.(yaml|json)
+
```

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
