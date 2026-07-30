package queueflow

import (
	"errors"
	"time"

	"github.com/seu-usuario/queueflow/internal/platform/uuid"
)

var (
	ErrNotFound      = errors.New("resource not found")
	ErrNoWaiting     = errors.New("no waiting tickets")
	ErrInvalidStatus = errors.New("invalid ticket status")
)

type Queue struct {
	ID                    uuid.UUID `db:"id" json:"id"`
	Name                  string    `db:"name" json:"name"`
	AverageServiceMinutes float64   `db:"average_service_minutes" json:"average_service_minutes"`
	CompletedCount        int       `db:"completed_count" json:"completed_count"`
	CreatedAt             time.Time `db:"created_at" json:"created_at"`
}

type Ticket struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	QueueID      uuid.UUID  `db:"queue_id" json:"queue_id"`
	CustomerName string     `db:"customer_name" json:"customer_name"`
	Priority     int        `db:"priority" json:"priority"`
	Status       string     `db:"status" json:"status"`
	JoinedAt     time.Time  `db:"joined_at" json:"joined_at"`
	CalledAt     *time.Time `db:"called_at" json:"called_at,omitempty"`
	CompletedAt  *time.Time `db:"completed_at" json:"completed_at,omitempty"`
}

type TicketView struct {
	Ticket
	PeopleAhead         int `json:"people_ahead"`
	EstimatedWaitMinute int `json:"estimated_wait_minutes"`
}

type QueueStats struct {
	QueueID                uuid.UUID `json:"queue_id"`
	Waiting                int       `json:"waiting"`
	Serving                int       `json:"serving"`
	CompletedToday         int       `json:"completed_today"`
	AverageServiceMinutes  float64   `json:"average_service_minutes"`
	EstimatedClearanceMins int       `json:"estimated_clearance_minutes"`
}

type CreateQueueInput struct {
	Name                  string  `json:"name"`
	AverageServiceMinutes float64 `json:"average_service_minutes"`
}

type CreateTicketInput struct {
	CustomerName string `json:"customer_name"`
	Priority     int    `json:"priority"`
}
