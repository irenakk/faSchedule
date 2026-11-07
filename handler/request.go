package handler

import (
	"strings"
	"time"
)

// The university works on Moscow time, and the bot may run on a server in another zone.
var moscow = time.FixedZone("MSK", 3*60*60)

// maxPeriod is the longest range the bot will ask for in one message.
// Every class is sent as a separate message, so a longer range floods the chat.
const maxPeriod = 31

const (
	shortDate = "01-02"
	fullDate  = "2006-01-02"
)

// userError is an error whose text can be shown to the user as is.
type userError string

func (e userError) Error() string { return string(e) }

const (
	errFormat      = userError("Не понял запрос.")
	errDate        = userError("Не понял дату. Нужен формат ММ-ДД, например 11-03, или ГГГГ-ММ-ДД.")
	errOrder       = userError("Дата окончания раньше даты начала.")
	errPeriodLimit = userError("Слишком длинный период, можно не больше 31 дня за раз.")
)

type scheduleRequest struct {
	Group  string
	Start  time.Time
	Finish time.Time
}

// parseRequest parses a message like "ПИ22-4в;11-03;11-08".
// Dates are MM-DD or YYYY-MM-DD. For MM-DD the year is picked automatically:
// the start date gets the year that puts it closest to today, and the finish date
// is the first such day on or after the start (so "12-28;01-10" spans the new year).
func parseRequest(text string, now time.Time) (scheduleRequest, error) {
	parts := strings.Split(text, ";")
	if len(parts) != 3 {
		return scheduleRequest{}, errFormat
	}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	group := parts[0]
	if group == "" {
		return scheduleRequest{}, errFormat
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, moscow)

	start, ok := parseFullDate(parts[1])
	if !ok {
		month, day, ok := parseShortDate(parts[1])
		if !ok {
			return scheduleRequest{}, errDate
		}
		start, ok = closestDate(month, day, today)
		if !ok {
			return scheduleRequest{}, errDate
		}
	}

	finish, ok := parseFullDate(parts[2])
	if !ok {
		month, day, ok := parseShortDate(parts[2])
		if !ok {
			return scheduleRequest{}, errDate
		}
		finish, ok = firstDateOnOrAfter(month, day, start)
		if !ok {
			return scheduleRequest{}, errDate
		}
	}

	if finish.Before(start) {
		return scheduleRequest{}, errOrder
	}
	if finish.After(start.AddDate(0, 0, maxPeriod)) {
		return scheduleRequest{}, errPeriodLimit
	}

	return scheduleRequest{Group: group, Start: start, Finish: finish}, nil
}

func parseFullDate(s string) (time.Time, bool) {
	t, err := time.ParseInLocation(fullDate, s, moscow)
	return t, err == nil
}

func parseShortDate(s string) (time.Month, int, bool) {
	t, err := time.Parse(shortDate, s)
	if err != nil {
		return 0, 0, false
	}
	return t.Month(), t.Day(), true
}

// validDate builds the date and reports false if it doesn't exist in that year (Feb 29).
func validDate(year int, month time.Month, day int) (time.Time, bool) {
	t := time.Date(year, month, day, 0, 0, 0, 0, moscow)
	return t, t.Month() == month && t.Day() == day
}

// closestDate tries last year, this year and next year and returns the date closest to today.
func closestDate(month time.Month, day int, today time.Time) (time.Time, bool) {
	var best time.Time
	found := false
	for year := today.Year() - 1; year <= today.Year()+1; year++ {
		t, ok := validDate(year, month, day)
		if !ok {
			continue
		}
		if !found || absDuration(t.Sub(today)) < absDuration(best.Sub(today)) {
			best, found = t, true
		}
	}
	return best, found
}

// firstDateOnOrAfter returns the first month/day date that is not before from.
func firstDateOnOrAfter(month time.Month, day int, from time.Time) (time.Time, bool) {
	for year := from.Year(); year <= from.Year()+4; year++ {
		t, ok := validDate(year, month, day)
		if ok && !t.Before(from) {
			return t, true
		}
	}
	return time.Time{}, false
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
