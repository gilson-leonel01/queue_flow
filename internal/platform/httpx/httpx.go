package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/seu-usuario/queueflow/internal/platform/uuid"
)

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, ErrorResponse{Error: ErrorBody{Code: code, Message: message}})
}

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.As(err, &syntaxErr):
			return fmt.Errorf("JSON inválido na posição %d", syntaxErr.Offset)
		case errors.As(err, &typeErr):
			return fmt.Errorf("tipo inválido para o campo %q", typeErr.Field)
		case errors.Is(err, io.EOF):
			return errors.New("corpo da requisição vazio")
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			return fmt.Errorf("campo desconhecido %s", err.Error()[20:])
		default:
			return errors.New("corpo JSON inválido")
		}
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("apenas um objeto JSON é permitido")
	}
	return nil
}

func UUIDParam(r *http.Request, name string) (uuid.UUID, error) { return uuid.Parse(r.PathValue(name)) }

func IntQuery(r *http.Request, name string, fallback, minValue, maxValue int) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < minValue || value > maxValue {
		return 0, fmt.Errorf("%s deve estar entre %d e %d", name, minValue, maxValue)
	}
	return value, nil
}

func FloatQuery(r *http.Request, name string) (float64, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0, fmt.Errorf("%s é obrigatório", name)
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("%s inválido", name)
	}
	return value, nil
}
