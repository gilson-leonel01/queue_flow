package queueflow

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/seu-usuario/queueflow/internal/platform/apperr"
	"github.com/seu-usuario/queueflow/internal/platform/audit"
	"github.com/seu-usuario/queueflow/internal/platform/uuid"
)

type Service struct {
	repository Repository
	audit      audit.Publisher
}

func NewService(repository Repository, publisher audit.Publisher) *Service {
	return &Service{repository: repository, audit: publisher}
}

func (s *Service) CreateQueue(ctx context.Context, input CreateQueueInput) (Queue, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || len(input.Name) > 120 {
		return Queue{}, apperr.Validationf("name deve ter entre 1 e 120 caracteres")
	}
	if input.AverageServiceMinutes < 1 || input.AverageServiceMinutes > 240 {
		return Queue{}, apperr.Validationf("average_service_minutes deve estar entre 1 e 240")
	}
	queue := Queue{
		ID:                    uuid.New(),
		Name:                  input.Name,
		AverageServiceMinutes: input.AverageServiceMinutes,
		CreatedAt:             time.Now().UTC(),
	}
	created, err := s.repository.CreateQueue(ctx, queue)
	if err != nil {
		return Queue{}, err
	}
	_ = s.audit.Publish(ctx, audit.Event{Service: "queueflow", EventType: "queue.created", AggregateID: created.ID.String(), Payload: created})
	return created, nil
}

func (s *Service) ListQueues(ctx context.Context) ([]Queue, error) {
	return s.repository.ListQueues(ctx)
}

func (s *Service) IssueTicket(ctx context.Context, queueID uuid.UUID, input CreateTicketInput) (TicketView, error) {
	input.CustomerName = strings.TrimSpace(input.CustomerName)
	if input.CustomerName == "" || len(input.CustomerName) > 120 {
		return TicketView{}, apperr.Validationf("customer_name deve ter entre 1 e 120 caracteres")
	}
	if input.Priority < 0 || input.Priority > 3 {
		return TicketView{}, apperr.Validationf("priority deve estar entre 0 e 3")
	}
	queue, err := s.repository.GetQueue(ctx, queueID)
	if err != nil {
		return TicketView{}, err
	}
	ticket := Ticket{
		ID:           uuid.New(),
		QueueID:      queueID,
		CustomerName: input.CustomerName,
		Priority:     input.Priority,
		Status:       "waiting",
		JoinedAt:     time.Now().UTC(),
	}
	created, err := s.repository.CreateTicket(ctx, ticket)
	if err != nil {
		return TicketView{}, err
	}
	ahead, err := s.repository.CountPeopleAhead(ctx, created)
	if err != nil {
		return TicketView{}, err
	}
	view := TicketView{
		Ticket:              created,
		PeopleAhead:         ahead,
		EstimatedWaitMinute: EstimateWaitMinutes(ahead, queue.AverageServiceMinutes),
	}
	_ = s.audit.Publish(ctx, audit.Event{Service: "queueflow", EventType: "ticket.issued", AggregateID: created.ID.String(), Payload: view})
	return view, nil
}

func EstimateWaitMinutes(peopleAhead int, averageServiceMinutes float64) int {
	if peopleAhead <= 0 || averageServiceMinutes <= 0 {
		return 0
	}
	return int(math.Ceil(float64(peopleAhead) * averageServiceMinutes))
}

func (s *Service) ListTickets(ctx context.Context, queueID uuid.UUID, status string) ([]Ticket, error) {
	if status != "" && status != "waiting" && status != "serving" && status != "completed" {
		return nil, apperr.Validationf("status deve ser waiting, serving ou completed")
	}
	if _, err := s.repository.GetQueue(ctx, queueID); err != nil {
		return nil, err
	}
	return s.repository.ListTickets(ctx, queueID, status)
}

func (s *Service) CallNext(ctx context.Context, queueID uuid.UUID) (Ticket, error) {
	if _, err := s.repository.GetQueue(ctx, queueID); err != nil {
		return Ticket{}, err
	}
	ticket, err := s.repository.CallNext(ctx, queueID)
	if err != nil {
		return Ticket{}, err
	}
	_ = s.audit.Publish(ctx, audit.Event{Service: "queueflow", EventType: "ticket.called", AggregateID: ticket.ID.String(), Payload: ticket})
	return ticket, nil
}

func (s *Service) CompleteTicket(ctx context.Context, ticketID uuid.UUID) (Ticket, error) {
	ticket, err := s.repository.CompleteTicket(ctx, ticketID)
	if err != nil {
		return Ticket{}, err
	}
	_ = s.audit.Publish(ctx, audit.Event{Service: "queueflow", EventType: "ticket.completed", AggregateID: ticket.ID.String(), Payload: ticket})
	return ticket, nil
}

func (s *Service) Stats(ctx context.Context, queueID uuid.UUID) (QueueStats, error) {
	return s.repository.Stats(ctx, queueID)
}
