package flags

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/viral32111/apc-ups-exporter/internal/config"
)

const (
	PROJECT_TITLE       = "APC UPS Exporter"
	PROJECT_DESCRIPTION = "A Prometheus exporter for APC UPS devices, via the apcupsd Network Information Server."
	PROJECT_URL         = "https://github.com/viral32111/apc-ups-exporter"
	PROJECT_COPYRIGHT   = "Copyright (C) 2026 viral32111, under the GNU AGPL v3.0 license."
)

const NAME_COLUMN_WIDTH = 27

type usageEntry struct {
	name        string
	description string
	fallback    string
}

func PrintUsage(writer io.Writer) {
	flagEntries := []usageEntry{
		{"-v, --version", "Print version & exit.", ""},
		{"-u, --usage", "Show this usage message & exit.", ""},
	}

	environmentEntries := []usageEntry{
		{"LOG_LEVEL", "Minimum level of logs to print (debug, info, warn, error)", strings.ToLower(config.DEFAULT_LOG_LEVEL.String())},
		{"HTTP_ADDRESS", "IP address to listen for HTTP requests on", config.DEFAULT_HTTP_ADDRESS},
		{"HTTP_PORT", "TCP port to listen for HTTP requests on", strconv.Itoa(config.DEFAULT_HTTP_PORT)},
		{"METRICS_PATH", "HTTP path to expose Prometheus metrics on", config.DEFAULT_METRICS_PATH},
		{"METRICS_GO_BUILTIN", "Whether to include Go runtime & process metrics", strconv.FormatBool(config.DEFAULT_METRICS_GO_BUILTIN)},
		{"NIS_ADDRESS", "IPv4 address of the apcupsd Network Information Server", config.DEFAULT_NIS_ADDRESS},
		{"NIS_PORT", "TCP port of the apcupsd Network Information Server", strconv.Itoa(config.DEFAULT_NIS_PORT)},
		{"METRICS_INTERVAL", "Duration to wait between collecting metrics from the Network Information Server", config.DEFAULT_METRICS_INTERVAL.String()},
	}

	for index := range environmentEntries {
		environmentEntries[index].name = config.ENVIRONMENT_VARIABLE_PREFIX + environmentEntries[index].name
	}

	columnWidth := NAME_COLUMN_WIDTH
	for _, entry := range append(flagEntries, environmentEntries...) {
		columnWidth = max(columnWidth, len(entry.name)+1)
	}

	fmt.Fprintf(writer, "%s - %s\n", PROJECT_TITLE, PROJECT_DESCRIPTION)
	fmt.Fprintf(writer, "  %s\n", PROJECT_URL)
	fmt.Fprintf(writer, "\n")

	fmt.Fprintf(writer, "Usage:\n")
	fmt.Fprintf(writer, "  %s [flags]\n", os.Args[0])
	fmt.Fprintf(writer, "\n")

	fmt.Fprintf(writer, "Flags:\n")
	for _, entry := range flagEntries {
		fmt.Fprintf(writer, "  %-*s%s\n", columnWidth, entry.name, entry.description)
	}
	fmt.Fprintf(writer, "\n")

	fmt.Fprintf(writer, "Environment variables:\n")
	for _, entry := range environmentEntries {
		fmt.Fprintf(writer, "  %-*s%s (default: '%s')\n", columnWidth, entry.name, entry.description, entry.fallback)
	}
	fmt.Fprintf(writer, "\n")

	fmt.Fprintf(writer, "%s\n", PROJECT_COPYRIGHT)
}
