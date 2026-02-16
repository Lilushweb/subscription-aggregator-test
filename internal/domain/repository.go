package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// SubscriptionRepository — порт репозитория (инфраструктура в DDD).
type SubscriptionRepository interface {
	Create(ctx context.Context, sub *Subscription) error
	GetByID(ctx context.Context, id int64) (*Subscription, error)
	Update(ctx context.Context, sub *Subscription) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, userID *uuid.UUID, serviceName *string, limit, offset int) ([]*Subscription, error)
	// CalculateTotal возвращает сумму месячных цен подписок, активных в периоде [start, end].
	CalculateTotal(ctx context.Context, start, end time.Time, userID *uuid.UUID, serviceName *string) (int, error)
}
