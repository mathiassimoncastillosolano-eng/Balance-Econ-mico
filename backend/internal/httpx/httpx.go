// Package httpx reúne utilidades HTTP: JSON, errores de negocio y middlewares.
package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

// AppError es un error de negocio controlado, seguro para mostrar al usuario.
type AppError struct {
	Status  int
	Message string
	Field   string
}

func (e *AppError) Error() string { return e.Message }

func newErr(status int, msg string, field []string) *AppError {
	e := &AppError{Status: status, Message: msg}
	if len(field) > 0 {
		e.Field = field[0]
	}
	return e
}

func BadRequest(msg string, field ...string) *AppError {
	return newErr(http.StatusBadRequest, msg, field)
}
func Unauthorized(msg string, field ...string) *AppError {
	return newErr(http.StatusUnauthorized, msg, field)
}
func Forbidden(msg string) *AppError                 { return newErr(http.StatusForbidden, msg, nil) }
func NotFound(msg string) *AppError                  { return newErr(http.StatusNotFound, msg, nil) }
func Conflict(msg string, field ...string) *AppError { return newErr(http.StatusConflict, msg, field) }
func Invalid(msg string, field ...string) *AppError {
	return newErr(http.StatusUnprocessableEntity, msg, field)
}
func TooMany(msg string) *AppError { return newErr(http.StatusTooManyRequests, msg, nil) }

type errorBody struct {
	Error struct {
		Message string `json:"message"`
		Field   string `json:"field,omitempty"`
	} `json:"error"`
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func NoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }

// Error traduce cualquier error a una respuesta JSON. Los no controlados se registran y devuelven 500 genérico.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	var app *AppError
	if !errors.As(err, &app) {
		slog.Error("error no controlado", "err", err, "path", r.URL.Path, "method", r.Method)
		app = &AppError{Status: http.StatusInternalServerError, Message: "Ocurrió un error inesperado. Inténtalo nuevamente."}
	}
	var b errorBody
	b.Error.Message = app.Message
	b.Error.Field = app.Field
	JSON(w, app.Status, b)
}

const maxBody = 1 << 20 // 1 MiB

// Decode lee un cuerpo JSON estricto: sin campos desconocidos, un solo valor y tamaño acotado.
func Decode(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return &AppError{Status: http.StatusRequestEntityTooLarge, Message: "El cuerpo de la solicitud es demasiado grande."}
		}
		return BadRequest("El cuerpo de la solicitud no es un JSON válido.")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return BadRequest("El cuerpo de la solicitud no es un JSON válido.")
	}
	return nil
}
