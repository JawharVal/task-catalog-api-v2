// Package kafka communicates with Apache Kafka through Confluent REST Proxy v2.
package kafka

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"task-catalog-api/internal/events"
	"task-catalog-api/internal/retry"
	"time"
)

const jsonMedia = "application/vnd.kafka.json.v2+json"
const v2Media = "application/vnd.kafka.v2+json"

type Client struct {
	Base         string
	HTTP         *http.Client
	Topic, Group string
}

func New(base string) *Client {
	return &Client{Base: strings.TrimRight(base, "/"), HTTP: &http.Client{Timeout: 20 * time.Second}, Topic: events.Topic, Group: events.Group}
}

type callError struct {
	message   string
	temporary bool
	missing   bool
}

func (e *callError) Error() string { return e.message }
func Temporary(err error) bool     { var e *callError; return errors.As(err, &e) && e.temporary }
func (c *Client) call(ctx context.Context, method, path, content, accept string, body any, result any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+path, rd)
	if err != nil {
		return err
	}
	if content != "" {
		req.Header.Set("Content-Type", content)
	}
	req.Header.Set("Accept", accept)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return &callError{message: err.Error(), temporary: true}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return &callError{message: err.Error(), temporary: true}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var payload struct {
			Code int `json:"error_code"`
		}
		_ = json.Unmarshal(raw, &payload)
		missing := resp.StatusCode == 404 && payload.Code == 40403
		return &callError{message: fmt.Sprintf("Kafka REST HTTP %d: %.500s", resp.StatusCode, raw), temporary: resp.StatusCode == 408 || resp.StatusCode == 429 || resp.StatusCode >= 500, missing: missing}
	}
	if result != nil {
		if err := json.Unmarshal(raw, result); err != nil {
			return fmt.Errorf("decode Kafka response: %w", err)
		}
	}
	return nil
}
func (c *Client) Publish(ctx context.Context, e events.Event) error {
	body := map[string]any{"records": []any{map[string]any{"key": fmt.Sprint(e.TaskID), "value": e}}}
	var resp struct {
		Offsets []struct {
			Partition int    `json:"partition"`
			Offset    int64  `json:"offset"`
			ErrorCode int    `json:"error_code"`
			Error     string `json:"error"`
		} `json:"offsets"`
	}
	if err := c.call(ctx, "POST", "/topics/"+url.PathEscape(c.Topic), jsonMedia, v2Media, body, &resp); err != nil {
		return err
	}
	if len(resp.Offsets) != 1 {
		return &callError{message: "Kafka did not acknowledge one record", temporary: true}
	}
	o := resp.Offsets[0]
	if o.ErrorCode != 0 || o.Error != "" {
		return &callError{message: fmt.Sprintf("Kafka produce error %d: %s", o.ErrorCode, o.Error), temporary: o.ErrorCode == 2}
	}
	if o.Offset < 0 {
		return &callError{message: "invalid Kafka offset", temporary: true}
	}
	return nil
}

type Session struct {
	client *Client
	path   string
}

func (c *Client) Open(ctx context.Context) (*Session, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	name := "worker-" + hex.EncodeToString(b)
	groupPath := "/consumers/" + url.PathEscape(c.Group)
	var resp struct {
		ID string `json:"instance_id"`
	}
	err := c.call(ctx, "POST", groupPath, v2Media, v2Media, map[string]string{"name": name, "format": "json", "auto.offset.reset": "earliest", "auto.commit.enable": "true", "fetch.min.bytes": "1", "consumer.request.timeout.ms": "2000"}, &resp)
	if err != nil {
		return nil, err
	}
	if resp.ID == "" {
		return nil, errors.New("empty consumer instance ID")
	}
	s := &Session{c, groupPath + "/instances/" + url.PathEscape(resp.ID)}
	if err := c.call(ctx, "POST", s.path+"/subscription", v2Media, v2Media, map[string]any{"topics": []string{c.Topic}}, nil); err != nil {
		s.cleanup()
		return nil, err
	}
	return s, nil
}
func (s *Session) Poll(ctx context.Context) ([]events.Record, error) {
	var records []events.Record
	err := s.client.call(ctx, "GET", s.path+"/records?timeout=2000&max_bytes=1048576", "", jsonMedia, nil, &records)
	return records, err
}
func (s *Session) Close(ctx context.Context) error {
	return s.client.call(ctx, "DELETE", s.path, "", v2Media, nil, nil)
}
func (s *Session) cleanup() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := s.Close(ctx); err != nil && !missingSession(err) {
		log.Printf("consumer close: %v", err)
	}
}

// RunConsumer receives task messages and updates shared statistics.
// Up to three attempts for temporary failures or an expired proxy session.
// This is a bounded retry, not a durable delivery or recovery subsystem.
func missingSession(err error) bool {
	var e *callError
	return errors.As(err, &e) && e.missing
}

func (c *Client) RunConsumer(ctx context.Context, stats *events.Stats) error {
	policy := retry.Policy{Attempts: 3, Delay: time.Second, Temporary: func(err error) bool { return Temporary(err) || missingSession(err) }}
	return policy.Do(ctx, func(ctx context.Context) error {
		err := c.consumeSession(ctx, stats)
		if ctx.Err() == nil && (Temporary(err) || missingSession(err)) {
			log.Printf("Kafka consumer session failed: %v", err)
		}
		return err
	})
}
func (c *Client) consumeSession(ctx context.Context, stats *events.Stats) error {
	session, err := c.Open(ctx)
	if err != nil {
		return err
	}
	defer session.cleanup()
	log.Printf("Kafka consumer subscribed: %s", c.Topic)
	for ctx.Err() == nil {
		records, err := session.Poll(ctx)
		if err != nil {
			return err
		}
		for _, r := range records {
			var e events.Event
			if err := json.Unmarshal(r.Value, &e); err != nil || !e.Valid() {
				log.Printf("invalid task event at offset %d", r.Offset)
				continue
			}
			stats.Record(e.Kind)
			log.Printf("Kafka received: %s task=%d status=%s", e.Kind, e.TaskID, e.Status)
		}
	}
	return ctx.Err()
}
