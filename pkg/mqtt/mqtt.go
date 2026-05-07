package mqtt

import (
    "encoding/json"
    "time"

    MQTT "github.com/eclipse/paho.mqtt.golang"
)

// Client wraps the Paho MQTT client for convenience.
type Client struct {
    client MQTT.Client
}

// NewClient creates and connects a new MQTT client.
func NewClient(broker string) (*Client, error) {
    opts := MQTT.NewClientOptions().AddBroker(broker).SetClientID("scada-client")
    opts.SetKeepAlive(2 * time.Second)
    opts.SetPingTimeout(1 * time.Second)
    c := MQTT.NewClient(opts)
    if token := c.Connect(); token.Wait() && token.Error() != nil {
        return nil, token.Error()
    }
    return &Client{client: c}, nil
}

// Publish sends a JSON-encoded payload to the given topic.
func (c *Client) Publish(topic string, payload interface{}) error {
    data, err := json.Marshal(payload)
    if err != nil {
        return err
    }
    token := c.client.Publish(topic, 0, false, data)
    token.Wait()
    return token.Error()
}

// Disconnect cleanly closes the connection.
func (c *Client) Disconnect(quiesce uint) {
    c.client.Disconnect(quiesce)
}

