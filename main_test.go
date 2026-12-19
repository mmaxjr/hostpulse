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
