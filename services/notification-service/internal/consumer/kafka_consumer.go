package consumer

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/fashion-platform/notification-service/internal/model"
	"github.com/fashion-platform/notification-service/internal/service"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

var topics = []string{
	"order.placed",
	"order.shipped",
	"order.delivered",
	"order.cancelled",
	"payment.success",
	"payment.failed",
	"user.welcome",
}

type KafkaConsumer struct {
	readers []*kafka.Reader
	svc     service.NotificationService
	log     *zap.Logger
}

func NewKafkaConsumer(brokers string, svc service.NotificationService, log *zap.Logger) *KafkaConsumer {
	brokerList := strings.Split(brokers, ",")
	var readers []*kafka.Reader
	for _, topic := range topics {
		r := kafka.NewReader(kafka.ReaderConfig{
			Brokers:        brokerList,
			Topic:          topic,
			GroupID:        "notification-service",
			MinBytes:       1,
			MaxBytes:       10e6,
			MaxWait:        1 * time.Second,
			StartOffset:    kafka.LastOffset,
			CommitInterval: time.Second,
		})
		readers = append(readers, r)
	}
	return &KafkaConsumer{readers: readers, svc: svc, log: log}
}

func (c *KafkaConsumer) Start(ctx context.Context) {
	for _, r := range c.readers {
		go c.consume(ctx, r)
	}
	c.log.Info("kafka_consumers_started", zap.Int("topics", len(c.readers)))
}

func (c *KafkaConsumer) Stop() {
	for _, r := range c.readers {
		r.Close()
	}
	c.log.Info("kafka_consumers_stopped")
}

func (c *KafkaConsumer) consume(ctx context.Context, r *kafka.Reader) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			msg, err := r.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				c.log.Warn("kafka_read_error",
					zap.String("topic", r.Config().Topic),
					zap.Error(err),
				)
				time.Sleep(2 * time.Second)
				continue
			}

			var event model.KafkaEvent
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				c.log.Warn("kafka_unmarshal_error",
					zap.String("topic", r.Config().Topic),
					zap.Error(err),
				)
				continue
			}

			if event.EventType == "" {
				event.EventType = r.Config().Topic
			}

			c.log.Info("kafka_event_received",
				zap.String("topic", r.Config().Topic),
				zap.String("event_type", event.EventType),
				zap.String("tenant_id", event.TenantID),
			)

			if err := c.svc.ProcessKafkaEvent(ctx, &event); err != nil {
				c.log.Error("kafka_event_process_failed",
					zap.String("event_type", event.EventType),
					zap.Error(err),
				)
			}
		}
	}
}
