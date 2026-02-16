package postgres

import (
	"context"
	"log/slog"
	"time"

	"subscription-aggregator-test/internal/domain"

	"github.com/go-pg/pg/v10"
	"github.com/google/uuid"
)

type SubscriptionRepository struct {
	db *pg.DB
}

func NewSubscriptionRepository(db *pg.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, sub *domain.Subscription) error {
	_, err := r.db.ModelContext(ctx, sub).Insert()
	if err != nil {
		slog.Error("repository: create subscription failed", "err", err, "user_id", sub.UserID)
		return err
	}
	slog.Debug("repository: subscription created", "id", sub.ID, "user_id", sub.UserID)
	return nil
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id int64) (*domain.Subscription, error) {
	sub := &domain.Subscription{ID: id}
	err := r.db.ModelContext(ctx, sub).WherePK().Select()
	if err != nil {
		if err == pg.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		slog.Debug("repository: get by id error", "id", id, "err", err)
		return nil, err
	}
	return sub, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, sub *domain.Subscription) error {
	_, err := r.db.ModelContext(ctx, sub).WherePK().Update()
	if err != nil {
		slog.Error("repository: update subscription failed", "id", sub.ID, "err", err)
		return err
	}
	slog.Debug("repository: subscription updated", "id", sub.ID)
	return nil
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id int64) error {
	sub := &domain.Subscription{ID: id}
	_, err := r.db.ModelContext(ctx, sub).WherePK().Delete()
	if err != nil {
		slog.Error("repository: delete subscription failed", "id", id, "err", err)
		return err
	}
	slog.Debug("repository: subscription deleted", "id", id)
	return nil
}

func (r *SubscriptionRepository) List(ctx context.Context, userID *uuid.UUID, serviceName *string, limit, offset int) ([]*domain.Subscription, error) {
	var subs []*domain.Subscription
	query := r.db.ModelContext(ctx, &subs)
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	if serviceName != nil {
		query = query.Where("service_name = ?", *serviceName)
	}
	err := query.Limit(limit).Offset(offset).Order("id ASC").Select()
	if err != nil {
		slog.Error("repository: list subscriptions failed", "err", err)
		return nil, err
	}
	slog.Debug("repository: list subscriptions", "count", len(subs), "limit", limit, "offset", offset)
	return subs, nil
}

// CalculateTotal возвращает сумму месячных цен подписок, активных в периоде [start, end].
// Подписка активна, если start_date <= period_end и (end_date IS NULL или end_date >= period_start).
func (r *SubscriptionRepository) CalculateTotal(ctx context.Context, start, end time.Time, userID *uuid.UUID, serviceName *string) (int, error) {
	var res struct {
		Total int `pg:"total"`
	}
	query := r.db.ModelContext(ctx, (*domain.Subscription)(nil)).
		ColumnExpr("COALESCE(SUM(price), 0) AS total").
		Where("start_date <= ?", end).
		Where("(end_date IS NULL OR end_date >= ?)", start)
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	if serviceName != nil {
		query = query.Where("service_name = ?", *serviceName)
	}
	err := query.Select(&res)
	if err != nil {
		slog.Error("repository: calculate total failed", "err", err)
		return 0, err
	}
	slog.Debug("repository: calculate total", "start", start, "end", end, "total", res.Total)
	return res.Total, nil
}
