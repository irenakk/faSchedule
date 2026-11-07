package handler

import (
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, moscow)
}

func TestParseRequest(t *testing.T) {
	tests := []struct {
		name       string
		text       string
		now        time.Time
		wantGroup  string
		wantStart  time.Time
		wantFinish time.Time
		wantErr    error
	}{
		{"normal week", "ПИ22-4в;11-03;11-08", date(2026, 11, 1), "ПИ22-4в", date(2026, 11, 3), date(2026, 11, 8), nil},
		{"spaces around ;", " ПИ22-4в ; 11-03 ; 11-08 ", date(2026, 11, 1), "ПИ22-4в", date(2026, 11, 3), date(2026, 11, 8), nil},
		{"one day", "ПИ22-4в;11-03;11-03", date(2026, 11, 1), "ПИ22-4в", date(2026, 11, 3), date(2026, 11, 3), nil},
		{"range over new year", "ПИ22-4в;12-28;01-10", date(2026, 12, 20), "ПИ22-4в", date(2026, 12, 28), date(2027, 1, 10), nil},
		{"january asked in late december", "ПИ22-4в;01-12;01-17", date(2026, 12, 29), "ПИ22-4в", date(2027, 1, 12), date(2027, 1, 17), nil},
		{"last december asked in january", "ПИ22-4в;12-22;12-27", date(2027, 1, 5), "ПИ22-4в", date(2026, 12, 22), date(2026, 12, 27), nil},
		{"full dates", "ПИ22-4в;2027-02-09;2027-02-14", date(2026, 11, 1), "ПИ22-4в", date(2027, 2, 9), date(2027, 2, 14), nil},
		{"mixed dates", "ПИ22-4в;2027-02-09;02-14", date(2026, 11, 1), "ПИ22-4в", date(2027, 2, 9), date(2027, 2, 14), nil},

		{"no dates", "ПИ22-4в", date(2026, 11, 1), "", time.Time{}, time.Time{}, errFormat},
		{"one date", "ПИ22-4в;11-03", date(2026, 11, 1), "", time.Time{}, time.Time{}, errFormat},
		{"too many parts", "ПИ22-4в;11-03;11-08;11-10", date(2026, 11, 1), "", time.Time{}, time.Time{}, errFormat},
		{"empty group", ";11-03;11-08", date(2026, 11, 1), "", time.Time{}, time.Time{}, errFormat},
		{"plain text", "привет", date(2026, 11, 1), "", time.Time{}, time.Time{}, errFormat},
		{"bad month", "ПИ22-4в;13-01;13-05", date(2026, 11, 1), "", time.Time{}, time.Time{}, errDate},
		{"day.month instead of month-day", "ПИ22-4в;03.11;08.11", date(2026, 11, 1), "", time.Time{}, time.Time{}, errDate},
		{"no such day", "ПИ22-4в;02-30;03-02", date(2026, 11, 1), "", time.Time{}, time.Time{}, errDate},
		{"finish before start", "ПИ22-4в;2026-11-08;2026-11-03", date(2026, 11, 1), "", time.Time{}, time.Time{}, errOrder},
		{"too long", "ПИ22-4в;09-01;12-31", date(2026, 11, 1), "", time.Time{}, time.Time{}, errPeriodLimit},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseRequest(tt.text, tt.now)
			if err != tt.wantErr {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Group != tt.wantGroup || !got.Start.Equal(tt.wantStart) || !got.Finish.Equal(tt.wantFinish) {
				t.Errorf("got %s %s..%s, want %s %s..%s",
					got.Group, got.Start.Format(fullDate), got.Finish.Format(fullDate),
					tt.wantGroup, tt.wantStart.Format(fullDate), tt.wantFinish.Format(fullDate))
			}
		})
	}
}
