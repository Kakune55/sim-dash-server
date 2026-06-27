package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	if len(os.Args) != 2 {
		printUsage(os.Stderr)
		os.Exit(2)
	}

	switch os.Args[1] {
	case "s":
		if err := runServer(); err != nil {
			log.Printf("server stopped: %v", err)
			os.Exit(1)
		}
	case "hook":
		if err := runHook(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "sim-dash hook: %v\n", err)
			os.Exit(1)
		}
	case internalQuotaRefreshCommand:
		if err := runQuotaRefresh(); err != nil {
			os.Exit(1)
		}
	default:
		printUsage(os.Stderr)
		os.Exit(2)
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage:")
	fmt.Fprintln(w, "  sim-dash-server s")
	fmt.Fprintln(w, "  sim-dash-server hook")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "environment:")
	fmt.Fprintln(w, "  SIM_DASH_PORT       serial port, for example COM9")
	fmt.Fprintln(w, "  SIM_DASH_BAUD       baud rate, default 115200")
	fmt.Fprintln(w, "  SIM_DASH_STATE_FILE shared state file path")
	fmt.Fprintln(w, "  SIM_DASH_RATE_LIMIT_ID app-server rate-limit bucket id, default codex")
	fmt.Fprintln(w, "  SIM_DASH_APP_SERVER_TIMEOUT_SECONDS app-server query timeout, default 4")
	fmt.Fprintln(w, "  SIM_DASH_LOG_FILE   optional server log file")
	fmt.Fprintln(w, "  SIM_DASH_STATE_MAX_AGE_SECONDS stale state timeout, default 300")
	fmt.Fprintln(w, "  SIM_DASH_DISPLAY_BRIGHTNESS LED brightness 0-255, default 16")
	fmt.Fprintln(w, "  SIM_DASH_METER_SMOOTH_MS meter smoothing duration, default 450")
	fmt.Fprintln(w, "  SIM_DASH_DEVICE_SLEEP_TIMEOUT_SECONDS firmware soft sleep timeout, default 180")
	fmt.Fprintf(w, "  SIM_DASH_CONFIG     config file path, default %s\n", defaultConfigPath())
}

func init() {
	flag.CommandLine.SetOutput(io.Discard)
}
