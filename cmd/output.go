// output.go
package cmd

import (
	"encoding/json"
	"fmt"
	"io"

	curl "github.com/Ullaakut/go-curl"
	"github.com/fatih/color"
)

var (
	// Success colors a message in bold green to represent success.
	Success = color.New(color.FgGreen, color.Bold).SprintFunc()

	// Failure colors a message in bold red to represent failure.
	Failure = color.New(color.FgRed, color.Bold).SprintFunc()

	// Trace colors a message in faint white (usually rendered in gray)
	// to represent an output of low importance for the user.
	Trace = color.New(color.FgHiWhite, color.Faint).SprintFunc()

	// Important colors a message in bold to represent an important information.
	Important = color.New(color.Bold).SprintFunc()

	// Link colors a message in underlined blue to represent a clickable link.
	Link = color.New(color.FgBlue, color.Underline).SprintFunc()
)

const (
	// Check displays ✔
	SymbolCheck = "\xe2\x9c\x94"

	// Cross displays ✖
	SymbolCross = "\xe2\x9c\x96"

	// LeftArrow displays ❮
	SymbolLeftArrow = "\xe2\x9d\xae"

	// RightArrow displays ❯
	SymbolRightArrow = "\xe2\x9d\xaf"

	// LeftTriangle displays ◀
	SymbolLeftTriangle = "\xe2\x97\x80"

	// RightTriangle displays ▶
	SymbolRightTriangle = "\xe2\x96\xb6"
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
			s.term.Infof("%s\tDevice RTSP URL:\t%s\n", Success(SymbolRightTriangle), Link(GetCameraRTSPURL(stream)))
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
			s.term.Infof("\tUsername:\t\t%s\n", Success(stream.Username))
			s.term.Infof("\tPassword:\t\t%s\n", Success(stream.Password))
		} else {
			s.term.Infof("\tUsername:\t\t%s\n", Failure("not found"))
			s.term.Infof("\tPassword:\t\t%s\n", Failure("not found"))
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

// Write writes the streams as pretty-printed JSON to the provided writer.
func (s *Scanner) Write(wc io.WriteCloser, streams []Stream) error {
	if wc == nil {
		return nil
	}
	defer wc.Close()

	jsonData, err := json.MarshalIndent(streams, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling results: %w", err)
	}

	if _, err = wc.Write(append(jsonData, '\n')); err != nil {
		return fmt.Errorf("writing results to file: %w", err)
	}
	return nil
}