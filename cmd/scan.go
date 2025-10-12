package cmd

import (
	"context"
	"strings"
	"time"

	nmap "github.com/Ullaakut/nmap/v3"
)

// Scan scans the target networks and tries to find RTSP streams within them.
func (s *Scanner) Scan() ([]Stream, error) {
	s.term.StartStep("Scanning the network")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	nmapScanner, err := nmap.NewScanner(
		ctx,
		nmap.WithTargets(s.targets...),
		nmap.WithPorts(s.ports...),
		nmap.WithServiceInfo(),
		nmap.WithTimingTemplate(timingFromInt(s.scanSpeed)),
	)
	if err != nil {
		return nil, s.term.FailStepf("unable to create network scanner: %v", err)
	}

	return s.scan(nmapScanner)
}

// scanRunner is a minimal local interface to avoid relying on upstream interfaces.
type scanRunner interface {
	Run() (*nmap.Run, *string, error)
}

func (s *Scanner) scan(r scanRunner) ([]Stream, error) {
	results, warnings, err := r.Run()

	if warnings != nil && len(*warnings) > 0 {
		for _, line := range strings.Split(strings.TrimSpace(*warnings), "\n") {
			if strings.TrimSpace(line) != "" {
				s.term.Infoln("[Nmap Warning]", line)
			}
		}
	}

	if err != nil {
		return nil, s.term.FailStepf("error while scanning network: %v", err)
	}

	var streams []Stream

	for _, host := range results.Hosts {
		for _, port := range host.Ports {
			// Only keep open ports
			if port.State.State != "open" {
				continue
			}

			// Match RTSP service name, case-insensitive
			if !strings.Contains(strings.ToLower(port.Service.Name), "rtsp") {
				continue
			}

			for _, addr := range host.Addresses {
				// Keep only IP addresses (ignore MAC, etc.)
				if addr.AddrType != "ipv4" && addr.AddrType != "ipv6" {
					continue
				}

				streams = append(streams, Stream{
					Device:  port.Service.Product,
					Address: addr.Addr,
					Port:    port.ID,
				})
			}
		}
	}

	s.term.Debugf("Found %d RTSP streams\n", len(streams))
	s.term.EndStep()

	return streams, nil
}

func timingFromInt(i int) nmap.Timing {
	// Clamp to Nmap timing template range [0..5]
	if i < 0 {
		i = 0
	}
	if i > 5 {
		i = 5
	}
	return nmap.Timing(i)
}