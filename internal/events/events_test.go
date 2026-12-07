package events

import (
	"sync"
	"testing"
)

func TestConcurrentStats(t *testing.T) {
	s := NewStats()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				s.Record("task.created")
				_ = s.Snapshot()
			}
		}()
	}
	wg.Wait()
	if got := s.Snapshot()["task.created"]; got != 8000 {
		t.Fatal(got)
	}
	copy := s.Snapshot()
	copy["task.created"] = 0
	if s.Snapshot()["task.created"] != 8000 {
		t.Fatal("snapshot leaks state")
	}
}
