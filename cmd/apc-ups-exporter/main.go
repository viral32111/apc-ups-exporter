package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/sync/errgroup"

	"github.com/viral32111/apc-ups-exporter/internal/config"
	"github.com/viral32111/apc-ups-exporter/internal/flags"
	"github.com/viral32111/apc-ups-exporter/internal/log"
	"github.com/viral32111/apc-ups-exporter/internal/metrics"
	"github.com/viral32111/apc-ups-exporter/internal/nis"
	"github.com/viral32111/apc-ups-exporter/internal/server"
)

// -ldflags="-X main.VERSION=X.X.X"
var VERSION = "0.0.0"

const NIS_TIMEOUT = 5 * time.Second

func formatDate(date time.Time) string {
	if date.IsZero() {
		return ""
	}

	return date.Format(time.DateOnly)
}

// Updates the metrics with the latest status from the NIS
func updateMetrics(nisAddress net.IP, nisPort int) error {
	// Create an empty structure
	var networkInformationServer nis.Client

	// Connect to the server
	connectError := networkInformationServer.Connect(nisAddress, nisPort, NIS_TIMEOUT)
	if connectError != nil {
		return fmt.Errorf("Failed to connect to the Network Information Server: %w", connectError)
	}
	defer networkInformationServer.Disconnect()
	slog.Debug("Connected to the Network Information Server", "address", nisAddress.String(), "port", nisPort)

	// Fetch the status from the server
	status, statusError := networkInformationServer.FetchStatus()
	if statusError != nil {
		return fmt.Errorf("Failed to fetch status from the Network Information Server: %w", statusError)
	}
	slog.Debug("Fetched status from the Network Information Server")

	identity := []string{
		status.UPS.Name,
		status.UPS.ModelName,
		status.UPS.SerialNumber,
		status.Daemon.SystemName,
	}

	// Update status metric
	statusLabels := append(append([]string{}, identity...),
		status.UPS.FirmwareRevision,
		status.Daemon.Version,
		status.Daemon.Driver,
		status.Daemon.Configuration.ManagementCable,
		status.Daemon.Configuration.OperatingMode,
		status.UPS.LineVoltageFluctuationSensitivity,
		formatDate(status.UPS.ManufacturedAt),
		formatDate(status.UPS.Battery.LastReplacementDate),
	)
	metrics.Status.Reset()
	switch status.UPS.StatusText {
	case "ONLINE":
		metrics.Status.WithLabelValues(statusLabels...).Set(1)
	case "ONBATT":
		metrics.Status.WithLabelValues(statusLabels...).Set(2)
	default:
		metrics.Status.WithLabelValues(statusLabels...).Set(-1)
	}
	slog.Debug("Updated the status metric")

	// Update temperature metric
	metrics.Temperature.WithLabelValues(identity...).Set(status.UPS.Temperature)
	slog.Debug("Updated the temperature metric")

	// Update power metrics
	metrics.PowerInputExpectVoltage.WithLabelValues(identity...).Set(status.UPS.Expect.MainsInputVoltage)
	metrics.PowerOutputWattage.WithLabelValues(identity...).Set(status.UPS.Expect.PowerOutputWattage)
	metrics.PowerLineVoltage.WithLabelValues(identity...).Set(status.UPS.LineVoltage)
	metrics.PowerMaximumLineVoltage.WithLabelValues(identity...).Set(status.UPS.MaximumLineVoltage)
	metrics.PowerMinimumLineVoltage.WithLabelValues(identity...).Set(status.UPS.MinimumLineVoltage)
	metrics.PowerLineFrequency.WithLabelValues(identity...).Set(status.UPS.LineFrequency)
	metrics.PowerOutputVoltage.WithLabelValues(identity...).Set(status.UPS.OutputVoltage)
	metrics.PowerLoadPercent.WithLabelValues(identity...).Set(status.UPS.LoadPercent)
	slog.Debug("Updated the power metrics")

	// Update battery metrics
	metrics.BatteryExpectVoltage.WithLabelValues(identity...).Set(status.UPS.Expect.BatteryOutputVoltage)
	metrics.BatteryActualVoltage.WithLabelValues(identity...).Set(status.UPS.Battery.OutputVoltage)
	metrics.BatteryTimeSpentLatestSeconds.WithLabelValues(identity...).Set(status.Daemon.Battery.TimeSpent.Current)
	metrics.BatteryTimeSpentTotalSeconds.WithLabelValues(identity...).Set(status.Daemon.Battery.TimeSpent.Total)
	metrics.BatteryRemainingChargePercent.WithLabelValues(identity...).Set(status.UPS.Battery.ChargePercent)
	metrics.BatteryRemainingTimeMinutes.WithLabelValues(identity...).Set(status.UPS.Battery.RemainingRuntimeMinutes)
	metrics.BatteryLowThreshold.WithLabelValues(identity...).Set(status.UPS.Battery.LowBatterySignalThreshold)
	metrics.BatteryCount.WithLabelValues(identity...).Set(status.UPS.Battery.ExternalCount)
	slog.Debug("Updated the battery metrics")

	// Update daemon metrics
	metrics.DaemonRemainingChargePercent.WithLabelValues(identity...).Set(status.Daemon.Configuration.MinimumBatteryChargePercent)
	metrics.DaemonRemainingTimeMinutes.WithLabelValues(identity...).Set(status.Daemon.Configuration.MinimumBatteryRemainingRuntimeMinutes)
	metrics.DaemonTimeoutMinutes.WithLabelValues(identity...).Set(status.Daemon.Configuration.MaximumTimeoutMinutes)
	metrics.DaemonTransferCount.WithLabelValues(identity...).Set(status.Daemon.Battery.Transfer.Total)
	metrics.DaemonStartTimestamp.WithLabelValues(identity...).Set(float64(status.Daemon.StartupTime.Unix()))
	slog.Debug("Updated the daemon metrics")

	// Disconnect message for clarity, this is actually done by the defer statement
	slog.Debug("Disconnected from the Network Information Server")

	return nil

	/*
		// Daemon
		fmt.Printf( "Daemon Hostname: '%s'\n", status.Daemon.Hostname )
		fmt.Printf( "Daemon Version: '%s'\n", status.Daemon.Version )
		fmt.Printf( "Daemon Mode: '%s'\n", status.Daemon.Mode )
		fmt.Println()

		// Configuration
		fmt.Printf( "Configured Minimum Battery Charge: %d %%\n", status.Daemon.Configuration.MinimumBatteryCharge )
		fmt.Printf( "Configured Minimum Battery Time Left: %d minutes\n", status.Daemon.Configuration.MinimumBatteryTimeLeft )
		fmt.Printf( "Configured Maximum Timeout: %d minutes\n", status.Daemon.Configuration.MaximumTimeout )
		fmt.Println()

		// Information
		fmt.Printf( "Name: '%s'\n", status.Name )
		fmt.Printf( "Model: '%s'\n", status.Model )
		fmt.Printf( "Firmware Version: '%s'\n", status.Firmware )
		fmt.Printf( "Serial Number: '%s'\n", status.Serial )
		fmt.Println()

		// Management
		fmt.Printf( "Management Cable: '%s'\n", status.Management.Cable )
		fmt.Printf( "Management Driver: '%s'\n", status.Management.Driver )
		fmt.Println()

		// Status
		fmt.Printf( "Status: '%s' (%d)\n", status.Status, status.StatusFlag )
		fmt.Printf( "Startup Time: %s\n", status.Daemon.StartupTime.Format( "2006-01-02 15:04:05" ) )
		fmt.Println()

		// Load
		fmt.Printf( "Current Load: %.1f %%\n", status.LoadPercent )
		fmt.Printf( "Maximum Load: %d watts\n", status.NormalPowerOutputWattage )
		fmt.Printf( "Line Voltage: %.1f volts (Expected: %.1f volts)\n", status.LineVoltage, status.NormalInputVoltage )

		// Battery
		fmt.Printf( "Battery Charge: %.1f %%\n", status.Battery.Charge )
		fmt.Printf( "Battery Time Left: %.1f minutes\n", status.Battery.TimeLeft )
		fmt.Printf( "Battery Output: %.1f volts (Expected: %.1f volts)\n", status.Battery.Voltage, status.NormalBatteryVoltage )
		fmt.Printf( "Battery Last Replaced: %s\n", status.Battery.LastReplacementDate.Format( "2006-01-02" ) )
		fmt.Println()

		// Sensitivity
		fmt.Printf( "Sensitivity: '%s'\n", status.Sensitivity )
		fmt.Println()

		// Transfer Voltage
		fmt.Printf( "Low Transfer: %.1f volts\n", status.LowTransferVoltage )
		fmt.Printf( "High Transfer: %.1f volts\n", status.HighTransferVoltage )
		fmt.Println()

		// Alarm
		fmt.Printf( "Alarm Interval: %d seconds\n", status.AlarmDelayInterval )
		fmt.Println()

		// Transfer to battery
		fmt.Printf( "Total Transfers: %d\n", status.Daemon.Transfer.Count )
		fmt.Printf( "Last Transfer Reason: '%s'\n", status.Daemon.Transfer.LastReason )
		fmt.Println()

		// Battery time
		fmt.Printf( "Time On Battery: %d seconds\n", status.TimeOnBattery )
		fmt.Printf( "Total Time On Battery: %d seconds\n", status.TotalTimeOnBattery )
		fmt.Println()

		// Self-test
		fmt.Printf( "Last Self-Test Result: '%s'\n", status.SelfTestResult )
	*/

}

