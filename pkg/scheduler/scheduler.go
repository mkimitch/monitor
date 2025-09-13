package scheduler

import (
	"context"
	"log"
	"time"

	executer "monitor/pkg/exec"
	"monitor/pkg/models"
	"monitor/pkg/storage"
)

// Start launches one goroutine per service that ticks on its interval.
// Simple & reliable for an MVP. Scale to a PQ later if/when needed.
func Start(ctx context.Context, cfg *models.Config, st storage.Store) {
	for _, svc := range cfg.Services {
		svc := svc // capture
		interval, err := time.ParseDuration(svc.Interval)
		if err != nil || interval <= 0 {
			log.Printf("service %q has invalid interval %q; skipping", svc.Name, svc.Interval)
			continue
		}
		timeout, err := time.ParseDuration(svc.Timeout)
		if err != nil || timeout <= 0 {
			log.Printf("service %q has invalid timeout %q; skipping", svc.Name, svc.Timeout)
			continue
		}
		if svc.Retries < 0 {
			svc.Retries = 0
		}

		go runLoop(ctx, st, svc, interval, timeout)
	}
}

func runLoop(ctx context.Context, st storage.Store, svc models.Service, interval, timeout time.Duration) {
	// Small initial jitter so everything doesn't fire at t=0
	jitter := time.Duration(int64(time.Millisecond) * (50 + (time.Now().UnixNano()%200)))
	timer := time.NewTimer(jitter)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			runOnceWithRetries(ctx, st, svc, timeout)
			// Schedule next run
			timer.Reset(interval)
		}
	}
}

func runOnceWithRetries(ctx context.Context, st storage.Store, svc models.Service, timeout time.Duration) {
	attempts := svc.Retries + 1
	var last *executer.Result
	for i := 0; i < attempts; i++ {
		// Per-attempt timeout
		cctx, cancel := context.WithTimeout(ctx, timeout)
		res, _ := executer.RunLocal(cctx, svc.Command)
		cancel()

		last = res
		if last == nil {
			// Process creation utterly failed; treat as UNKNOWN
			last = &executer.Result{
				ExitCode:    3,
				Output:      "UNKNOWN - failed to start command",
				Duration:    0,
				StartedAt:   time.Now(),
				CompletedAt: time.Now(),
			}
		}
		// Stop retrying if not CRITICAL/UNKNOWN (basic policy; tune later)
		if last.ExitCode == 0 || last.ExitCode == 1 {
			break
		}
		// Quick backoff between retries (linear for MVP)
		select {
		case <-ctx.Done():
			return
		case <-time.After(250 * time.Millisecond):
		}
	}

	// Persist result
	row := &models.CheckResult{
		Service:    svc.Name,
		TS:         last.CompletedAt,
		State:      mapExitCode(last.ExitCode),
		DurationMS: int(last.Duration / time.Millisecond),
		Output:     clampOneLine(last.Output),
	}
	if err := st.InsertResult(ctx, row); err != nil {
		log.Printf("insert result failed for %q: %v", svc.Name, err)
	}
}

func mapExitCode(code int) int16 {
	// 0 OK, 1 WARNING, 2 CRITICAL, 3 UNKNOWN
	if code < 0 || code > 3 {
		return 3
	}
	return int16(code)
}

func clampOneLine(s string) string {
	// Keep it single-line-ish for easy terminals; real UI can show full text.
	for i := range s {
		if s[i] == '\n' || s[i] == '\r' {
			return s[:i]
		}
	}
	return s
}
