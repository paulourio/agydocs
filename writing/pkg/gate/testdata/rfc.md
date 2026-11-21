# Write-Ahead Log Framing Specification

This specification defines a fixed-header write-ahead log (WAL) framing format for single-leader storage engines. Every record includes a 32-bit CRC32C checksum over payload bytes and monotonically increasing log sequence numbers.

```c
struct wal_frame_header {
    uint64_t lsn;
    uint32_t payload_len;
    uint32_t crc32c;
};
```

The storage daemon writes frames sequentially using `pwrite(2)` and calls `fdatasync(2)` before acknowledging client commits. If a node loses power mid-write, recovery scans forward until the first truncated or checksum-mismatched frame and truncates the tail. This invariant guarantees atomic durability across crash restarts.

Read paths bypass the WAL completely. Compaction checkpoints committed pages into immutable SSTables every 64 MiB.