func main() {
	isLocalDevelopment := VERSION == "0.0.0"

	/***********************/

	flagResult := flags.Parse()

	if flagResult.Version {
		fmt.Println(VERSION)
		os.Exit(0)
	}

	if flagResult.Usage {
		flags.PrintUsage(os.Stdout)
		os.Exit(0)
	}

	/***********************/

	godotenv.Load()

	config, err := config.GetConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to load configuration: %s\n", err)
		os.Exit(1)
	}

	/***********************/

	logger := log.NewLogger(config.LogLevel, isLocalDevelopment)

	logger.Info("Hello World", "version", VERSION)

	/***********************/

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	group, ctx := errgroup.WithContext(ctx)

	/***********************/

	httpServer, err := server.New(config)
	if err != nil {
		logger.Error("Unable to create HTTP server", "error", err)
		os.Exit(1)
	}

	prometheusRegistry := metrics.NewRegistry(config.MetricsGoBuiltin)
	metrics.Register(prometheusRegistry)

	// Serve metrics on the configured path
	httpServer.HTTPMultiplexer.Handle(config.MetricsPath, metrics.Handler(prometheusRegistry))

	// Start HTTP server in the background
	group.Go(func() error {
		listenAddress := fmt.Sprintf("%s:%d", config.HTTPAddress, config.HTTPPort)
		if err := httpServer.Start(ctx, listenAddress); err != nil {
			return fmt.Errorf("HTTP server error: %w", err)
		}

		return nil
	})

	/***********************/

	group.Go(func() error {
		logger.Info("Collecting metrics from the Network Information Server", "address", config.NISAddress.String(), "port", config.NISPort, "interval", config.MetricsInterval.String())

		// Fire immediately, don't wait for the first tick
		if err := updateMetrics(config.NISAddress, config.NISPort); err != nil {
			logger.Warn("Failed to update metrics", "error", err)
		}

		ticker := time.NewTicker(config.MetricsInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if err := updateMetrics(config.NISAddress, config.NISPort); err != nil {
					logger.Warn("Failed to update metrics", "error", err)
				}

			case <-ctx.Done():
				logger.Info("Stopped collecting metrics from the Network Information Server")
				return nil
			}
		}
	})

	/***********************/

	if err := group.Wait(); err != nil {
		logger.Error("Error in execution group", "error", err)
		os.Exit(1)
	}
}
