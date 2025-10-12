package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	cmd "github.com/devsolux/go-cam/cmd"
)

func parseArguments() error {
	viper.SetEnvPrefix("go-cam")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))

	pflag.StringSliceP("targets", "t", []string{}, "The targets on which to scan for open RTSP streams - required (ex: 172.16.100.0/24)")
	pflag.StringSliceP("ports", "p", []string{"554", "5554", "8554"}, "The ports on which to search for RTSP streams (Default: 554,5554,8554)")
	pflag.StringP("custom-routes", "r", "${GOPATH}/src/github.com/devsolux/go-cam/dictionaries/routes", "Path to a custom routes dictionary (optional)")
	pflag.StringP("custom-credentials", "c", "${GOPATH}/src/github.com/devsolux/go-cam/dictionaries/credentials.json", "Path to a custom credentials JSON dictionary (optional)")
	pflag.StringP("output-file", "o", "", "Output scan results as a JSON file. If not specified, results are not written to a file.")
	pflag.IntP("scan-speed", "s", 4, "The nmap speed preset to use for scanning, lower is stealthier (Default: 4)")
	pflag.DurationP("attack-interval", "I", 0, "The interval between each attack, higher is stealthier e.g., 2000ms (Default: 0ms)")
	pflag.DurationP("timeout", "T", 2000*time.Millisecond, "The timeout to use for attack attempts (Default: 2000ms)")
	pflag.BoolP("debug", "d", false, "Enable debug logs")
	pflag.BoolP("verbose", "v", false, "Enable verbose verbose logs (not recommended)")
	pflag.BoolP("help", "h", false, "Displays this help message")

	viper.AutomaticEnv()
	pflag.Parse()

	if err := viper.BindPFlags(pflag.CommandLine); err != nil {
		return err
	}

	if viper.GetBool("help") {
		pflag.Usage()
		fmt.Println("\nExamples:")
		fmt.Println("\tScan your home network for RTSP streams:\tgo-cam -t 192.168.0.0/24")
		fmt.Println("\tScan a remote camera on a specific port:\tgo-cam -t 172.178.10.14 -p 18554 -s 2")
		fmt.Println("\tScan an unstable remote network:\t\tgo-cam -t 172.178.10.14/24 -s 1 --timeout 10000")
		fmt.Println("\tStealthy scan of a remote network:\t\tgo-cam -t 172.178.10.14/24 -s 1 -I 5000")
		os.Exit(0)
	}

	if len(viper.GetStringSlice("targets")) == 0 {
		pflag.Usage()
		return errors.New("targets (-t, --targets) argument required\n    examples:\n      - 172.16.100.0/24\n      - localhost\n      - 8.8.8.8")
	}

	return nil
}

func main() {
	if err := parseArguments(); err != nil {
		printErr(err)
	}

	opts := []cmd.ScannerOption{
		cmd.WithTargets(viper.GetStringSlice("targets")),
		cmd.WithPorts(viper.GetStringSlice("ports")),
		cmd.WithDebug(viper.GetBool("debug")),
		cmd.WithVerbose(viper.GetBool("verbose")),
		cmd.WithScanSpeed(viper.GetInt("scan-speed")),
		cmd.WithAttackInterval(viper.GetDuration("attack-interval")),
		cmd.WithTimeout(viper.GetDuration("timeout")),
	}

	if cc := strings.TrimSpace(os.ExpandEnv(viper.GetString("custom-credentials"))); cc != "" {
		opts = append(opts, cmd.WithCustomCredentials(cc))
	}
	if cr := strings.TrimSpace(os.ExpandEnv(viper.GetString("custom-routes"))); cr != "" {
		opts = append(opts, cmd.WithCustomRoutes(cr))
	}

	c, err := cmd.New(opts...)
	if err != nil {
		printErr(err)
	}

	scanResult, err := c.Scan()
	if err != nil {
		printErr(err)
	}

	streams, err := c.Attack(scanResult)
	if err != nil {
		printErr(err)
	}

	if path := viper.GetString("output-file"); path != "" {
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
		if err != nil {
			printErr(fmt.Errorf("opening output file %s: %w", path, err))
		}
		defer file.Close()

		if err := c.Write(file, streams); err != nil {
			printErr(fmt.Errorf("writing to output file %s: %w", path, err))
		}
	}

	c.PrintStreams(streams)
}

func printErr(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}