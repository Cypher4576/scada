# SCADA System (Go)

This repository contains a minimal **SCADA** (Supervisory Control And Data Acquisition) system
implemented in **Go**. The project demonstrates the core building blocks required for a
SCADA solution:

* **Configuration loading** – YAML file (`config.yaml`) with sensible defaults and environment‑variable overrides.
* **MQTT communication** – publishes simulated sensor data to an MQTT broker.
* **Sensor simulation** – periodic generation of temperature and humidity values.
* **Logging** – structured logging via **logrus**.
* **Documentation** – Doxygen configuration (`Doxyfile`) for generating HTML docs.

## Project structure

```
├── cmd/                # Application entry point
│   └── main.go
├── internal/           # Private packages
│   ├── config/         # Configuration handling
│   └── sensor/         # Sensor simulation logic
├── pkg/                # Public packages
│   └── mqtt/           # MQTT client wrapper
├── Doxyfile            # Doxygen configuration
├── go.mod
└── README.md
```

## Building

```bash
go build ./...
```

The build succeeds with Go **1.18** (the version declared in `go.mod`).

## Running

```bash
# Ensure an MQTT broker is reachable (default: tcp://localhost:1883)
go run cmd/main.go
```

The application will start, load the configuration, connect to the broker and begin publishing
simulated sensor data every 5 seconds.

## Configuration

Create a `config.yaml` in the project root to override defaults:

```yaml
mqtt_broker: "tcp://localhost:1883"
sensor_period: "5s"
```

Environment variables `MQTT_BROKER` and `SENSOR_PERIOD` also take precedence.

## Generating documentation

```bash
doxygen Doxyfile
```

The generated HTML files will be placed in the `docs/` directory.

## License

This example code is provided under the MIT License.

test
