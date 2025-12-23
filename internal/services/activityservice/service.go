package activityservice

import (
	"context"
	"fmt"
	"time"

	"github.com/artemch2003/activity-service/internal/interfaces"
)

type ActivityService struct {
	ctx           context.Context
	storage       interfaces.Storage
	redis         interfaces.IdempotencyStore
	producer      interfaces.Producer
	idemIngestTTL time.Duration
}

func NewActivityService(ctx context.Context, storage interfaces.Storage, redis interfaces.IdempotencyStore, prod interfaces.Producer, idemIngestTTLHours int) *ActivityService {
	ttl := time.Duration(idemIngestTTLHours) * time.Hour
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	return &ActivityService{
		ctx:           ctx,
		storage:       storage,
		redis:         redis,
		producer:      prod,
		idemIngestTTL: ttl,
	}
}

func (s *ActivityService) Ping() error {
	if s.storage == nil || s.redis == nil || s.producer == nil {
		return fmt.Errorf("dependencies are nil")
	}
	return nil
}
