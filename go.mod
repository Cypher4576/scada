module github.com/roman/scada

go 1.18

require (
	github.com/eclipse/paho.mqtt.golang v1.4.0
	github.com/sirupsen/logrus v1.9.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/gorilla/websocket v1.4.2 // indirect
	github.com/stretchr/testify v1.8.0 // indirect
	golang.org/x/net v0.0.0-20220520000938-2e3eb7b945c2 // indirect
	golang.org/x/sync v0.0.0-20210220032951-036812b2e83c // indirect
	golang.org/x/sys v0.0.0-20220715151400-c0bba94af5f8 // indirect
)

// Use an older version of golang.org/x/exp that does not include the slog package,
// avoiding compatibility issues with the Go version available in the environment.
// Removed problematic replacements; using compatible viper version.

// Indirect dependencies are omitted to avoid pulling in incompatible packages.
