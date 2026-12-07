package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetrySuccessAndLimit(t *testing.T) {
	temp := errors.New("temporary")
	p := Policy{Attempts: 3, Delay: time.Millisecond, Temporary: func(e error) bool { return errors.Is(e, temp) }}
	calls := 0
	if err := p.Do(context.Background(), func(context.Context) error {
		calls++
		if calls < 3 {
			return temp
		}
		return nil
	}); err != nil || calls != 3 {
		t.Fatal(err, calls)
	}
	calls = 0
	err := p.Do(context.Background(), func(context.Context) error { calls++; return temp })
	if !errors.Is(err, temp) || calls != 3 {
		t.Fatal(err, calls)
	}
}
func TestRetryPermanent(t *testing.T) {
	calls := 0
	p := Policy{Attempts: 3, Temporary: func(error) bool { return false }}
	if err := p.Do(context.Background(), func(context.Context) error { calls++; return errors.New("permanent") }); err == nil || calls != 1 {
		t.Fatal(err, calls)
	}
}
func TestRetryCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	p := Policy{Attempts: 3, Delay: time.Minute, Temporary: func(error) bool { return true }}
	calls := 0
	err := p.Do(ctx, func(context.Context) error { calls++; cancel(); return errors.New("temporary") })
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatal(err, calls)
	}
}
