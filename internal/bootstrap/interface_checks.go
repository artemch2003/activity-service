package bootstrap

import (
	"github.com/artemch2003/activity-service/internal/interfaces"
	"github.com/artemch2003/activity-service/internal/kafka/producer"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
)

// Проверки, что конкретные типы реализуют интерфейсы.
// Эти проверки выполняются на этапе компиляции.
var (
	_ interfaces.Storage  = (*pgstorage.PGStorage)(nil)
	_ interfaces.Producer = (*producer.Producer)(nil)
)
