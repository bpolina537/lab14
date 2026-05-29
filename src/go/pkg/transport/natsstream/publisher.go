package natsstream

import (
	"context"
	"encoding/json"
	"time"

	"github.com/bpolina537/lab14/src/go/pkg/models"
	"github.com/nats-io/nats.go"
)

type Publisher interface {
	Publish(ctx context.Context, aggregate models.WindowAggregate) error
	Close() error
}

type NoopPublisher struct{}

func (p NoopPublisher) Publish(_ context.Context, _ models.WindowAggregate) error {
	return nil
}

func (p NoopPublisher) Close() error {
	return nil
}

type NATSPublisher struct {
	conn    *nats.Conn
	subject string
}

func NewNATSPublisher(url string, subject string, timeout time.Duration) (*NATSPublisher, error) {
	conn, err := nats.Connect(url, nats.Timeout(timeout), nats.Name("lab14-air-quality-collector"))
	if err != nil {
		return nil, err
	}
	return &NATSPublisher{conn: conn, subject: subject}, nil
}

func (p *NATSPublisher) Publish(ctx context.Context, aggregate models.WindowAggregate) error {
	payload, err := json.Marshal(aggregate)
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() {
		done <- p.conn.Publish(p.subject, payload)
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func (p *NATSPublisher) Close() error {
	if p.conn == nil {
		return nil
	}
	return p.conn.Drain()
}
