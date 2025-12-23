package interfaces

import (
	"context"
	"time"

	"github.com/artemch2003/activity-service/internal/models"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
)

// Storage — интерфейс слоя хранения.
type Storage interface {
	GetActivityByID(ctx context.Context, activityID string) (*pgstorage.ActivityRow, error)
	ListActivities(ctx context.Context, athleteID string, from *time.Time, to *time.Time, typ *string, limit, offset int64) ([]pgstorage.ActivityRow, error)
	UpsertActivityAndStreams(ctx context.Context, row pgstorage.ActivityRow, streams *pgstorage.StreamsRow) error
	GetStreams(ctx context.Context, activityID string) (*pgstorage.StreamsRow, error)
	GetIngestionKey(ctx context.Context, athleteID, idempotencyKey string) (string, bool, error)
	PutIngestionKey(ctx context.Context, athleteID, idempotencyKey, activityID string) error
}

// IdempotencyStore — интерфейс идемпотентности (Redis).
type IdempotencyStore interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, val string, ttl time.Duration) error
	SetNX(ctx context.Context, key string, val string, ttl time.Duration) (bool, error)
}

// Producer — интерфейс Kafka producer (публикация activity.upsert).
type Producer interface {
	PublishActivityUpsert(ctx context.Context, e models.ActivityUpsertEvent) error
}
