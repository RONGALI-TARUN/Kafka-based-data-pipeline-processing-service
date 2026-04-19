package kafka

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	Writer *kafka.Writer
}

func NewProducer(brokers []string, topic string) *Producer {
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers:      brokers,
		Topic:        topic,
		BatchSize:    10000,
		BatchTimeout: 500 * time.Millisecond,
	})
	return &Producer{Writer: writer}
}

func (p *Producer) SendMessage(ctx context.Context, value string) error {
	return p.Writer.WriteMessages(ctx, kafka.Message{Value: []byte(value)})
}

func (p *Producer) Close() error {
	return p.Writer.Close()
}