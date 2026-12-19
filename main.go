package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

type result struct {
	Host      string `json:"host"`
	Address   string `json:"address"`
	Reachable bool   `json:"reachable"`
	Error     string `json:"error,omitempty"`
}

func checkHost(host string, timeout time.Duration) result {
	address := hostAddress(host)
	connection, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		message := err.Error()
		if networkError, ok := err.(net.Error); ok && networkError.Timeout() {
			message = "timeout"
		}
		return result{Host: host, Address: address, Error: message}
	}
	_ = connection.Close()
	return result{Host: host, Address: address, Reachable: true}
}

func hostAddress(host string) string {
	if _, _, err := net.SplitHostPort(host); err == nil {
		return host
	}
	if net.ParseIP(host) != nil && strings.Contains(host, ":") {
		return net.JoinHostPort(host, "80")
	}
	return net.JoinHostPort(host, "80")
}

func main() {
	timeout := flag.Duration("timeout", 2*time.Second, "connection timeout")
	jsonOutput := flag.Bool("json", false, "write structured JSON output")
	flag.Parse()
	if flag.NArg() == 0 || *timeout <= 0 {
		fmt.Fprintln(os.Stderr, "usage: hostpulse [--timeout 2s] [--json] HOST[:PORT] ...")
		os.Exit(2)
	}
	results := make([]result, 0, flag.NArg())
	for _, host := range flag.Args() {
		results = append(results, checkHost(host, *timeout))
	}
	if *jsonOutput {
		if err := json.NewEncoder(os.Stdout).Encode(results); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	for _, item := range results {
		status := "down"
		if item.Reachable {
			status = "up"
		}
		fmt.Printf("%s %s (%s)\n", status, item.Host, item.Address)
	}
}
