package event

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type Producer struct {
	writer *kafka.Writer
	logger *zap.Logger
}

func NewProducer(brokers string, logger *zap.Logger) *Producer {
	brokerList := strings.Split(brokers, ",")
	w := &kafka.Writer{
		Addr:         kafka.TCP(brokerList...),
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireOne,
		Async:        false,
	}
	return &Producer{writer: w, logger: logger}
}

func (p *Producer) Publish(ctx context.Context, topic string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("Producer.Publish marshal: %w", err)
	}

	msg := kafka.Message{
		Topic: topic,
		Key:   []byte(uuid.New().String()),
		Value: data,
		Headers: []kafka.Header{
			{Key: "timestamp", Value: []byte(time.Now().Format(time.RFC3339))},
		},
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		p.logger.Warn("kafka_publish_failed",
			zap.String("topic", topic),
			zap.Error(err),
		)
		// Non-fatal — don't fail the request if Kafka is down
		return nil
	}

	p.logger.Info("kafka_published",
		zap.String("topic", topic),
	)
	return nil
}

func (p *Producer) Close() {
	p.writer.Close()
}

// ── Event payloads ────────────────────────────────────────────────────────────

type UserProfileUpdatedEvent struct {
	EventType string    `json:"event_type"`
	UserID    string    `json:"user_id"`
	TenantID  string    `json:"tenant_id"`
	Email     string    `json:"email"`
	Timestamp time.Time `json:"timestamp"`
}