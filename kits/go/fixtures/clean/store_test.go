package clean

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPing(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	ok, err := Ping(t.Context(), srv.Client(), srv.URL)
	if err != nil {
		t.Fatalf("Ping: %v", err)
	}

	if !ok {
		t.Fatal("Ping reported the server as down")
	}
}
