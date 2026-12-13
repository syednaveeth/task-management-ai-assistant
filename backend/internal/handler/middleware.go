package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/syed/task-assistant/backend/internal/model"
)

// ErrorResponse is the canonical error envelope returned by all API endpoints.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody holds error code, human-readable message, and optional field details.
type ErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// WriteJSON serializes payload as JSON with the given HTTP status code.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

// WriteError translates domain/validation errors to safe HTTP status codes and JSON envelopes.
func WriteError(w http.ResponseWriter, logger *slog.Logger, err error) {
	var valErr *model.ValidationError
	switch {
	case errors.As(err, &valErr):
		WriteJSON(w, http.StatusUnprocessableEntity, ErrorResponse{
			Error: ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: valErr.Message,
				Details: valErr.Details,
			},
		})
	case errors.Is(err, model.ErrNotFound):
		WriteJSON(w, http.StatusNotFound, ErrorResponse{
			Error: ErrorBody{
				Code:    "NOT_FOUND",
				Message: "Requested resource was not found",
			},
		})
	case errors.Is(err, model.ErrConflict):
		WriteJSON(w, http.StatusConflict, ErrorResponse{
			Error: ErrorBody{
				Code:    "CONFLICT",
				Message: err.Error(),
			},
		})
	case errors.Is(err, model.ErrBadRequest):
		WriteJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: ErrorBody{
				Code:    "BAD_REQUEST",
				Message: err.Error(),
			},
		})
	default:
		if logger != nil {
			logger.Error("unhandled server error", "error", err)
		}
		WriteJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: ErrorBody{
				Code:    "INTERNAL_ERROR",
				Message: "An unexpected internal error occurred",
			},
		})
	}
}

// DecodeJSON reads a strictly bounded single JSON object into dst.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MiB max body
	defer r.Body.Close()

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%w: request body must not be empty", model.ErrBadRequest)
		}
		return fmt.Errorf("%w: %v", model.ErrBadRequest, err)
	}

	// Ensure there are no trailing JSON values after the primary object.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("%w: request body must contain a single JSON object", model.ErrBadRequest)
	}
	return nil
}

// WithMiddleware wraps an HTTP handler with panic recovery, CORS, and structured request logging.
func WithMiddleware(next http.Handler, allowedOrigin string, logger *slog.Logger) http.Handler {
	return recoverMiddleware(corsMiddleware(loggingMiddleware(next, logger), allowedOrigin), logger)
}

func recoverMiddleware(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if logger != nil {
					logger.Error("panic recovered", "panic", rec, "stack", string(debug.Stack()))
				}
				WriteJSON(w, http.StatusInternalServerError, ErrorResponse{
					Error: ErrorBody{
						Code:    "INTERNAL_ERROR",
						Message: "An unexpected internal error occurred",
					},
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func corsMiddleware(next http.Handler, allowedOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if allowedOrigin != "" {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if logger != nil {
			logger.Info("http request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}
	})
}
