package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"monitor/pkg/models"
)

type SQLite struct {
	db *sql.DB
}

func Open(ctx context.Context, dsn string) (*SQLite, error) {
	if dsn == "" {
		dsn = "file:monitor.db?cache=shared"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite open: %w", err)
	}
	s := &SQLite{db: db}
	if err := s.Init(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *SQLite) Init(ctx context.Context) error {
	pragma := `
		PRAGMA journal_mode=WAL;
		PRAGMA synchronous=NORMAL;
		PRAGMA foreign_keys=ON;
	`
	if _, err := s.db.ExecContext(ctx, pragma); err != nil {
		return fmt.Errorf("sqlite pragmas: %w", err)
	}

	schema := `
	CREATE TABLE IF NOT EXISTS check_results (
		id           INTEGER PRIMARY KEY AUTOINCREMENT,
		service      TEXT NOT NULL,
		ts           TEXT NOT NULL,
		state        INTEGER NOT NULL,
		duration_ms  INTEGER NOT NULL,
		output       TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_results_service_ts
	  ON check_results (service, ts DESC);
	`
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("sqlite schema: %w", err)
	}
	return nil
}

func (s *SQLite) InsertResult(ctx context.Context, r *models.CheckResult) error {
	const q = `
	INSERT INTO check_results (service, ts, state, duration_ms, output)
	VALUES (?, ?, ?, ?, ?)
	`
	_, err := s.db.ExecContext(ctx, q, r.Service, r.TS.UTC().Format("2006-01-02T15:04:05.000Z07:00"), r.State, r.DurationMS, r.Output)
	return err
}

func (s *SQLite) GetServices(ctx context.Context) ([]string, error) {
	const q = `SELECT DISTINCT service FROM check_results ORDER BY service`
	rows, err := s.db.QueryContext(ctx, q)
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

func (s *SQLite) GetLatestResults(ctx context.Context) ([]models.CheckResult, error) {
	const q = `
	SELECT id, service, ts, state, duration_ms, output
	FROM check_results
	WHERE id IN (
		SELECT MAX(id) FROM check_results GROUP BY service
	)
	ORDER BY service
	`
	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var results []models.CheckResult
	for rows.Next() {
		var r models.CheckResult
		var tsStr string
		if err := rows.Scan(&r.ID, &r.Service, &tsStr, &r.State, &r.DurationMS, &r.Output); err != nil {
			return nil, err
		}
		r.TS, _ = time.Parse("2006-01-02T15:04:05.000Z07:00", tsStr)
		results = append(results, r)
	}
	return results, rows.Err()
}

func (s *SQLite) GetHistory(ctx context.Context, service string, hours int) ([]models.CheckResult, error) {
	var q string
	var args []interface{}
	
	if service == "" {
		q = `
		SELECT id, service, ts, state, duration_ms, output
		FROM check_results
		WHERE ts > datetime('now', '-' || ? || ' hours')
		ORDER BY ts DESC
		LIMIT 1000
		`
		args = []interface{}{hours}
	} else {
		q = `
		SELECT id, service, ts, state, duration_ms, output
		FROM check_results
		WHERE service = ? AND ts > datetime('now', '-' || ? || ' hours')
		ORDER BY ts DESC
		LIMIT 1000
		`
		args = []interface{}{service, hours}
	}
	
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var results []models.CheckResult
	for rows.Next() {
		var r models.CheckResult
		var tsStr string
		if err := rows.Scan(&r.ID, &r.Service, &tsStr, &r.State, &r.DurationMS, &r.Output); err != nil {
			return nil, err
		}
		r.TS, _ = time.Parse("2006-01-02T15:04:05.000Z07:00", tsStr)
		results = append(results, r)
	}
	return results, rows.Err()
}

func (s *SQLite) GetStats(ctx context.Context) (map[string]interface{}, error) {
	const q = `
	SELECT 
		COUNT(*) as total_checks,
		COUNT(DISTINCT service) as total_services,
		SUM(CASE WHEN state = 0 THEN 1 ELSE 0 END) as ok_count,
		SUM(CASE WHEN state = 1 THEN 1 ELSE 0 END) as warning_count,
		SUM(CASE WHEN state = 2 THEN 1 ELSE 0 END) as critical_count,
		SUM(CASE WHEN state = 3 THEN 1 ELSE 0 END) as unknown_count
	FROM check_results
	WHERE ts > datetime('now', '-1 hour')
	`
	
	var stats struct {
		TotalChecks   int
		TotalServices int
		OkCount       int
		WarningCount  int
		CriticalCount int
		UnknownCount  int
	}
	
	err := s.db.QueryRowContext(ctx, q).Scan(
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

func (s *SQLite) Close() error { return s.db.Close() }
