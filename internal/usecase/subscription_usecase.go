package usecase

import (
	"context"
	"log/slog"
	"time"

	"subscription-aggregator-test/internal/domain"

	"github.com/google/uuid"
)

// SubscriptionUseCase — слой приложения (application service в DDD).
type SubscriptionUseCase struct {
	repo domain.SubscriptionRepository
}

func NewSubscriptionUseCase(repo domain.SubscriptionRepository) *SubscriptionUseCase {
	return &SubscriptionUseCase{repo: repo}
}

func (uc *SubscriptionUseCase) Create(ctx context.Context, sub *domain.Subscription) error {
	slog.Info("usecase: create subscription", "user_id", sub.UserID, "service_name", sub.ServiceName)
	if err := uc.repo.Create(ctx, sub); err != nil {
		slog.Error("usecase: create subscription failed", "err", err)
		return err
	}
	slog.Info("usecase: subscription created", "id", sub.ID)
	return nil
}

func (uc *SubscriptionUseCase) GetByID(ctx context.Context, id int64) (*domain.Subscription, error) {
	slog.Debug("usecase: get subscription by id", "id", id)
	sub, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		slog.Error("usecase: get by id failed", "id", id, "err", err)
		return nil, err
	}
	return sub, nil
}

func (uc *SubscriptionUseCase) Update(ctx context.Context, sub *domain.Subscription) error {
	slog.Info("usecase: update subscription", "id", sub.ID)
	if err := uc.repo.Update(ctx, sub); err != nil {
		slog.Error("usecase: update subscription failed", "id", sub.ID, "err", err)
		return err
	}
	return nil
}

func (uc *SubscriptionUseCase) Delete(ctx context.Context, id int64) error {
	slog.Info("usecase: delete subscription", "id", id)
	if err := uc.repo.Delete(ctx, id); err != nil {
		slog.Error("usecase: delete subscription failed", "id", id, "err", err)
		return err
	}
	return nil
}

func (uc *SubscriptionUseCase) List(ctx context.Context, userID *uuid.UUID, serviceName *string, limit, offset int) ([]*domain.Subscription, error) {
	slog.Debug("usecase: list subscriptions", "limit", limit, "offset", offset)
	list, err := uc.repo.List(ctx, userID, serviceName, limit, offset)
	if err != nil {
		slog.Error("usecase: list subscriptions failed", "err", err)
		return nil, err
	}
	slog.Debug("usecase: list subscriptions result", "count", len(list))
	return list, nil
}

// CalculateTotal возвращает суммарную стоимость подписок за период с фильтрами.
func (uc *SubscriptionUseCase) CalculateTotal(ctx context.Context, start, end time.Time, userID *uuid.UUID, serviceName *string) (int, error) {
	slog.Info("usecase: calculate total", "start", start, "end", end)
	total, err := uc.repo.CalculateTotal(ctx, start, end, userID, serviceName)
	if err != nil {
		slog.Error("usecase: calculate total failed", "err", err)
		return 0, err
	}
	slog.Info("usecase: calculate total result", "total", total)
	return total, nil
}
