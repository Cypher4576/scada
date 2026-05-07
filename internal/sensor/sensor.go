package sensor

import (
    "math/rand"
    "time"

    "github.com/roman/scada/internal/config"
    "github.com/roman/scada/pkg/mqtt"
    "github.com/sirupsen/logrus"
)

// StartSimulation launches a goroutine that periodically publishes fake sensor data.
func StartSimulation(client *mqtt.Client, cfg *config.Config) {
    go func() {
        ticker := time.NewTicker(cfg.SensorPeriod)
        defer ticker.Stop()
        for range ticker.C {
            // Simulate temperature and humidity values
            temp := 20.0 + rand.Float64()*10.0 // 20-30°C
            hum := 30.0 + rand.Float64()*40.0 // 30-70%
            payload := map[string]float64{"temperature": temp, "humidity": hum}
            if err := client.Publish("scada/sensor", payload); err != nil {
                logrus.Errorf("Failed to publish sensor data: %v", err)
            } else {
                logrus.Infof("Published sensor data: %+v", payload)
            }
        }
    }()
}
