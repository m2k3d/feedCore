package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"
)

func OpenPostgres(ctx context.Context, dsn string) (*sql.DB, error) {
	config, err := pq.NewConfig(dsn)
	if err != nil {
		return nil, errors.New("invalid PostgreSQL connection string in DATABASE_URL")
	}

	for key := range config.Runtime {
		if strings.EqualFold(key, "timezone") {
			delete(config.Runtime, key)
		}
	}
	config.Runtime["timezone"] = "UTC"

	connector, err := pq.NewConnectorConfig(config)
	if err != nil {
		return nil, fmt.Errorf("configure PostgreSQL connector: %w", err)
	}
	db := sql.OpenDB(connector)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate PostgreSQL database: %w", err)
	}
	return db, nil
}
