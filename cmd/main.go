package main

import (
    "github.com/roman/scada/internal/config"
    "github.com/roman/scada/internal/sensor"
    "github.com/roman/scada/pkg/mqtt"
    "github.com/sirupsen/logrus"
)

// @brief Entry point of the SCADA system.
func main() {
    // Initialize logger
    logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
    logrus.Info("Starting SCADA system")

    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        logrus.Fatalf("Failed to load config: %v", err)
    }

    // Initialize MQTT client
    client, err := mqtt.NewClient(cfg.MQTTBroker)
    if err != nil {
        logrus.Fatalf("Failed to connect to MQTT broker: %v", err)
    }
    defer client.Disconnect(250)

    // Start sensor simulation
    sensor.StartSimulation(client, cfg)
}

