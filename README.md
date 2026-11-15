# 🔋 APC UPS Exporter

[![CI](https://github.com/viral32111/apc-ups-exporter/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/viral32111/apc-ups-exporter/actions/workflows/ci.yml)
[![CodeQL](https://github.com/viral32111/apc-ups-exporter/actions/workflows/codeql.yml/badge.svg)](https://github.com/viral32111/apc-ups-exporter/actions/workflows/codeql.yml)
![GitHub tag (with filter)](https://img.shields.io/github/v/tag/viral32111/apc-ups-exporter?label=Latest)
![GitHub repository size](https://img.shields.io/github/repo-size/viral32111/apc-ups-exporter?label=Size)
![GitHub release downloads](https://img.shields.io/github/downloads/viral32111/apc-ups-exporter/total?label=Downloads)
![GitHub commit activity](https://img.shields.io/github/commit-activity/m/viral32111/apc-ups-exporter?label=Commits)

This is a [Prometheus exporter](https://prometheus.io/docs/instrumenting/exporters/) for the status data reported by [APC's Uninterruptible Power Supplies](https://www.apc.com/uk/en/).

The status data is fetched from [apcupsd](http://www.apcupsd.org/)'s *Network Information Server* (NIS), so [ensure it is enabled in your `apcupsd.conf` configuration file](http://www.apcupsd.org/manual/manual.html#configuration-directives-used-by-the-network-information-server).

I test this against my [APC Back-UPS 850VA (BE850G2-UK)](https://www.apc.com/shop/uk/en/products/APC-Back-UPS-850VA-230V-USB-Type-C-and-A-charging-ports-8-BS-1363-outlets-2-surge-/P-BE850G2-UK).

## 📥 Usage

Download the [latest release](https://github.com/viral32111/apc-ups-exporter/releases/latest) for your platform. There are prebuilt binaries for Linux and Windows, covering both 32-bit and 64-bit architectures of x86 and ARM. **Linux builds are static with no libc dependency, thus work on both glibc & musl systems.**

The exporter is configured entirely with environment variables, all of which are optional. There are sensible defaults in place, so it *should* run without any configuration if the Network Information Server is on the same machine. See the Configuration section below.

Use the `--usage` (`-u`) flag for the full list of options, and the `--version` (`-v`) flag to print the version.

### 🐳 Docker

There is a Docker image for Linux at [`ghcr.io/viral32111/apc-ups-exporter`](https://github.com/users/viral32111/packages/container/package/apc-ups-exporter). Please choose the appropriate tag for your use case:

| Tag | New features? | Bug fixes? | Breaking changes? | Notes |
| --- | --- | --- | --- | --- |
| `:1` | Yes | Yes | No | Recommended for short-term trials. |
| `:1.2` | No | Yes | No | Recommended for long-term stability. |
| `:1.2.1` | No | No | No | Not recommended unless dependent on a bug. |
| `:main` | Yes | Yes | Yes | Not recommended unless actively testing. |
| `:latest` | Yes | Yes | Yes | Not recommended unless actively testing. |

```bash
docker container run \
	--name apc-ups-exporter \
	--network host \
	--env APCUPS_NIS_ADDRESS=127.0.0.1 \
	--rm \
	ghcr.io/viral32111/apc-ups-exporter:1.2
```

## 📊 Metrics

All metrics are prefixed with `apcups_`.

**A metric is not exposed until the first status has been successfully fetched from the Network Information Server. If a later fetch fails, a warning is logged and the metrics keep their last known values until the next successful fetch.**

### 📡 Device Status

* `apcups_status`: Current status of the UPS (`1`: online, `2`: on battery, `-1`: any other status).
	* `firmware`: Firmware revision of the UPS.
	* `version`: Version of the `apcupsd` daemon.
	* `driver`: Communication driver used by the daemon.
	* `cable`: Type of cable the UPS is connected with (`UPSCABLE`).
	* `mode`: Mode the daemon is operating in (`UPSMODE`).
	* `sense`: Sensitivity of the UPS to line voltage fluctuations.
	* `manufactured`: Date the UPS was manufactured (`YYYY-MM-DD`), empty if not reported.
	* `battery_replaced`: Date the batteries were last replaced (`YYYY-MM-DD`), empty if not reported.
* `apcups_temperature_celsius`: Current internal temperature of the UPS in degrees Celsius.

### 🔌 Power

* `apcups_power_input_expect_voltage`: Input voltage the UPS is configured to expect, in volts.
* `apcups_power_output_maximum_wattage`: Maximum power the UPS is designed to supply, in watts.
* `apcups_power_line_voltage`: Current line voltage in volts.
* `apcups_power_line_maximum_voltage`: Maximum line voltage in volts since the last status.
* `apcups_power_line_minimum_voltage`: Minimum line voltage in volts since the last status.
* `apcups_power_line_frequency_hertz`: Current line frequency in hertz.
* `apcups_power_output_voltage`: Voltage the UPS is currently supplying to your equipment, in volts.
* `apcups_power_load_percent`: Load on the UPS as a percentage of its capacity, as estimated by the UPS.

### 🔋 Battery

* `apcups_battery_output_expect_voltage`: Nominal output voltage of the battery, in volts.
* `apcups_battery_output_actual_voltage`: Current output voltage of the battery in volts.
* `apcups_battery_time_spent_latest_seconds`: Time in seconds spent on battery during the current outage, or `0` if on mains power.
* `apcups_battery_time_spent_total_seconds`: Total time in seconds spent on battery since the daemon started.
* `apcups_battery_remaining_charge_percent`: Remaining charge of the battery as a percentage.
* `apcups_battery_remaining_time_minutes`: Remaining runtime on battery in minutes, as estimated by the UPS.
* `apcups_battery_low_threshold_minutes`: Remaining runtime in minutes below which the UPS signals a low battery, which makes the daemon force an immediate shutdown.
* `apcups_battery_count`: Number of external batteries configured, which helps the UPS estimate the remaining runtime more accurately.

### 🖥️ Daemon

These come from the `apcupsd` daemon's configuration, not from the UPS itself.

* `apcups_daemon_remaining_charge_percent`: Remaining battery charge percentage below which the daemon shuts down the system (`BATTERYLEVEL`).
* `apcups_daemon_remaining_time_minutes`: Remaining runtime in minutes at or below which the daemon shuts down the system (`MINUTES`).
* `apcups_daemon_timeout_minutes`: Maximum time in minutes on battery before the daemon shuts down the system, `0` if disabled (`TIMEOUT`).
* `apcups_daemon_transfer_count`: Number of transfers to battery since the daemon started.
* `apcups_daemon_start_timestamp`: Unix timestamp of when the daemon was started.

### Labels

* `name`: Name of the UPS, from the EEPROM or the `UPSNAME` directive in the configuration file.
* `model`: Model of the UPS.
* `serial`: Serial number of the UPS.
* `hostname`: Hostname of the system running the daemon.

## ⚙️ Configuration

All configuration is via environment variables for easy deployment with Docker. See [`.env.example`](/.env.example). A variable that is set to an invalid value is an error, the exporter will refuse to start.

| Name | Type | Description | Default |
| --- | --- | --- | --- |
| `APCUPS_LOG_LEVEL` | String | Minimum level of logs to print (`debug`, `info`, `warn`, `error`). | `info` |
| `APCUPS_HTTP_ADDRESS` | String | IP address to listen for HTTP requests on. | `127.0.0.1` |
| `APCUPS_HTTP_PORT` | Number | TCP port to listen for HTTP requests on (`1` to `65535`). | `5000` |
| `APCUPS_METRICS_PATH` | String | HTTP path to expose Prometheus metrics on. Must start with `/`, must not end with `/` (unless it is just `/`), and must not contain whitespace. | `/metrics` |
| `APCUPS_METRICS_INTERVAL` | Duration | How long to wait between collecting metrics from the Network Information Server, e.g. `15s` or `1m`. Must be greater than zero. | `15s` |
| `APCUPS_METRICS_GO_BUILTIN` | Boolean | Whether to include Go runtime & process metrics. | `false` |
| `APCUPS_NIS_ADDRESS` | String | IPv4 address of the apcupsd Network Information Server. | `127.0.0.1` |
| `APCUPS_NIS_PORT` | Number | TCP port of the apcupsd Network Information Server (`1` to `65535`). | `3551` |

### 🚩 Flags

| Flag | Description |
| --- | --- |
| `-v`, `--version` | Print the version & exit. |
| `-u`, `--usage` | Show the usage message & exit. `-h` and `--help` are aliases. |

The flags that used to configure the exporter (`--nis-address`, `--nis-port`, `--metrics-address`, `--metrics-port`, `--metrics-path` and `--metrics-interval`) have been replaced by the environment variables above.

## 🧰 Development

1. Copy the [`.env.example`](/.env.example) file to `.env` and populate accordingly.
2. Run the application with `go run ./cmd/apc-ups-exporter/main.go`.

## 🛠️ Building

Run the relevant build command below, assuming you're on a Linux system.

### Linux 64-bit

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
	go build -v -ldflags="-s -w -X main.VERSION=0.0.0" -o apc-ups-exporter-v0.0.0-linux-amd64 ./cmd/apc-ups-exporter/main.go
```

### Windows 64-bit

```bash
GOOS=windows GOARCH=amd64 \
	go build -v -ldflags="-s -w -X main.VERSION=0.0.0" -o apc-ups-exporter-v0.0.0-windows-amd64.exe ./cmd/apc-ups-exporter/main.go
```

## ⚖️ License

Copyright (C) 2026 [viral32111](https://viral32111.com).

> This program is free software: you can redistribute it and/or modify
> it under the terms of the GNU Affero General Public License as
> published by the Free Software Foundation, either version 3 of the
> License, or (at your option) any later version.

> This program is distributed in the hope that it will be useful,
> but WITHOUT ANY WARRANTY; without even the implied warranty of
> MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
> GNU Affero General Public License for more details.

> You should have received a copy of the GNU Affero General Public License
> along with this program. If not, see https://www.gnu.org/licenses.
