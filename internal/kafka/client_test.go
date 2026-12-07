package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"task-catalog-api/internal/events"
	"task-catalog-api/internal/retry"
	"testing"
	"time"
)

func TestPublishRetry(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/topics/task-events" || r.Method != "POST" || r.Header.Get("Content-Type") != jsonMedia {
			t.Error("unexpected request", r.URL)
		}
		var data struct {
			Records []struct {
				Value events.Event `json:"value"`
			} `json:"records"`
		}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil || len(data.Records) != 1 || data.Records[0].Value.TaskID != 1 {
			t.Error("invalid record", err, data)
		}
		if calls.Add(1) < 3 {
			w.WriteHeader(503)
			return
		}
		fmt.Fprint(w, `{"offsets":[{"partition":0,"offset":12,"error_code":null,"error":null}]}`)
	}))
	defer server.Close()
	c := New(server.URL)
	p := retry.Policy{Attempts: 3, Delay: time.Millisecond, Temporary: Temporary}
	if err := p.Do(context.Background(), func(ctx context.Context) error { return c.Publish(ctx, events.Event{TaskID: 1}) }); err != nil || calls.Load() != 3 {
		t.Fatal(err, calls.Load())
	}
}
func TestProduceRecordError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"offsets":[{"partition":0,"offset":-1,"error_code":2,"error":"temporary"}]}`)
	}))
	defer server.Close()
	if err := New(server.URL).Publish(context.Background(), events.Event{}); err == nil || !Temporary(err) {
		t.Fatal(err)
	}
}
func TestConsumerProtocol(t *testing.T) {
	var stage atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := stage.Add(1)
		switch n {
		case 1:
			var cfg map[string]string
			json.NewDecoder(r.Body).Decode(&cfg)
			if cfg["auto.commit.enable"] != "true" || cfg["auto.offset.reset"] != "earliest" || r.URL.Path != "/consumers/"+events.Group {
				t.Error("config", cfg, r.URL.Path)
			}
			fmt.Fprint(w, `{"instance_id":"test-worker","base_uri":"http://internal"}`)
		case 2:
			if !strings.HasSuffix(r.URL.Path, "/subscription") || r.Method != "POST" {
				t.Error(r.URL)
			}
			w.WriteHeader(204)
		case 3:
			if !strings.HasSuffix(r.URL.Path, "/records") || r.Header.Get("Accept") != jsonMedia {
				t.Error(r.URL)
			}
			fmt.Fprint(w, `[{"topic":"task-events","partition":1,"offset":7,"value":{"id":2}}]`)
		case 4:
			if r.Method != "DELETE" {
				t.Error(r.Method)
			}
			w.WriteHeader(204)
		default:
			t.Error("extra request")
		}
	}))
	defer server.Close()
	ctx := context.Background()
	session, err := New(server.URL).Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	r, err := session.Poll(ctx)
	if err != nil || len(r) != 1 || r[0].Offset != 7 {
		t.Fatal(err, r)
	}
	if err := session.Close(ctx); err != nil || stage.Load() != 4 {
		t.Fatal(err, stage.Load())
	}
}

func TestConsumerReceivesTaskEvent(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stats := events.NewStats()
	var polls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "DELETE":
			w.WriteHeader(204)
		case strings.HasSuffix(r.URL.Path, "/subscription"):
			w.WriteHeader(204)
		case strings.HasSuffix(r.URL.Path, "/records"):
			if polls.Add(1) == 1 {
				fmt.Fprint(w, `[{"topic":"task-events","partition":0,"offset":1,"value":{"task_id":1,"kind":"task.created","status":"new"}}]`)
			} else {
				cancel()
				fmt.Fprint(w, `[]`)
			}
		default:
			fmt.Fprint(w, `{"instance_id":"test-worker"}`)
		}
	}))
	defer server.Close()
	_ = New(server.URL).RunConsumer(ctx, stats)
	if stats.Snapshot()["task.created"] != 1 {
		t.Fatal(stats.Snapshot())
	}
}

func TestConsumerReopensExpiredSession(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	stats := events.NewStats()
	var opens, polls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "DELETE":
			w.WriteHeader(204)
		case strings.HasSuffix(r.URL.Path, "/subscription"):
			w.WriteHeader(204)
		case strings.HasSuffix(r.URL.Path, "/records"):
			switch polls.Add(1) {
			case 1:
				w.WriteHeader(404)
				fmt.Fprint(w, `{"error_code":40403,"message":"Consumer instance not found."}`)
			case 2:
				fmt.Fprint(w, `[{"offset":1,"value":{"task_id":1,"kind":"task.deleted"}}]`)
			default:
				cancel()
				fmt.Fprint(w, `[]`)
			}
		default:
			fmt.Fprintf(w, `{"instance_id":"worker-%d"}`, opens.Add(1))
		}
	}))
	defer server.Close()
	_ = New(server.URL).RunConsumer(ctx, stats)
	if opens.Load() != 2 || stats.Snapshot()["task.deleted"] != 1 {
		t.Fatal(opens.Load(), stats.Snapshot())
	}
}
