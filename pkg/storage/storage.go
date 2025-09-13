package storage

import (
	"context"
	"fmt"

	"monitor/pkg/models"
	pgimpl "monitor/pkg/storage/postgres"
	sqliteimpl "monitor/pkg/storage/sqlite"
)

type Store interface {
	Init(ctx context.Context) error
	InsertResult(ctx context.Context, r *models.CheckResult) error
	GetServices(ctx context.Context) ([]string, error)
	GetLatestResults(ctx context.Context) ([]models.CheckResult, error)
	GetHistory(ctx context.Context, service string, hours int) ([]models.CheckResult, error)
	GetStats(ctx context.Context) (map[string]interface{}, error)
	Close() error
}

type FactoryArgs struct {
	DSN   string // sqlite file DSN or postgres URL
	Store string // "sqlite" or "postgres"
}

func Open(ctx context.Context, args FactoryArgs) (Store, error) {
	switch args.Store {
	case "sqlite", "":
		return openSQLite(ctx, args)
	case "postgres", "pg":
		return openPostgres(ctx, args)
	default:
		return nil, fmt.Errorf("unknown STORE %q (use sqlite|postgres)", args.Store)
	}
}

func openSQLite(ctx context.Context, args FactoryArgs) (Store, error) {
	return sqliteimpl.Open(ctx, args.DSN) // NOTE: direct call; no bridge; no storage import in sqlite pkg
}

func openPostgres(ctx context.Context, args FactoryArgs) (Store, error) {
	return pgimpl.Open(ctx, args.DSN) // NOTE: direct call; no bridge; no storage import in postgres pkg
}
