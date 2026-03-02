package nats

import (
	"context"
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.uber.org/zap"
)

const (
	StreamName         = "GOVERNOR"
	SubjectRequests    = "governor.requests"
	SubjectAudit       = "governor.audit"
	SubjectCost        = "governor.cost"
	SubjectAlerts      = "governor.alerts"
	SubjectKillSwitch  = "governor.killswitch"
)

type Client struct {
	conn   *nats.Conn
	js     jetstream.JetStream
	logger *zap.Logger
}

func NewClient(url string, logger *zap.Logger) (*Client, error) {
	conn, err := nats.Connect(url,
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(10),
		nats.ReconnectWait(2*time.Second),
	)
	if err != nil {
		return nil, err
	}

	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, err
	}

	return &Client{conn: conn, js: js, logger: logger}, nil
}

func (c *Client) EnsureStream(ctx context.Context) error {
	_, err := c.js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:      StreamName,
		Subjects:  []string{"governor.>"},
		Retention: jetstream.LimitsPolicy,
		MaxAge:    7 * 24 * time.Hour,
		Storage:   jetstream.FileStorage,
	})
	return err
}

func (c *Client) Publish(ctx context.Context, subject string, data interface{}) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = c.js.Publish(ctx, subject, payload)
	return err
}

func (c *Client) Subscribe(ctx context.Context, subject string, consumer string, handler func(msg jetstream.Msg)) error {
	cons, err := c.js.CreateOrUpdateConsumer(ctx, StreamName, jetstream.ConsumerConfig{
		Durable:       consumer,
		FilterSubject: subject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return err
	}

	_, err = cons.Consume(handler)
	return err
}

func (c *Client) Close() {
	c.conn.Close()
}

func (c *Client) JetStream() jetstream.JetStream {
	return c.js
}
