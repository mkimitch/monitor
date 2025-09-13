package exec

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

var ErrNoCommand = errors.New("no command provided")

type Result struct {
	ExitCode    int
	Output      string
	Duration    time.Duration
	StartedAt   time.Time
	CompletedAt time.Time
}

func RunLocal(ctx context.Context, argv []string) (*Result, error) {
	if len(argv) == 0 {
		return nil, ErrNoCommand
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)

	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	start := time.Now()
	err := cmd.Run()
	dur := time.Since(start)

	exit := 3 // UNKNOWN by default
	if err == nil {
		exit = 0
	} else if ee, ok := err.(*exec.ExitError); ok {
		exit = ee.ExitCode()
	} else {
		// process launch error (e.g., ENOENT) → map to UNKNOWN (3)
		exit = 3
	}

	return &Result{
		ExitCode:    exit,
		Output:      truncate(buf.String(), 4096),
		Duration:    dur,
		StartedAt:   start,
		CompletedAt: start.Add(dur),
	}, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return fmt.Sprintf("%s...", s[:max-3])
}
