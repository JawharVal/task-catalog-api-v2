package events

import (
	"encoding/json"
	"sync"
	"time"
)

const Topic = "task-events"
const Group = "task-catalog-grade3"

type Event struct {
	TaskID     int64     `json:"task_id"`
	Kind       string    `json:"kind"`
	Status     string    `json:"status,omitempty"`
	OccurredAt time.Time `json:"occurred_at"`
}

func (e Event) Valid() bool {
	return e.TaskID > 0 && (e.Kind == "task.created" || e.Kind == "task.status_changed" || e.Kind == "task.deleted")
}

type Record struct {
	Topic     string          `json:"topic"`
	Partition int             `json:"partition"`
	Offset    int64           `json:"offset"`
	Value     json.RawMessage `json:"value"`
}

// Stats is shared by the Kafka consumer and HTTP requests. All access is locked.
type Stats struct {
	mu     sync.Mutex
	counts map[string]int
}

func NewStats() *Stats              { return &Stats{counts: map[string]int{}} }
func (s *Stats) Record(kind string) { s.mu.Lock(); defer s.mu.Unlock(); s.counts[kind]++ }
func (s *Stats) Snapshot() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]int, len(s.counts))
	for k, v := range s.counts {
		out[k] = v
	}
	return out
}
