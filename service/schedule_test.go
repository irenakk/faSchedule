package service

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestService(t *testing.T, handler http.HandlerFunc) ScheduleService {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewScheduleService(server.URL)
}

func TestGetGroupNotFound(t *testing.T) {
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[]`))
	})

	_, err := s.GetGroup("НЕТ-ТАКОЙ")
	if !errors.Is(err, ErrGroupNotFound) {
		t.Fatalf("err = %v, want ErrGroupNotFound", err)
	}
}

func TestGetGroupPrefersExactMatch(t *testing.T) {
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("term"); got != "пи22-4в" {
			t.Errorf("term = %q", got)
		}
		w.Write([]byte(`[{"id":"1","label":"ПИ22-4в1"},{"id":"2","label":"ПИ22-4в"}]`))
	})

	group, err := s.GetGroup("пи22-4в")
	if err != nil {
		t.Fatal(err)
	}
	if group.Id != "2" {
		t.Errorf("got group %s, want 2", group.Id)
	}
}

func TestServerErrorIsReturned(t *testing.T) {
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "oops", http.StatusInternalServerError)
	})

	if _, err := s.GetGroup("ПИ22-4в"); err == nil {
		t.Fatal("expected an error for status 500")
	}
	if _, err := s.GetSchedules("2", time.Now(), time.Now()); err == nil {
		t.Fatal("expected an error for status 500")
	}
}

func TestGetSchedulesSendsDates(t *testing.T) {
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/schedule/group/2" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("start") != "2026-12-28" || q.Get("finish") != "2027-01-10" {
			t.Errorf("start = %s, finish = %s", q.Get("start"), q.Get("finish"))
		}
		w.Write([]byte(`[{"discipline":"Базы данных"}]`))
	})

	start := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	finish := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
	classes, err := s.GetSchedules("2", start, finish)
	if err != nil {
		t.Fatal(err)
	}
	if len(classes) != 1 || classes[0].Discipline != "Базы данных" {
		t.Errorf("got %+v", classes)
	}
}
