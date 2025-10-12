// scanner.go
package cmd

import (
	"fmt"
	"os"
	"time"

	curl "github.com/Ullaakut/go-curl"
)

const (
	defaultCredentialDictionaryPath = "${GOPATH}/src/github.com/devsolux/go-cam/dictionaries/credentials.json"
	defaultRouteDictionaryPath      = "${GOPATH}/src/github.com/devsolux/go-cam/dictionaries/routes"
)

// Scanner represents a scanner. It scans a network and
// attacks all streams found to get their RTSP credentials.
type Scanner struct {
	curl Curler
	term *Terminal

	targets                  []string
	ports                    []string
	debug                    bool
	verbose                  bool
	scanSpeed                int
	attackInterval           time.Duration
	timeout                  time.Duration
	credentialDictionaryPath string
	routeDictionaryPath      string

	credentials Credentials
	routes      Routes
}

// New creates a new Cameradar Scanner and applies the given options.
func New(options ...func(*Scanner)) (*Scanner, error) {
	if err := curl.GlobalInit(curl.GLOBAL_ALL); err != nil {
		return nil, fmt.Errorf("unable to initialize curl library: %w", err)
	}

	handle := curl.EasyInit()
	if handle == nil {
		return nil, fmt.Errorf("unable to initialize curl handle")
	}

	scanner := &Scanner{
		curl:                     &Curl{CURL: handle},
		credentialDictionaryPath: defaultCredentialDictionaryPath,
		routeDictionaryPath:      defaultRouteDictionaryPath,
	}

	for _, option := range options {
		if option != nil {
			option(scanner)
		}
	}

	gopath := os.Getenv("GOPATH")
	if gopath == "" &&
		scanner.credentialDictionaryPath == defaultCredentialDictionaryPath &&
		scanner.routeDictionaryPath == defaultRouteDictionaryPath {
		Errorln("No $GOPATH was found.\nDictionaries may not be loaded properly, please set your $GOPATH to use the default dictionaries.")
	}

	scanner.credentialDictionaryPath = os.ExpandEnv(scanner.credentialDictionaryPath)
	scanner.routeDictionaryPath = os.ExpandEnv(scanner.routeDictionaryPath)

	scanner.term = NewTerminal(
		WithDebugs(scanner.debug),
	)

	if err := scanner.LoadTargets(); err != nil {
		return nil, fmt.Errorf("unable to parse target file: %w", err)
	}

	scanner.term.Infof("Loading credentials...")
	if err := scanner.LoadCredentials(); err != nil {
		scanner.term.Errorf("unable to load credentials dictionary: %v\n", err)
		return nil, err
	}
	scanner.term.Infoln("Loaded credentials")

	scanner.term.Infof("Loading routes...")
	if err := scanner.LoadRoutes(); err != nil {
		scanner.term.Errorf("unable to load routes dictionary: %v\n", err)
		return nil, err
	}
	scanner.term.Infoln("Loaded routes")

	return scanner, nil
}

// WithTargets specifies the targets to scan and attack.
func WithTargets(targets []string) func(s *Scanner) {
	return func(s *Scanner) {
		s.targets = targets
	}
}

// WithPorts specifies the ports to scan and attack.
func WithPorts(ports []string) func(s *Scanner) {
	return func(s *Scanner) {
		s.ports = ports
	}
}

// WithDebug specifies whether or not to enable debug logs.
func WithDebug(debug bool) func(s *Scanner) {
	return func(s *Scanner) {
		s.debug = debug
	}
}

// WithVerbose specifies whether or not to enable verbose logs.
func WithVerbose(verbose bool) func(s *Scanner) {
	return func(s *Scanner) {
		s.verbose = verbose
	}
}

// WithCustomCredentials specifies a custom credential dictionary
// to use for the attacks.
func WithCustomCredentials(dictionaryPath string) func(s *Scanner) {
	return func(s *Scanner) {
		s.credentialDictionaryPath = dictionaryPath
	}
}

// WithCustomRoutes specifies a custom route dictionary to use for the attacks.
func WithCustomRoutes(dictionaryPath string) func(s *Scanner) {
	return func(s *Scanner) {
		s.routeDictionaryPath = dictionaryPath
	}
}

// WithScanSpeed specifies the speed at which the scan should be executed.
func WithScanSpeed(speed int) func(s *Scanner) {
	return func(s *Scanner) {
		s.scanSpeed = speed
	}
}

// WithAttackInterval specifies the interval between attack attempts.
func WithAttackInterval(interval time.Duration) func(s *Scanner) {
	return func(s *Scanner) {
		s.attackInterval = interval
	}
}

// WithTimeout specifies the attack request timeout duration.
func WithTimeout(timeout time.Duration) func(s *Scanner) {
	return func(s *Scanner) {
		s.timeout = timeout
	}
}