package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"room-booking/internal/model"
)

func TestInfoEndpoint(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /_info", func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 200, map[string]string{"status": "ok"})
	})

	req := httptest.NewRequest("GET", "/_info", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}

func TestRespondJSON(t *testing.T) {
	w := httptest.NewRecorder()
	respondJSON(w, 200, map[string]string{"key": "value"})

	assert.Equal(t, 200, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	assert.Contains(t, w.Body.String(), `"key"`)
	assert.Contains(t, w.Body.String(), `"value"`)
}

func TestRespondJSON_NilData(t *testing.T) {
	w := httptest.NewRecorder()
	respondJSON(w, 204, nil)
	assert.Equal(t, 204, w.Code)
}

func TestRespondError_AppError(t *testing.T) {
	w := httptest.NewRecorder()
	err := model.ErrInvalidRequest("bad input")
	respondError(w, err)

	assert.Equal(t, 400, w.Code)
	assert.Contains(t, w.Body.String(), model.CodeInvalidRequest)
	assert.Contains(t, w.Body.String(), "bad input")
}

func TestRespondError_GenericError(t *testing.T) {
	w := httptest.NewRecorder()
	respondError(w, assert.AnError)

	assert.Equal(t, 500, w.Code)
	assert.Contains(t, w.Body.String(), model.CodeInternalError)
}
