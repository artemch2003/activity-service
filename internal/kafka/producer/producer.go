package producer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/artemch2003/activity-service/internal/models"
	"github.com/segmentio/kafka-go"
)

type Producer struct {
	w     *kafka.Writer
	topic string
}

func NewProducer(brokers []string, topic string) (*Producer, error) {
	if topic == "" {
		return nil, fmt.Errorf("topic is empty")
	}
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	return &Producer{w: w, topic: topic}, nil
}

func (p *Producer) Close() error {
	return p.w.Close()
}

func (p *Producer) PublishActivityUpsert(ctx context.Context, e models.ActivityUpsertEvent) error {
	if e.EventType == "" {
		e.EventType = "activity.upsert"
	}
	if e.TS == "" {
		e.TS = time.Now().UTC().Format(time.RFC3339)
	}

	b, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	return p.w.WriteMessages(ctx, kafka.Message{
		Key:   []byte(e.ActivityID),
		Value: b,
	})
}


