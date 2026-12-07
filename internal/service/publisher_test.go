package service

import (
	"context"
	"errors"
	"task-catalog-api/internal/events"
	"task-catalog-api/internal/model"
	"task-catalog-api/internal/retry"
	"testing"
)

type fakePublisher struct {
	calls []events.Event
	fail  int
}

func (p *fakePublisher) Publish(_ context.Context, e events.Event) error {
	p.calls = append(p.calls, e)
	if len(p.calls) <= p.fail {
		return errors.New("temporary broker failure")
	}
	return nil
}
func TestPublisherOptionsAndRetry(t *testing.T) {
	p := &fakePublisher{fail: 2}
	s := NewService(nil, nil, &mockTaskRepository{}, WithPublisher(p), WithRetryPolicy(retry.Policy{Attempts: 3, Temporary: func(error) bool { return true }}))
	created, err := s.CreateTask(context.Background(), model.Task{Title: "test", UserID: 1, CategoryID: 1})
	if err != nil || created.ID != 1 || len(p.calls) != 3 || p.calls[2].Kind != "task.created" || p.calls[2].TaskID != 1 {
		t.Fatal(created, err, p.calls)
	}
	if err = s.UpdateTaskStatus(context.Background(), 1, "done"); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteTask(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if len(p.calls) != 5 || p.calls[3].Status != "done" || p.calls[4].Kind != "task.deleted" {
		t.Fatal(p.calls)
	}
}
func TestPublisherExhaustionKeepsDatabaseSuccess(t *testing.T) {
	p := &fakePublisher{fail: 10}
	s := NewService(nil, nil, &mockTaskRepository{}, WithPublisher(p), WithRetryPolicy(retry.Policy{Attempts: 3, Temporary: func(error) bool { return true }}))
	err := s.UpdateTaskStatus(context.Background(), 1, "done")
	if err != nil || len(p.calls) != 3 {
		t.Fatal(err, len(p.calls))
	}
}
