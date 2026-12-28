package now

import (
	"errors"
	"strings"
	"time"
)

// Go checks weekday names in layouts but discards the day itself.
func namedWeekday(s string) (time.Weekday, bool) {
	if len(s) < 3 || len(s) > len("Wednesday") || ('0' <= s[0] && s[0] <= '9') {
		return 0, false
	}
	for day := time.Sunday; day <= time.Saturday; day++ {
		name := day.String()
		if strings.EqualFold(s, name) || strings.EqualFold(s, name[:3]) {
			return day, true
		}
	}
	return 0, false
}

// Parse in UTC until the date is known. A local gap on the reference
// day must not change the requested hour on another day.
func (now *Now) weekdayPart(part string, wantWeekday bool) (time.Time, string, error) {
	for _, layout := range now.TimeFormats {
		if wantWeekday != (layout == "Mon" || layout == "Monday") {
			continue
		}
		if t, err := time.Parse(layout, part); err == nil {
			return t, layout, nil
		}
	}
	return time.Time{}, "", errors.New("Can't parse string as time: " + part)
}

func (now *Now) parseWeekday(day time.Weekday, index int, parts []string) (time.Time, error) {
	y, m, d := now.Date()
	date := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	var clock time.Time
	for i, part := range parts {
		parsed, layout, err := now.weekdayPart(part, i == index)
		if err != nil {
			return time.Time{}, err
		}
		if i == index {
			continue
		}

		// A clock-only layout gives the same output on another date. A
		// parsed January 1 alone cannot distinguish "1-1" from "5:30PM".
		if parsed.Format(layout) == parsed.AddDate(1, 1, 1).Format(layout) {
			clock = parsed
			continue
		}
		if parsed.Year() == 0 {
			parsed = parsed.AddDate(date.Year(), 0, 0)
		}
		date = parsed
	}
	if clock.IsZero() {
		clock = date
	}

	// Do calendar arithmetic in UTC so a missing local midnight cannot
	// move the start of the week to the previous day.
	start := now.Config.With(date).BeginningOfWeek()
	offset := (int(day) - int(start.Weekday()) + 7) % 7
	y, m, d = start.AddDate(0, 0, offset).Date()
	h, min, sec := clock.Clock()
	result := time.Date(y, m, d, h, min, sec, clock.Nanosecond(), now.Location())
	if result.Weekday() != day {
		return time.Time{}, errors.New("local time falls outside " + day.String())
	}
	return result, nil
}
