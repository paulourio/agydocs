# Why Lease Timers Fail Under Heap Pauses

Distributed timers measure local wall-clock drift, not remote machine health. When a managed runtime pauses worker threads to trace heap pointers, incoming TCP segments still arrive at the network interface card. The kernel replies with TCP acknowledgments and buffers payloads inside `SO_RCVBUF`.

```python
def read_heartbeat(sock, deadline):
    frame = sock.recv(512)
    if frame:
        deadline.reset()
```

Application threads stay frozen. Once the worker resumes, its local election timer has already expired, triggering a spurious term increment. This cascade forces an operational leader to step down and stalls client writes across the cluster.

Pre-Vote RPCs prevent isolated stalls from disrupting healthy quorums. Followers query peers before incrementing their term; if the cluster still receives leader heartbeats, the delayed node yields.
