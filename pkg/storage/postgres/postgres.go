package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"monitor/pkg/models"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, dsn string) (*Postgres, error) {
	if dsn == "" {
		return nil, fmt.Errorf("postgres DSN required (e.g., postgres://user:pass@localhost:5432/monitor?sslmode=disable)")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("pg connect: %w", err)
	}
	p := &Postgres{pool: pool}
	if err := p.Init(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return p, nil
}

func (p *Postgres) Init(ctx context.Context) error {
	schema := `
	CREATE TABLE IF NOT EXISTS check_results (
		id           BIGSERIAL PRIMARY KEY,
		service      TEXT NOT NULL,
		ts           TIMESTAMPTZ NOT NULL,
		state        SMALLINT NOT NULL,
		duration_ms  INTEGER NOT NULL,
		output       TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_results_service_ts
	  ON check_results (service, ts DESC);
	`
	_, err := p.pool.Exec(ctx, schema)
	return err
}

func (p *Postgres) InsertResult(ctx context.Context, r *models.CheckResult) error {
	const q = `
	INSERT INTO check_results (service, ts, state, duration_ms, output)
	VALUES ($1, $2, $3, $4, $5)
	`
	_, err := p.pool.Exec(ctx, q, r.Service, r.TS.UTC(), r.State, r.DurationMS, r.Output)
	return err
}

func (p *Postgres) GetServices(ctx context.Context) ([]string, error) {
	const q = `SELECT DISTINCT service FROM check_results ORDER BY service`
	rows, err := p.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var services []string
	for rows.Next() {
		var service string
		if err := rows.Scan(&service); err != nil {
			return nil, err
		}
		services = append(services, service)
	}
	return services, rows.Err()
}

func (p *Postgres) GetLatestResults(ctx context.Context) ([]models.CheckResult, error) {
	const q = `
	SELECT id, service, ts, state, duration_ms, output
	FROM check_results
	WHERE id IN (
		SELECT MAX(id) FROM check_results GROUP BY service
	)
	ORDER BY service
	`
	rows, err := p.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var results []models.CheckResult
	for rows.Next() {
		var r models.CheckResult
		if err := rows.Scan(&r.ID, &r.Service, &r.TS, &r.State, &r.DurationMS, &r.Output); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, rows.Err()
}

func (p *Postgres) GetHistory(ctx context.Context, service string, hours int) ([]models.CheckResult, error) {
	var q string
	var args []interface{}
	
	if service == "" {
		q = `
		SELECT id, service, ts, state, duration_ms, output
		FROM check_results
		WHERE ts > NOW() - INTERVAL '%d hours'
		ORDER BY ts DESC
		LIMIT 1000
		`
		q = fmt.Sprintf(q, hours)
		args = []interface{}{}
	} else {
		q = `
		SELECT id, service, ts, state, duration_ms, output
		FROM check_results
		WHERE service = $1 AND ts > NOW() - INTERVAL '%d hours'
		ORDER BY ts DESC
		LIMIT 1000
		`
		q = fmt.Sprintf(q, hours)
		args = []interface{}{service}
	}
	
	rows, err := p.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var results []models.CheckResult
	for rows.Next() {
		var r models.CheckResult
		if err := rows.Scan(&r.ID, &r.Service, &r.TS, &r.State, &r.DurationMS, &r.Output); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, rows.Err()
}

func (p *Postgres) GetStats(ctx context.Context) (map[string]interface{}, error) {
	const q = `
	SELECT 
		COUNT(*) as total_checks,
		COUNT(DISTINCT service) as total_services,
		SUM(CASE WHEN state = 0 THEN 1 ELSE 0 END) as ok_count,
		SUM(CASE WHEN state = 1 THEN 1 ELSE 0 END) as warning_count,
		SUM(CASE WHEN state = 2 THEN 1 ELSE 0 END) as critical_count,
		SUM(CASE WHEN state = 3 THEN 1 ELSE 0 END) as unknown_count
	FROM check_results
	WHERE ts > NOW() - INTERVAL '1 hour'
	`
	
	var stats struct {
		TotalChecks   int
		TotalServices int
		OkCount       int
		WarningCount  int
		CriticalCount int
		UnknownCount  int
	}
	
	err := p.pool.QueryRow(ctx, q).Scan(
		&stats.TotalChecks,
		&stats.TotalServices,
		&stats.OkCount,
		&stats.WarningCount,
		&stats.CriticalCount,
		&stats.UnknownCount,
	)
	
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{
		"total_checks":   stats.TotalChecks,
		"total_services": stats.TotalServices,
		"ok_count":       stats.OkCount,
		"warning_count":  stats.WarningCount,
		"critical_count": stats.CriticalCount,
		"unknown_count":  stats.UnknownCount,
	}, nil
}

func (p *Postgres) Close() error {
	p.pool.Close()
	return nil
}
