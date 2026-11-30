// тесты не прроверенны человеком 1.12.26
package scheduling

import (
	"context"
	"testing"
	"time"
)

func TestRunStartsImmediatelyAndStopsWhileWaiting(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	runs := 0
	err := Run(ctx, time.Hour, func(context.Context) {
		runs++
		time.AfterFunc(10*time.Millisecond, cancel)
	})
	if err != nil || runs != 1 || ctx.Err() != context.Canceled {
		t.Fatalf("Run() = %v, runs = %d, context error = %v", err, runs, ctx.Err())
	}
}

func TestRunWaitsAfterTaskFinishes(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	interval := 10 * time.Millisecond
	var firstFinished time.Time
	runs := 0
	err := Run(ctx, interval, func(taskCtx context.Context) {
		runs++
		if runs == 1 {
			time.Sleep(2 * interval)
			firstFinished = time.Now()
			return
		}
		if waited := time.Since(firstFinished); waited < interval {
			t.Errorf("waited %v after previous task, want at least %v", waited, interval)
		}
		cancel()
		if taskCtx.Err() != context.Canceled {
			t.Error("task context did not receive cancellation")
		}
	})
	if err != nil || runs != 2 {
		t.Fatalf("Run() = %v, runs = %d, want nil and 2", err, runs)
	}
}

func TestRunRejectsInvalidInterval(t *testing.T) {
	for _, interval := range []time.Duration{0, -time.Second} {
		err := Run(t.Context(), interval, func(context.Context) {
			t.Fatal("task started with invalid interval")
		})
		if err == nil {
			t.Errorf("Run() accepted interval %v", interval)
		}
	}
}
