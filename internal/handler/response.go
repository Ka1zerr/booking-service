package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"room-booking/internal/model"
)

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func respondError(w http.ResponseWriter, err error) {
	var appErr *model.AppError
	if errors.As(err, &appErr) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(appErr.Status)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]string{
				"code":    appErr.Code,
				"message": appErr.Message,
			},
		})
		return
	}
	// Unexpected error
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(500)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]string{
			"code":    model.CodeInternalError,
			"message": "internal server error",
		},
	})
}

func decodeJSON(r *http.Request, v interface{}) error {
	if r.Body == nil {
		return model.ErrInvalidRequest("request body is required")
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		return model.ErrInvalidRequest("invalid JSON: " + err.Error())
	}
	return nil
}
