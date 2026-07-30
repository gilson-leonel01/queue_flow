package audit

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/seu-usuario/queueflow/internal/platform/dbx"
	"github.com/seu-usuario/queueflow/internal/platform/uuid"
)

type Event struct {
	ID          uuid.UUID
	Service     string
	EventType   string
	AggregateID string
	Payload     any
	OccurredAt  time.Time
}

type Publisher interface {
	Publish(context.Context, Event) error
}

type AsyncPublisher struct {
	logger *slog.Logger
	db     *dbx.DB
	queue  chan Event
	wg     sync.WaitGroup
	once   sync.Once
}

func NewAsyncPublisher(logger *slog.Logger, db *dbx.DB, buffer int) *AsyncPublisher {
	publisher := &AsyncPublisher{logger: logger, db: db, queue: make(chan Event, buffer)}
	publisher.wg.Add(1)
	go publisher.run()
	return publisher
}

func (p *AsyncPublisher) Publish(ctx context.Context, event Event) error {
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}
	select {
	case p.queue <- event:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *AsyncPublisher) Close() {
	p.once.Do(func() {
		close(p.queue)
		p.wg.Wait()
	})
}

func (p *AsyncPublisher) run() {
	defer p.wg.Done()
	for event := range p.queue {
		payload, err := json.Marshal(event.Payload)
		if err != nil {
			p.logger.Error("audit payload marshal failed", "error", err, "event_type", event.EventType)
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_, err = p.db.ExecContext(ctx, `
			INSERT INTO audit_events (id, service, event_type, aggregate_id, payload, occurred_at)
			VALUES (?, ?, ?, ?, ?, ?)
		`, event.ID.String(), event.Service, event.EventType, event.AggregateID, payload, event.OccurredAt)
		cancel()
		if err != nil {
			p.logger.Error("audit event persistence failed", "error", err, "event_type", event.EventType)
		}
	}
}
