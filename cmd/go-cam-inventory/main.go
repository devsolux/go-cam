package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	curl "github.com/Ullaakut/go-curl"
)

var version = "dev"

var dnsLabel = regexp.MustCompile(`(?i)^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

type result struct {
	Endpoint  string `json:"endpoint"`
	Reachable bool   `json:"reachable"`
	Error     string `json:"error,omitempty"`
}

func main() {
	flag.Usage = func() {
		_, _ = fmt.Fprintln(flag.CommandLine.Output(), "Usage: go-cam-inventory [options] host:port [host:port ...]")
		_, _ = fmt.Fprintln(flag.CommandLine.Output(), "Check TCP reachability for explicitly listed RTSP endpoints.")
		flag.PrintDefaults()
	}
	timeout := flag.Duration("timeout", 2*time.Second, "connection timeout per endpoint")
	showVersion := flag.Bool("version", false, "print the inventory CLI and libcurl versions")
	flag.Parse()

	if *showVersion {
		fmt.Printf("go-cam-inventory %s (%s)\n", version, curl.Version())
		return
	}
	if err := inventory(os.Stdout, flag.Args(), *timeout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func inventory(w io.Writer, args []string, timeout time.Duration) error {
	if len(args) == 0 {
		return errors.New("supply at least one host:port endpoint (see -help)")
	}
	if timeout < time.Millisecond || timeout > time.Minute {
		return errors.New("timeout must be between 1ms and 1m")
	}
	endpoints := make([]string, len(args))
	for i, arg := range args {
		endpoint, err := parseEndpoint(arg)
		if err != nil {
			return fmt.Errorf("endpoint %d: %w", i+1, err)
		}
		endpoints[i] = endpoint
	}

	if err := curl.GlobalInit(curl.GLOBAL_ALL); err != nil {
		return fmt.Errorf("initializing libcurl: %w", err)
	}
	defer curl.GlobalCleanup()

	results := make([]result, 0, len(endpoints))
	for _, endpoint := range endpoints {
		connection, err := checkConnection(endpoint, timeout)
		if err != nil {
			return err
		}
		results = append(results, connection)
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(results); err != nil {
		return fmt.Errorf("writing inventory: %w", err)
	}
	return nil
}

func parseEndpoint(value string) (string, error) {
	host, port, err := net.SplitHostPort(value)
	if err != nil {
		return "", errors.New("expected host:port or [IPv6]:port")
	}
	portNumber, err := strconv.ParseUint(port, 10, 16)
	if err != nil || portNumber == 0 {
		return "", errors.New("port must be a number between 1 and 65535")
	}
	if address, err := netip.ParseAddr(host); err != nil || address.Zone() != "" {
		for label := range strings.SplitSeq(strings.TrimSuffix(host, "."), ".") {
			if !dnsLabel.MatchString(label) {
				return "", errors.New("invalid hostname")
			}
		}
	}
	return net.JoinHostPort(host, strconv.FormatUint(portNumber, 10)), nil
}

func checkConnection(endpoint string, timeout time.Duration) (result, error) {
	connection := result{Endpoint: endpoint}
	handle := curl.EasyInit()
	if handle == nil {
		return connection, errors.New("allocating libcurl handle")
	}
	defer handle.Cleanup()

	// libcurl uses the URL only to open the TCP connection. Connect-only mode
	// sends no HTTP or RTSP request, and the empty proxy setting disables proxies.
	address := url.URL{Scheme: "http", Host: endpoint}
	options := []struct {
		key   int
		value any
	}{
		{curl.OPT_URL, address.String()},
		{curl.OPT_PROXY, ""},
		{curl.OPT_CONNECT_ONLY, true},
		{curl.OPT_NOSIGNAL, true},
		{curl.OPT_TIMEOUT_MS, int(timeout.Milliseconds())},
	}
	for _, option := range options {
		if err := handle.Setopt(option.key, option.value); err != nil {
			return connection, fmt.Errorf("configuring libcurl for %s: %w", endpoint, err)
		}
	}
	if err := handle.Perform(); err != nil {
		connection.Error = err.Error()
		return connection, nil
	}
	connection.Reachable = true
	return connection, nil
}
