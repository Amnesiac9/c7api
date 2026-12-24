package c7api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

type countingLimiter struct{ waits int }

func (l *countingLimiter) Wait() { l.waits++ }

func TestCursorRequestsSkipTheRateLimiter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{}`)
	}))
	defer srv.Close()

	tests := []struct {
		name    string
		method  string
		queries map[string]string
		waits   int
	}{
		{"first cursor page", http.MethodGet, map[string]string{"cursor": "start"}, 0},
		{"later cursor page", http.MethodGet, map[string]string{"cursor": "abc", "updatedAt": "gte:2026-01-01"}, 0},
		{"numbered page", http.MethodGet, map[string]string{"page": "1"}, 1},
		{"empty cursor", http.MethodGet, map[string]string{"cursor": ""}, 1},
		{"no queries", http.MethodGet, nil, 1},
		{"not a list", http.MethodPut, map[string]string{"cursor": "start"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rl := &countingLimiter{}
			if _, err := RequestWithRetryAndRead(tt.method, srv.URL, tt.queries, nil, "tenant", "auth", 0, rl); err != nil {
				t.Fatal(err)
			}
			if rl.waits != tt.waits {
				t.Errorf("waited %d times, want %d", rl.waits, tt.waits)
			}
		})
	}
}

type cursorCustomer struct {
	Id     string  `json:"id"`
	Emails []Email `json:"emails"`
}

func (c cursorCustomer) GetEmails() []Email { return c.Emails }

func TestGetCustomersWithCursorReadsEveryPage(t *testing.T) {
	pages := map[string]string{
		"start": `{"customers": [{"id": "1"}, {"id": "2"}], "cursor": "next"}`,
		"next":  `{"customers": [{"id": "3"}], "cursor": ""}`,
	}
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		page, ok := pages[r.URL.Query().Get("cursor")]
		if !ok || requests > len(pages) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, page)
	}))
	defer srv.Close()
	real := Endpoints
	Endpoints = GetEndpoints(srv.URL)
	defer func() { Endpoints = real }()

	for name, queries := range map[string]map[string]string{"no queries": nil, "with queries": {"q": "smith"}} {
		t.Run(name, func(t *testing.T) {
			requests = 0
			rl := &countingLimiter{}
			got, err := GetCustomersWithCursor[cursorCustomer]("tenant", queries, "auth", 0, rl)
			if err != nil {
				t.Fatal(err)
			}
			if len(*got) != 3 || rl.waits != 0 {
				t.Errorf("got %d customers after %d waits, want 3 after none", len(*got), rl.waits)
			}
			if _, changed := queries["cursor"]; changed {
				t.Error("changed the caller's queries")
			}
		})
	}
}
