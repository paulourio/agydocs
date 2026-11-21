Run `ss -lnt` to check the listen queue depth. Backlog drops occur when `accept4(2)` drains only one connection per `EPOLLET` wakeup.

Under burst traffic, multiple SYN handshakes finish before the next `epoll_wait(2)` return. If the loop accepts once and blocks, the kernel fills `net.core.somaxconn` and drops new SYNs silently.

```c
while ((fd = accept4(listen_fd, NULL, NULL, SOCK_NONBLOCK)) >= 0) {
    register_conn(epfd, fd);
}
```

Drain until `EAGAIN` or `EWOULDBLOCK` returns. Enable `SO_REUSEPORT` if a single acceptor thread saturates one core.
