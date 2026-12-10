package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestInventoryOpensConnectionWithoutSendingData(t *testing.T) {
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	// An ambient proxy must not be used for a direct reachability check.
	t.Setenv("http_proxy", "http://127.0.0.1:1")
	t.Setenv("no_proxy", "")
	t.Setenv("NO_PROXY", "")
	endpoint := listener.Addr().String()
	var output bytes.Buffer
	if err := inventory(&output, []string{endpoint}, time.Second); err != nil {
		t.Fatal(err)
	}
	var report []result
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report) != 1 || report[0] != (result{Endpoint: endpoint, Reachable: true}) {
		t.Fatalf("unexpected inventory report: %+v", report)
	}
	if err := listener.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	conn, err := listener.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	var data [1]byte
	if n, err := conn.Read(data[:]); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("expected the connection to close without sending data, got %d bytes and %v", n, err)
	}
}

func TestParseEndpointRejectsRangesAndURLs(t *testing.T) {
	for _, value := range []string{"192.0.2.0/24:554", "rtsp://camera.example:554/stream", "user:password@camera.example:554", "camera.example:0"} {
		if _, err := parseEndpoint(value); err == nil {
			t.Errorf("unexpectedly accepted %q", value)
		}
	}
}
