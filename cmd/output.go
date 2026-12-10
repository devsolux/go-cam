// output.go
package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	curl "github.com/Ullaakut/go-curl"
)

// PrintStreams prints information on each stream.
func (s *Scanner) PrintStreams(streams []Stream) {
	if len(streams) == 0 {
		s.term.Infof("%s No streams were found. Please make sure that your target is on an accessible network.\n", Failure(SymbolCross))
		return
	}

	success := 0
	for _, stream := range streams {
		if stream.Available {
			rtspURL := "rtsp://" + streamEndpoint(stream) + "/" + strings.TrimPrefix(stream.Route(), "/")
			s.term.Infof("%s\tDevice RTSP URL:\t%s\n", Success(SymbolRightTriangle), Link(rtspURL))
			s.term.Infof("\tAvailable:\t\t%s\n", Success(Success(SymbolCheck)))
			success++
		} else {
			s.term.Infof("%s\tAdmin panel URL:\t%s You can use this URL to try attacking the camera's admin panel instead.\n", Failure(SymbolCross), Link(GetCameraAdminPanelURL(stream)))
			s.term.Infof("\tAvailable:\t\t%s\n", Failure(SymbolCross))
		}

		if len(stream.Device) > 0 {
			s.term.Infof("\tDevice model:\t\t%s\n", stream.Device)
		}

		s.term.Infof("\tIP address:\t\t%s\n", stream.Address)
		s.term.Infof("\tRTSP port:\t\t%d\n", stream.Port)

		switch stream.AuthenticationType {
		case curl.AUTH_NONE:
			s.term.Infoln("\tThis camera does not require authentication")
		case curl.AUTH_BASIC:
			s.term.Infoln("\tAuth type:\t\tbasic")
		case curl.AUTH_DIGEST:
			s.term.Infoln("\tAuth type:\t\tdigest")
		default:
			s.term.Infoln("\tAuth type:\t\tunknown")
		}

		if stream.CredentialsFound {
			s.term.Infof("\tCredentials found:\t%s\n", Success("yes"))
		} else {
			s.term.Infof("\tCredentials found:\t%s\n", Failure("no"))
		}

		s.term.Infoln("\tRTSP routes:")
		if stream.RouteFound {
			for _, route := range stream.Routes {
				s.term.Infoln(Success("\t\t\t\t/" + route))
			}
		} else {
			s.term.Infof("\t\t\t\t%s\n", Failure("not found"))
		}

		s.term.Infoln()
	}

	if success > 1 {
		s.term.Infof("%s Successful attack: %s devices were accessed\n", Success(Success(SymbolCheck)), Success(success))
	} else if success == 1 {
		s.term.Infof("%s Successful attack: %s device was accessed\n", Success(Success(SymbolCheck)), Success("one"))
	} else {
		s.term.Infof("%s Streams were found but none were accessed. They are most likely configured with secure credentials and routes. You can try adding entries to the dictionary or generating your own in order to attempt a bruteforce attack on the cameras.\n", Failure(SymbolCross))
	}
}

// Write writes a JSON report with blank credential fields and closes the writer.
func (s *Scanner) Write(wc io.WriteCloser, streams []Stream) (err error) {
	if wc == nil {
		return nil
	}
	defer func() {
		if closeErr := wc.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("closing report: %w", closeErr))
		}
	}()

	report := slices.Clone(streams)
	for i := range report {
		report[i].Username = ""
		report[i].Password = ""
	}

	encoder := json.NewEncoder(wc)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		return fmt.Errorf("writing report: %w", err)
	}
	return nil
}
