package c7api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

type countingLimiter struct{ waits int }

func (l *countingLimiter) Wait() { l.waits++ }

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
			rl := &countingLimiter{}
			for _, limiter := range []genericRateLimiter{nil, rl} {
				requests = 0
				got, err := GetCustomersWithCursor[cursorCustomer]("tenant", queries, "auth", 0, limiter)
				if err != nil {
					t.Fatal(err)
				}
				if len(*got) != 3 {
					t.Errorf("got %d customers, want 3", len(*got))
				}
			}
			if rl.waits != len(pages) {
				t.Errorf("waited %d times, want once per page", rl.waits)
			}
			if _, changed := queries["cursor"]; changed {
				t.Error("changed the caller's queries")
			}
		})
	}
}
