package delivery

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"cleannest/internal/domain"
)

// decodeJSON membaca payload JSON dari request body ke struct tujuan.
func decodeJSON(r *http.Request, dst interface{}) error {
	if r.Body == nil {
		return errors.New("body request kosong")
	}
	return json.NewDecoder(r.Body).Decode(dst)
}

// parseIDParam mengambil path parameter integer positif dari request.
func parseIDParam(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, domain.ErrInvalidInput
	}
	return id, nil
}

// APIResponse adalah format standar respons JSON seluruh endpoint.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// SendJSON menulis respons sukses dalam format JSON.
func SendJSON(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// SendError menulis respons error dengan status kode eksplisit.
func SendError(w http.ResponseWriter, statusCode int, message string, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	errString := ""
	if err != nil {
		errString = err.Error()
	}
	_ = json.NewEncoder(w).Encode(APIResponse{
		Success: false,
		Message: message,
		Error:   errString,
	})
}

// HandleError memetakan domain error ke HTTP status code secara terpusat.
func HandleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		SendError(w, http.StatusNotFound, err.Error(), err)
	case errors.Is(err, domain.ErrUnauthorized), errors.Is(err, domain.ErrInvalidCredentials):
		SendError(w, http.StatusUnauthorized, err.Error(), err)
	case errors.Is(err, domain.ErrForbidden):
		SendError(w, http.StatusForbidden, err.Error(), err)
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		SendError(w, http.StatusConflict, err.Error(), err)
	case errors.Is(err, domain.ErrInvalidInput):
		SendError(w, http.StatusBadRequest, err.Error(), err)
	case errors.Is(err, domain.ErrInvalidStatusTransition),
		errors.Is(err, domain.ErrOrderNotFullyPaid),
		errors.Is(err, domain.ErrServiceInactive),
		errors.Is(err, domain.ErrOrderAlreadyCancelled),
		errors.Is(err, domain.ErrPaymentExceedsTotal):
		SendError(w, http.StatusUnprocessableEntity, err.Error(), err)
	default:
		log.Printf("[ERROR] unexpected error: %v", err)
		SendError(w, http.StatusInternalServerError, "terjadi kesalahan internal pada server", nil)
	}
}
