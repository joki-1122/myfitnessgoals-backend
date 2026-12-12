package requests

import "time"

func parseAnalyticsDate(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, errInvalidAnalyticsDate
}

var errInvalidAnalyticsDate = &analyticsDateParseError{}

type analyticsDateParseError struct{}

func (e *analyticsDateParseError) Error() string {
	return "invalid analytics date"
}
