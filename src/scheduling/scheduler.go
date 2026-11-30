package scheduling

import (
	"context"
	"errors"
	"time"
)

func Run(ctx context.Context, interval time.Duration, task func(context.Context)) error {
	if interval <= 0 {
		return errors.New("collection interval must be greater than zero")
	}
	if task == nil {
		return errors.New("scheduled task is required")
	}

	for ctx.Err() == nil {
		task(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(interval):
		}
	}
	return nil
}
