package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func okHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusNoContent)
}

func TestRejectDoubleSlashes(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		wantCode int
	}{
		{
			name:     "valid path",
			path:     "/update/gauge/cpu/1",
			wantCode: http.StatusNoContent,
		},
		{
			name:     "trailing slash",
			path:     "/update/gauge/cpu/1/",
			wantCode: http.StatusNoContent,
		},
		{
			name:     "missing metric name",
			path:     "/update/gauge//1",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "multiple empty segments",
			path:     "/update///1",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "multiple leading slashes",
			path:     "////1",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "only slashes",
			path:     "////",
			wantCode: http.StatusNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, tt.path, nil)
			w := httptest.NewRecorder()

			h := RejectDoubleSlashes(http.HandlerFunc(okHandler))
			h.ServeHTTP(w, r)

			assert.Equal(t, tt.wantCode, w.Result().StatusCode)
		})
	}
}
