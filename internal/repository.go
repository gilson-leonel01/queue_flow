package queueflow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/seu-usuario/queueflow/internal/platform/dbx"
	"github.com/seu-usuario/queueflow/internal/platform/uuid"
)

type Repository interface {
	CreateQueue(context.Context, Queue) (Queue, error)
	ListQueues(context.Context) ([]Queue, error)
	GetQueue(context.Context, uuid.UUID) (Queue, error)
	CreateTicket(context.Context, Ticket) (Ticket, error)
	CountPeopleAhead(context.Context, Ticket) (int, error)
	ListTickets(context.Context, uuid.UUID, string) ([]Ticket, error)
	CallNext(context.Context, uuid.UUID) (Ticket, error)
	CompleteTicket(context.Context, uuid.UUID) (Ticket, error)
	Stats(context.Context, uuid.UUID) (QueueStats, error)
}

type PostgresRepository struct {
	db *dbx.DB
}

func NewPostgresRepository(db *dbx.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateQueue(ctx context.Context, queue Queue) (Queue, error) {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO service_queues (id, name, average_service_minutes, completed_count, created_at)
		VALUES ($1, $2, $3, 0, $4)
	`, queue.ID, queue.Name, queue.AverageServiceMinutes, queue.CreatedAt)
	if err != nil {
		return Queue{}, fmt.Errorf("create queue: %w", err)
	}
	return queue, nil
}

func (r *PostgresRepository) ListQueues(ctx context.Context) ([]Queue, error) {
	var queues []Queue
	if err := r.db.SelectContext(ctx, &queues, `
		SELECT id, name, average_service_minutes, completed_count, created_at
		FROM service_queues ORDER BY created_at DESC
	`); err != nil {
		return nil, fmt.Errorf("list queues: %w", err)
	}
	return queues, nil
}

func (r *PostgresRepository) GetQueue(ctx context.Context, id uuid.UUID) (Queue, error) {
	var queue Queue
	if err := r.db.GetContext(ctx, &queue, `
		SELECT id, name, average_service_minutes, completed_count, created_at
		FROM service_queues WHERE id = $1
	`, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Queue{}, ErrNotFound
		}
		return Queue{}, fmt.Errorf("get queue: %w", err)
	}
	return queue, nil
}

func (r *PostgresRepository) CreateTicket(ctx context.Context, ticket Ticket) (Ticket, error) {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO tickets (id, queue_id, customer_name, priority, status, joined_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, ticket.ID, ticket.QueueID, ticket.CustomerName, ticket.Priority, ticket.Status, ticket.JoinedAt)
	if err != nil {
		return Ticket{}, fmt.Errorf("create ticket: %w", err)
	}
	return ticket, nil
}

func (r *PostgresRepository) CountPeopleAhead(ctx context.Context, ticket Ticket) (int, error) {
	var count int
	if err := r.db.GetContext(ctx, &count, `
		SELECT COUNT(*) FROM tickets
		WHERE queue_id = $1 AND status = 'waiting'
		AND (priority > $2 OR (priority = $2 AND joined_at < $3))
	`, ticket.QueueID, ticket.Priority, ticket.JoinedAt); err != nil {
		return 0, fmt.Errorf("count people ahead: %w", err)
	}
	return count, nil
}

func (r *PostgresRepository) ListTickets(ctx context.Context, queueID uuid.UUID, status string) ([]Ticket, error) {
	query := `
		SELECT id, queue_id, customer_name, priority, status, joined_at, called_at, completed_at
		FROM tickets WHERE queue_id = $1`
	args := []any{queueID}
	if status != "" {
		query += " AND status = $2"
		args = append(args, status)
	}
	query += " ORDER BY priority DESC, joined_at ASC"
	var tickets []Ticket
	if err := r.db.SelectContext(ctx, &tickets, query, args...); err != nil {
		return nil, fmt.Errorf("list tickets: %w", err)
	}
	return tickets, nil
}

func (r *PostgresRepository) CallNext(ctx context.Context, queueID uuid.UUID) (Ticket, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return Ticket{}, fmt.Errorf("begin call-next transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var ticket Ticket
	if err := tx.GetContext(ctx, &ticket, `
		SELECT id, queue_id, customer_name, priority, status, joined_at, called_at, completed_at
		FROM tickets
		WHERE queue_id = $1 AND status = 'waiting'
		ORDER BY priority DESC, joined_at ASC
		FOR UPDATE SKIP LOCKED
		LIMIT 1
	`, queueID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Ticket{}, ErrNoWaiting
		}
		return Ticket{}, fmt.Errorf("select next ticket: %w", err)
	}

	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, `
		UPDATE tickets SET status = 'serving', called_at = $2 WHERE id = $1
	`, ticket.ID, now); err != nil {
		return Ticket{}, fmt.Errorf("call next ticket: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Ticket{}, fmt.Errorf("commit call-next transaction: %w", err)
	}
	ticket.Status = "serving"
	ticket.CalledAt = &now
	return ticket, nil
}

func (r *PostgresRepository) CompleteTicket(ctx context.Context, ticketID uuid.UUID) (Ticket, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return Ticket{}, fmt.Errorf("begin complete transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var ticket Ticket
	if err := tx.GetContext(ctx, &ticket, `
		SELECT id, queue_id, customer_name, priority, status, joined_at, called_at, completed_at
		FROM tickets WHERE id = $1 FOR UPDATE
	`, ticketID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Ticket{}, ErrNotFound
		}
		return Ticket{}, fmt.Errorf("get ticket for completion: %w", err)
	}
	if ticket.Status != "serving" || ticket.CalledAt == nil {
		return Ticket{}, ErrInvalidStatus
	}

	now := time.Now().UTC()
	minutes := math.Max(1, now.Sub(*ticket.CalledAt).Minutes())
	if _, err := tx.ExecContext(ctx, `
		UPDATE tickets SET status = 'completed', completed_at = $2 WHERE id = $1
	`, ticket.ID, now); err != nil {
		return Ticket{}, fmt.Errorf("complete ticket: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE service_queues
		SET average_service_minutes = ((average_service_minutes * completed_count) + $2) / (completed_count + 1),
			completed_count = completed_count + 1
		WHERE id = $1
	`, ticket.QueueID, minutes); err != nil {
		return Ticket{}, fmt.Errorf("update queue average: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Ticket{}, fmt.Errorf("commit completion transaction: %w", err)
	}
	ticket.Status = "completed"
	ticket.CompletedAt = &now
	return ticket, nil
}

func (r *PostgresRepository) Stats(ctx context.Context, queueID uuid.UUID) (QueueStats, error) {
	queue, err := r.GetQueue(ctx, queueID)
	if err != nil {
		return QueueStats{}, err
	}
	stats := QueueStats{QueueID: queueID, AverageServiceMinutes: queue.AverageServiceMinutes}
	if err := r.db.GetContext(ctx, &stats.Waiting, `SELECT COUNT(*) FROM tickets WHERE queue_id = $1 AND status = 'waiting'`, queueID); err != nil {
		return QueueStats{}, fmt.Errorf("count waiting: %w", err)
	}
	if err := r.db.GetContext(ctx, &stats.Serving, `SELECT COUNT(*) FROM tickets WHERE queue_id = $1 AND status = 'serving'`, queueID); err != nil {
		return QueueStats{}, fmt.Errorf("count serving: %w", err)
	}
	if err := r.db.GetContext(ctx, &stats.CompletedToday, `
		SELECT COUNT(*) FROM tickets WHERE queue_id = $1 AND status = 'completed' AND completed_at >= CURRENT_DATE
	`, queueID); err != nil {
		return QueueStats{}, fmt.Errorf("count completed today: %w", err)
	}
	stats.EstimatedClearanceMins = int(math.Ceil(float64(stats.Waiting) * queue.AverageServiceMinutes))
	return stats, nil
}
