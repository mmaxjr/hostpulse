# hostpulse

Small CLI for checking whether TCP hosts are reachable.

```text
go run . 127.0.0.1:22 example.com:443
go run . --timeout 500ms --json example.com:443
go run . --timeout 1s '[::1]:80'
go test ./...
```

When no port is provided, port 80 is used. The JSON output is useful for
scripts and monitoring checks. Connection timeouts are reported as `timeout`,
and IPv6 hosts without a port are supported.

## Dependencies

The project uses only the Go standard library and has no third-party runtime
dependencies.
