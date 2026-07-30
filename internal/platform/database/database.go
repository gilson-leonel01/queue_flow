package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	"github.com/seu-usuario/queueflow/internal/platform/dbx"
)

func OpenPostgres(ctx context.Context, dsn string) (*dbx.DB, error) {
	return open(ctx, "postgres", dsn)
}

func OpenMySQL(ctx context.Context, dsn string) (*dbx.DB, error) {
	return open(ctx, "mysql", dsn)
}

func open(ctx context.Context, driver, dsn string) (*dbx.DB, error) {
	raw, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", driver, err)
	}
	raw.SetMaxOpenConns(20)
	raw.SetMaxIdleConns(10)
	raw.SetConnMaxLifetime(30 * time.Minute)
	raw.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := raw.PingContext(pingCtx); err != nil {
		_ = raw.Close()
		return nil, fmt.Errorf("ping %s: %w", driver, err)
	}
	return dbx.Wrap(raw), nil
}
