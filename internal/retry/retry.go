package retry

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Policy struct {
	Attempts  int
	Delay     time.Duration
	Temporary func(error) bool
}

// Do retries only classified temporary failures, with bounded exponential delay.
func (p Policy) Do(ctx context.Context, fn func(context.Context) error) error {
	if p.Attempts < 1 || p.Attempts > 10 || p.Delay < 0 || p.Delay > time.Minute {
		return errors.New("invalid retry policy")
	}
	var err error
	for i := 0; i < p.Attempts; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err = fn(ctx)
		if err == nil {
			return nil
		}
		if p.Temporary == nil || !p.Temporary(err) || i+1 == p.Attempts {
			return fmt.Errorf("operation failed after %d attempt(s): %w", i+1, err)
		}
		if e := Wait(ctx, p.Delay*time.Duration(1<<i)); e != nil {
			return e
		}
	}
	return err
}
func Wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
