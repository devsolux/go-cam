package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestReportsOmitCredentials(t *testing.T) {
	var terminal bytes.Buffer
	s := &Scanner{term: NewTerminal(WithDefaultOutput(&terminal))}
	streams := []Stream{{
		Address:          "192.0.2.1",
		Port:             554,
		Routes:           []string{"/stream"},
		RouteFound:       true,
		Available:        true,
		CredentialsFound: true,
		Username:         "sample-user",
		Password:         "sample-password",
	}}

	s.PrintStreams(streams)
	if got := terminal.String(); !strings.Contains(got, "rtsp://192.0.2.1:554/stream") ||
		strings.Contains(got, streams[0].Username) || strings.Contains(got, streams[0].Password) {
		t.Fatalf("expected a terminal URL without credentials, got %q", got)
	}

	var output reportWriter
	if err := s.Write(&output, streams); err != nil {
		t.Fatal(err)
	}
	var report []Stream
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report) != 1 || !report[0].CredentialsFound || report[0].Username != "" || report[0].Password != "" {
		t.Fatal("expected blank credential fields and a successful credential check in the report")
	}
	if streams[0].Username != "sample-user" || streams[0].Password != "sample-password" {
		t.Fatal("writing the report modified the original stream")
	}
	if output.closes != 1 {
		t.Fatalf("expected one close, got %d", output.closes)
	}
}

func TestWriteReturnsCloseError(t *testing.T) {
	closeErr := errors.New("test close error")
	output := reportWriter{closeErr: closeErr}
	if err := (&Scanner{}).Write(&output, nil); !errors.Is(err, closeErr) {
		t.Fatalf("expected close error, got %v", err)
	}
}

type reportWriter struct {
	bytes.Buffer
	closes   int
	closeErr error
}

func (w *reportWriter) Close() error {
	w.closes++
	return w.closeErr
}
