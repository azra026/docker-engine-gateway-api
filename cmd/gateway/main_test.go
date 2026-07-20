package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIKeyAuth(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	handler := apiKeyAuth("correct-horse-battery-staple", next)

	for _, test := range []struct {
		name string
		key  string
		want int
	}{
		{name: "missing key", want: http.StatusUnauthorized},
		{name: "wrong key", key: "wrong", want: http.StatusUnauthorized},
		{name: "valid key", key: "correct-horse-battery-staple", want: http.StatusNoContent},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/version", nil)
			req.Header.Set("X-API-Key", test.key)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != test.want {
				t.Fatalf("status = %d, want %d", res.Code, test.want)
			}
		})
	}
}
