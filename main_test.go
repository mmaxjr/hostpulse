package main

import (
	"net"
	"testing"
	"time"
)

func TestCheckHostReportsClosedPort(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_ = listener.Close()

	got := checkHost(address, 100*time.Millisecond)
	if got.Reachable {
		t.Fatalf("expected closed port to be unreachable: %+v", got)
	}
}

func TestHostAddressAddsDefaultPort(t *testing.T) {
	if got := hostAddress("127.0.0.1"); got != "127.0.0.1:80" {
		t.Fatalf("got %q", got)
	}
	if got := hostAddress("::1"); got != "[::1]:80" {
		t.Fatalf("got %q", got)
	}
	if got := hostAddress("example.com:443"); got != "example.com:443" {
		t.Fatalf("got %q", got)
	}
}

func TestCheckHostReportsConnectionError(t *testing.T) {
	got := checkHost("invalid.invalid:9", 100*time.Millisecond)
	if got.Reachable || got.Error == "" {
		t.Fatalf("expected connection error: %+v", got)
	}
}
