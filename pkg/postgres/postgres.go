package postgres

import (
	"context"
	"fmt"

	"subscription-aggregator-test/internal/config"

	"github.com/go-pg/pg/v10"
)

func New(databaseCfg config.DatabaseCfg) (*pg.DB, error) {
	db := pg.Connect(&pg.Options{
		User:     databaseCfg.User,
		Password: databaseCfg.Password,
		Addr:     fmt.Sprintf("%s:%s", databaseCfg.Host, databaseCfg.Port),
		Database: databaseCfg.DB,
	})

	ctx := context.Background()
	if err := db.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}
