# Configuring Bounded HTTP Timeouts in Go

This guide shows how to configure explicit dial, TLS handshake, and response header timeouts on `http.Client`. Setting explicit bounds prevents stalled upstream sockets from exhausting worker goroutines.

```go
client := &http.Client{
	Timeout: 5 * time.Second,
	Transport: &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 1 * time.Second}).DialContext,
		TLSHandshakeTimeout:   1 * time.Second,
		ResponseHeaderTimeout: 2 * time.Second,
	},
}
```

Default `http.Client` instances have zero timeout. When a remote peer drops packets silently after a TCP handshake, requests block indefinitely until the process restarts. This leak consumes file descriptors and stalls service shutdown.

Verify timeout limits by pointing the client at a local listener that accepts connections without writing headers. The call returns `context.DeadlineExceeded` within two seconds.
