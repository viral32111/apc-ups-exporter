package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

const (
	METRICS_NAMESPACE = "apcups"
)

var (
	IDENTITY_LABELS = []string{"name", "model", "serial", "hostname"}
	STATUS_LABELS   = append(append([]string{}, IDENTITY_LABELS...), "firmware", "version", "driver", "cable", "mode", "sense", "manufactured", "battery_replaced")
)

var (
	// Status (as number) - STATUS
	Status = newGauge("", "status", "The current status.", STATUS_LABELS)

	// Current internal temperature (as celsius) - ITEMP - SmartUPS X 3000
	Temperature = NewGauge("", "temperature_celsius", "The current internal temperature of the UPS.")

	// Expected power input (as voltage) - NOMPOWER
	PowerInputExpectVoltage = NewGauge("power", "input_expect_voltage", "The expected input voltage.")

	// Maximum power output (as wattage) - NOMPOWER
	PowerOutputWattage = NewGauge("power", "output_maximum_wattage", "The maximum power the UPS can output.")

	// Current line voltage (as voltage) - LINEV
	PowerLineVoltage = NewGauge("power", "line_voltage", "The current line voltage as returned by the UPS.")

	// Maximum line voltage (as voltage) - MAXLINEV - SmartUPS X 3000
	PowerMaximumLineVoltage = NewGauge("power", "line_maximum_voltage", "The maximum line voltage as returned by the UPS.")

	// Minimum line voltage (as voltage) - MINLINEV - SmartUPS X 3000
	PowerMinimumLineVoltage = NewGauge("power", "line_minimum_voltage", "The minimum line voltage as returned by the UPS.")

	// Current line frequency (as hertz) - LINEFREQ - SmartUPS X 3000
	PowerLineFrequency = NewGauge("power", "line_frequency_hertz", "The current line frequency as returned by the UPS.")

	// Current output voltage (as voltage) - OUTPUTV - SmartUPS X 3000
	PowerOutputVoltage = NewGauge("power", "output_voltage", "The current output voltage as returned by the UPS.")

	// Current load capacity (as percentage) - LOADPCT
	PowerLoadPercent = NewGauge("power", "load_percent", "The current load capacity as estimated by the UPS, as a percentage.")

	// Expected power output of the battery (as voltage) - NOMBATTV
	BatteryExpectVoltage = NewGauge("battery", "output_expect_voltage", "The expected output voltage of the battery.")

	// Actual power output of the battery (as voltage) - BATTV
	BatteryActualVoltage = NewGauge("battery", "output_actual_voltage", "The actual output voltage of the battery.")

	// Latest time spent on battery (in seconds) - TONBATT
	BatteryTimeSpentLatestSeconds = NewGauge("battery", "time_spent_latest_seconds", "The latest time spent on battery.")

	// Total time spent on battery (in seconds) - CUMONBATT
	BatteryTimeSpentTotalSeconds = NewGauge("battery", "time_spent_total_seconds", "The total time spent on battery.")

	// Remaining charge of the battery (as percentage) - BCHARGE
	BatteryRemainingChargePercent = NewGauge("battery", "remaining_charge_percent", "The remaining charge on the battery, as a percentage.")

	// Remaining time of the battery (in minutes) - TIMELEFT
	BatteryRemainingTimeMinutes = NewGauge("battery", "remaining_time_minutes", "The remaining runtime left on the battery as estimated by the UPS, in minutes.")

	// Low battery threshold (in minutes) - DLOWBATT - SmartUPS X 3000
	BatteryLowThreshold = NewGauge("battery", "low_threshold_minutes", "The low battery threshold, in minutes.")

	// Number of external batteries - EXTBATTS - SmartUPS X 3000
	BatteryCount = NewGauge("battery", "count", "The number of external batteries in the UPS.")

	// Configured minimum battery charge (as percentage) - MBATTCHG
	DaemonRemainingChargePercent = NewGauge("daemon", "remaining_charge_percent", "The configured minimum remaining charge on the battery to trigger a system shutdown, as a percentage.")

	// Configured minimum battery remaining time (in minutes) - MINTIMEL
	DaemonRemainingTimeMinutes = NewGauge("daemon", "remaining_time_minutes", "The configured minimum remaining runtime left on the battery to trigger a system shutdown, in minutes.")

	// Configured maximum timeout (in minutes) - MAXTIME
	DaemonTimeoutMinutes = NewGauge("daemon", "timeout_minutes", "The configured maximum time running on the battery to trigger a system shutdown, in minutes.")

	// Number of transfers to battery - NUMXFERS
	DaemonTransferCount = NewGauge("daemon", "transfer_count", "The number of transfers to the battery.")

	// Daemon startup time (as unix timestamp) - STARTTIME
	DaemonStartTimestamp = NewGauge("daemon", "start_timestamp", "The date & time the daemon was started.")
)

func NewGauge(subsystem string, name string, help string) *prometheus.GaugeVec {
	return newGauge(subsystem, name, help, IDENTITY_LABELS)
}

func newGauge(subsystem string, name string, help string, labels []string) *prometheus.GaugeVec {
	return prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: METRICS_NAMESPACE,
		Subsystem: subsystem,
		Name:      name,
		Help:      help,
	}, labels)
}

func Register(registry *prometheus.Registry) {
	collectors := []prometheus.Collector{
		Status,
		Temperature,
		PowerInputExpectVoltage,
		PowerOutputWattage,
		PowerLineVoltage,
		PowerMaximumLineVoltage,
		PowerMinimumLineVoltage,
		PowerLineFrequency,
		PowerOutputVoltage,
		PowerLoadPercent,
		BatteryExpectVoltage,
		BatteryActualVoltage,
		BatteryTimeSpentLatestSeconds,
		BatteryTimeSpentTotalSeconds,
		BatteryRemainingChargePercent,
		BatteryRemainingTimeMinutes,
		BatteryLowThreshold,
		BatteryCount,
		DaemonRemainingChargePercent,
		DaemonRemainingTimeMinutes,
		DaemonTimeoutMinutes,
		DaemonTransferCount,
		DaemonStartTimestamp,
	}

	for _, collector := range collectors {
		registry.MustRegister(collector)
	}
}
