package queueflow

import (
	"errors"
	"net/http"

	"github.com/seu-usuario/queueflow/internal/platform/apperr"
	"github.com/seu-usuario/queueflow/internal/platform/httpx"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /queues", h.createQueue)
	mux.HandleFunc("GET /queues", h.listQueues)
	mux.HandleFunc("POST /queues/{queueID}/tickets", h.issueTicket)
	mux.HandleFunc("GET /queues/{queueID}/tickets", h.listTickets)
	mux.HandleFunc("POST /queues/{queueID}/call-next", h.callNext)
	mux.HandleFunc("POST /tickets/{ticketID}/complete", h.completeTicket)
	mux.HandleFunc("GET /queues/{queueID}/stats", h.stats)
	return mux
}

func (h *Handler) createQueue(w http.ResponseWriter, r *http.Request) {
	var input CreateQueueInput
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	queue, err := h.service.CreateQueue(r.Context(), input)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, queue)
}
func (h *Handler) listQueues(w http.ResponseWriter, r *http.Request) {
	queues, err := h.service.ListQueues(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "não foi possível listar as filas")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": queues})
}
func (h *Handler) issueTicket(w http.ResponseWriter, r *http.Request) {
	queueID, err := httpx.UUIDParam(r, "queueID")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_queue_id", "queueID inválido")
		return
	}
	var input CreateTicketInput
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	view, err := h.service.IssueTicket(r.Context(), queueID, input)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, view)
}
func (h *Handler) listTickets(w http.ResponseWriter, r *http.Request) {
	queueID, err := httpx.UUIDParam(r, "queueID")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_queue_id", "queueID inválido")
		return
	}
	tickets, err := h.service.ListTickets(r.Context(), queueID, r.URL.Query().Get("status"))
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": tickets})
}
func (h *Handler) callNext(w http.ResponseWriter, r *http.Request) {
	queueID, err := httpx.UUIDParam(r, "queueID")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_queue_id", "queueID inválido")
		return
	}
	ticket, err := h.service.CallNext(r.Context(), queueID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, ticket)
}
func (h *Handler) completeTicket(w http.ResponseWriter, r *http.Request) {
	ticketID, err := httpx.UUIDParam(r, "ticketID")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_ticket_id", "ticketID inválido")
		return
	}
	ticket, err := h.service.CompleteTicket(r.Context(), ticketID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, ticket)
}
func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	queueID, err := httpx.UUIDParam(r, "queueID")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_queue_id", "queueID inválido")
		return
	}
	stats, err := h.service.Stats(r.Context(), queueID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, stats)
}
func handleError(w http.ResponseWriter, err error) {
	var validation *apperr.ValidationError
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "recurso não encontrado")
	case errors.Is(err, ErrNoWaiting):
		httpx.WriteError(w, http.StatusConflict, "empty_queue", "não existem senhas em espera")
	case errors.Is(err, ErrInvalidStatus):
		httpx.WriteError(w, http.StatusConflict, "invalid_status", "a senha não está em atendimento")
	case errors.As(err, &validation):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "validation_error", validation.Error())
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "erro interno")
	}
}
