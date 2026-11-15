# APC UPS Exporter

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

The utility does not expect any command-line arguments. There are sensible defaults in place, so it *should* run without any configuration. However, functionality can be changed using the optional command-line flags below.

* `--nis-address <string>`: The Network Information Server's IPv4 address. Defaults to `127.0.0.1`.
* `--nis-port <number>`: The Network Information Server's TCP port number. Defaults to `3551`.
* `--metrics-address <string>`: The listening IPv4 address for the Prometheus HTTP metrics server. Defaults to `127.0.0.1`.
* `--metrics-port <number>`: The listening TCP port number for the Prometheus HTTP metrics server. Defaults to `5000`.
* `--metrics-path <string>`: The HTTP path to the metrics page. Defaults to `/metrics`.
* `--metrics-interval <string>`: The number of seconds to wait between collecting metrics. Defaults to `15`.

These flags can be prefixed with either a single (`-`) or double (`--`) hyphen.

Use the `--help` (`-h`) flag for more information.

### 🐳 Docker

There is a Docker image for Linux at [`ghcr.io/viral32111/apc-ups-exporter`](https://github.com/users/viral32111/packages/container/package/apc-ups-exporter). Please choose the appropriate tag for your use case:

| Tag | New features? | Bug fixes? | Breaking changes? | Notes |
| --- | --- | --- | --- | --- |
| `:1` | Yes | Yes | No | Recommended for short-term trials. |
| `:1.2` | No | Yes | No | Recommended for long-term stability. |
| `:1.2.1` | No | No | No | Not recommended unless dependent on a bug. |
| `:main` | Yes | Yes | Yes | Not recommended unless actively testing. |
| `:latest` | Yes | Yes | Yes | Not recommended unless actively testing. |

## 🖼️ Examples

Serve metrics at `/metrics` the default loopback port `5000` using data fetched every 15 seconds from the Network Information Server at `192.168.0.5` on the default port `3551`:

```
$ apc-ups-exporter --nis-address 192.168.0.5
The configured Network Information Server is: 192.168.0.5:3551.

Resetting all metrics...
Starting background metrics collection...
Serving metrics page at http://127.0.0.1:5000/metrics...

Connected to the Network Information Server.
 Fetched status from the Network Information Server.
	Updated the status metric.
	Updated the temperature metric.
	Updated the power metrics.
	Updated the battery metrics.
	Updated the daemon metrics.
 Disconnected from the Network Information Server.
 Waiting 15 seconds for next collection..
```

## 📊 Metrics

All metrics are `0` until the first status has been fetched from the Network Information Server.

### 📡 Device Status

* `ups_status`: Current status of the UPS (`1`: online, `2`: on battery, `-1`: any other status).
* `ups_temperature_celsius`: Current internal temperature of the UPS in degrees Celsius.

### 🔌 Power

* `ups_power_input_expect_voltage`: Input voltage the UPS is configured to expect, in volts.
* `ups_power_output_maximum_wattage`: Maximum power the UPS is designed to supply, in watts.
* `ups_power_line_voltage`: Current line voltage in volts.
* `ups_power_line_maximum_voltage`: Maximum line voltage in volts since the last status.
* `ups_power_line_minimum_voltage`: Minimum line voltage in volts since the last status.
* `ups_power_line_frequency_hertz`: Current line frequency in hertz.
* `ups_power_output_voltage`: Voltage the UPS is currently supplying to your equipment, in volts.
* `ups_power_load_percent`: Load on the UPS as a percentage of its capacity, as estimated by the UPS.

### 🔋 Battery

* `ups_battery_output_expect_voltage`: Nominal output voltage of the battery, in volts.
* `ups_battery_output_actual_voltage`: Current output voltage of the battery in volts.
* `ups_battery_time_spent_latest_seconds`: Time in seconds spent on battery during the current outage, or `0` if on mains power.
* `ups_battery_time_spent_total_seconds`: Total time in seconds spent on battery since the daemon started.
* `ups_battery_remaining_charge_percent`: Remaining charge of the battery as a percentage.
* `ups_battery_remaining_time_minutes`: Remaining runtime on battery in minutes, as estimated by the UPS.
* `ups_battery_low_threshold_minutes`: Remaining runtime in minutes below which the UPS signals a low battery, which makes the daemon force an immediate shutdown.
* `ups_battery_count`: Number of external batteries configured, which helps the UPS estimate the remaining runtime more accurately.

### 🖥️ Daemon

These come from the `apcupsd` daemon's configuration, not from the UPS itself.

* `ups_daemon_remaining_charge_percent`: Remaining battery charge percentage below which the daemon shuts down the system (`BATTERYLEVEL`).
* `ups_daemon_remaining_time_minutes`: Remaining runtime in minutes at or below which the daemon shuts down the system (`MINUTES`).
* `ups_daemon_timeout_minutes`: Maximum time in minutes on battery before the daemon shuts down the system, `0` if disabled (`TIMEOUT`).
* `ups_daemon_transfer_count`: Number of transfers to battery since the daemon started.
* `ups_daemon_start_timestamp`: Unix timestamp of when the daemon was started.

## 🧰 Development

Run the application with `go run ./source/`.

## 🛠️ Building

Run the relevant build command below, assuming you're on a Linux system.

### Linux 64-bit

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
	go build -v -ldflags="-s -w -X main.VERSION=0.0.0" -o apc-ups-exporter-v0.0.0-linux-amd64 ./source/
```

### Windows 64-bit

```bash
GOOS=windows GOARCH=amd64 \
	go build -v -ldflags="-s -w -X main.VERSION=0.0.0" -o apc-ups-exporter-v0.0.0-windows-amd64.exe ./source/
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
