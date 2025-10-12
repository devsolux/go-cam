package cmd

import (
	"context"
	"strings"
	"time"

	nmap "github.com/Ullaakut/nmap/v3"
)

// Scan scans the target networks and tries to find RTSP streams within them.
//
// targets can be:
//   - a subnet (e.g.: 172.16.100.0/24)
//   - an IP (e.g.: 172.16.100.10)
//   - a hostname (e.g.: localhost)
//   - a range of IPs (e.g.: 172.16.100.10-20)
//
// ports can be:
//   - one or multiple ports and port ranges separated by commas (e.g.: 554,8554-8560,18554-28554)
func (s *Scanner) Scan() ([]Stream, error) {
	s.term.StartStep("Scanning the network")

	// Build nmap options, joining ports into a single string if provided.
	opts := []nmap.Option{
		nmap.WithTargets(s.targets...),
		nmap.WithServiceInfo(),
		nmap.WithTimingTemplate(timingFromInt(s.scanSpeed)),
	}
	if len(s.ports) > 0 {
		portsOpt := strings.Join(s.ports, ",")
		opts = append(opts, nmap.WithPorts(portsOpt))
	}

	// Context with timeout (use s.timeout if set, otherwise default to 5 minutes).
	timeout := s.timeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	nmapScanner, err := nmap.NewScanner(ctx, opts...)
	if err != nil {
		return nil, s.term.FailStepf("unable to create network scanner: %v", err)
	}

	return s.scan(nmapScanner)
}

// scanRunner is a minimal local interface to avoid relying on upstream interfaces.
type scanRunner interface {
	Run() (*nmap.Run, []string, error)
}

func (s *Scanner) scan(r scanRunner) ([]Stream, error) {
	results, warnings, err := r.Run()
	for _, w := range warnings {
		s.term.Infoln("[Nmap Warning]", w)
	}
	if err != nil {
		return nil, s.term.FailStepf("error while scanning network: %v", err)
	}

	var streams []Stream
	for _, host := range results.Hosts {
		// If host has no addresses or ports, skip.
		if len(host.Addresses) == 0 || len(host.Ports) == 0 {
			continue
		}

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
	switch i {
	case 0:
		return nmap.TimingParanoid // T0
	case 1:
		return nmap.TimingSneaky // T1
	case 2:
		return nmap.TimingPolite // T2
	case 3:
		return nmap.TimingNormal // T3
	case 4:
		return nmap.TimingAggressive // T4
	default:
		return nmap.TimingInsane // T5
	}
}