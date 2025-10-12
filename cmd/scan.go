package cmd

import (
	"strings"

	"github.com/Ullaakut/nmap/v3"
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

	nmapScanner, err := nmap.NewScanner(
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