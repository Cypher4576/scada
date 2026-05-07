package config

import (
    "os"
    "time"

    "gopkg.in/yaml.v3"
)

// Config holds application configuration values.
type Config struct {
    MQTTBroker   string        `yaml:"mqtt_broker"`
    SensorPeriod time.Duration `yaml:"sensor_period"`
}

// defaultConfig provides sensible defaults when no config file is present.
var defaultConfig = Config{
    MQTTBroker:   "tcp://localhost:1883",
    SensorPeriod: 5 * time.Second,
}

// Load reads configuration from a YAML file (config.yaml) if it exists.
// It falls back to default values and allows overriding via environment variables.
func Load() (*Config, error) {
    cfg := defaultConfig

    // Attempt to read config.yaml from the project root.
    if data, err := os.ReadFile("config.yaml"); err == nil {
        if err := yaml.Unmarshal(data, &cfg); err != nil {
            return nil, err
        }
    }

    // Override with environment variables if set.
    if env := os.Getenv("MQTT_BROKER"); env != "" {
        cfg.MQTTBroker = env
    }
    if env := os.Getenv("SENSOR_PERIOD"); env != "" {
        if d, err := time.ParseDuration(env); err == nil {
            cfg.SensorPeriod = d
        }
    }

    return &cfg, nil
}
