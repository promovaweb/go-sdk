// Package scheduler provides a distributed cron scheduler built on top of
// cache.Store and queue.Queue using only the Go standard library.
package scheduler

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ErrInvalidCron is returned when a cron expression cannot be parsed.
var ErrInvalidCron = errors.New("scheduler: invalid cron expression")

const (
	maxSearchYears = 8
)

// Schedule represents a parsed 5-field cron expression
// (minute, hour, day-of-month, month, day-of-week).
type Schedule struct {
	expr        string
	minutes     [60]bool
	hours       [24]bool
	days        [32]bool // 1..31
	months      [13]bool // 1..12
	weekdays    [7]bool  // 0..6 (Sunday=0)
	domWildcard bool
	dowWildcard bool
}

// String returns the original cron expression used to build the Schedule.
func (s *Schedule) String() string {
	if s == nil {
		return ""
	}
	return s.expr
}

// EveryMinute returns the cron expression that triggers every minute ("* * * * *").
func EveryMinute() string {
	return "* * * * *"
}

// Hourly returns the cron expression that triggers at minute 0 of every hour ("0 * * * *").
func Hourly() string {
	return "0 * * * *"
}

// DailyAt returns the cron expression that triggers every day at hour:minute.
func DailyAt(hour, minute int) string {
	return fmt.Sprintf("%d %d * * *", minute, hour)
}

// WeeklyOn returns the cron expression that triggers every week on weekday at hour:minute.
func WeeklyOn(weekday time.Weekday, hour, minute int) string {
	return fmt.Sprintf("%d %d * * %d", minute, hour, int(weekday))
}

// ParseCron parses a standard 5-field cron expression or one of the supported
// shortcuts (@hourly, @daily, @weekly, @monthly).
func ParseCron(expr string) (*Schedule, error) {
	raw := strings.TrimSpace(expr)
	if raw == "" {
		return nil, fmt.Errorf("%w: empty expression", ErrInvalidCron)
	}

	expanded := expandShortcut(raw)
	fields := strings.Fields(expanded)
	if len(fields) != 5 {
		return nil, fmt.Errorf("%w: expected 5 fields, got %d in %q", ErrInvalidCron, len(fields), raw)
	}

	s := &Schedule{
		expr:        raw,
		domWildcard: fields[2] == "*",
		dowWildcard: fields[4] == "*",
	}

	if err := parseField(fields[0], 0, 59, false, s.minutes[:]); err != nil {
		return nil, fmt.Errorf("%w: minute field %q: %v", ErrInvalidCron, fields[0], err)
	}
	if err := parseField(fields[1], 0, 23, false, s.hours[:]); err != nil {
		return nil, fmt.Errorf("%w: hour field %q: %v", ErrInvalidCron, fields[1], err)
	}
	if err := parseField(fields[2], 1, 31, false, s.days[:]); err != nil {
		return nil, fmt.Errorf("%w: day-of-month field %q: %v", ErrInvalidCron, fields[2], err)
	}
	if err := parseField(fields[3], 1, 12, false, s.months[:]); err != nil {
		return nil, fmt.Errorf("%w: month field %q: %v", ErrInvalidCron, fields[3], err)
	}
	if err := parseField(fields[4], 0, 6, true, s.weekdays[:]); err != nil {
		return nil, fmt.Errorf("%w: day-of-week field %q: %v", ErrInvalidCron, fields[4], err)
	}

	return s, nil
}

func expandShortcut(expr string) string {
	switch strings.ToLower(expr) {
	case "@hourly":
		return "0 * * * *"
	case "@daily":
		return "0 0 * * *"
	case "@weekly":
		return "0 0 * * 0"
	case "@monthly":
		return "0 0 1 * *"
	default:
		return expr
	}
}

func parseField(field string, minVal, maxVal int, allowSevenAsSunday bool, target []bool) error {
	parts := strings.Split(field, ",")
	for _, part := range parts {
		if part == "" {
			return errors.New("empty list item")
		}
		if err := parsePart(part, minVal, maxVal, allowSevenAsSunday, target); err != nil {
			return err
		}
	}
	return nil
}

func parsePart(part string, minVal, maxVal int, allowSevenAsSunday bool, target []bool) error {
	step := 1
	rangePart := part

	if slashIdx := strings.IndexByte(part, '/'); slashIdx >= 0 {
		if strings.IndexByte(part[slashIdx+1:], '/') >= 0 {
			return fmt.Errorf("multiple '/' in %q", part)
		}
		rangePart = part[:slashIdx]
		stepStr := part[slashIdx+1:]
		n, err := strconv.Atoi(stepStr)
		if err != nil || n <= 0 {
			return fmt.Errorf("invalid step %q", stepStr)
		}
		step = n
	}

	var start, end int
	switch {
	case rangePart == "*":
		start = minVal
		end = maxVal
	case strings.Contains(rangePart, "-"):
		bounds := strings.Split(rangePart, "-")
		if len(bounds) != 2 || bounds[0] == "" || bounds[1] == "" {
			return fmt.Errorf("invalid range %q", rangePart)
		}
		var err error
		start, err = parseValue(bounds[0], minVal, maxVal, allowSevenAsSunday)
		if err != nil {
			return err
		}
		end, err = parseValue(bounds[1], minVal, maxVal, allowSevenAsSunday)
		if err != nil {
			return err
		}
		if allowSevenAsSunday && bounds[1] == "7" && end == 0 {
			// Allow ranges ending in 7 (Sunday), e.g., 5-7 -> Fri, Sat, Sun.
			end = 7
		}
		if start > end {
			return fmt.Errorf("range start %d greater than end %d", start, end)
		}
	default:
		val, err := parseValue(rangePart, minVal, maxVal, allowSevenAsSunday)
		if err != nil {
			return err
		}
		start = val
		if strings.Contains(part, "/") {
			end = maxVal
		} else {
			end = val
		}
	}

	for v := start; v <= end; v += step {
		idx := v
		if allowSevenAsSunday && idx == 7 {
			idx = 0
		}
		target[idx] = true
	}
	return nil
}

func parseValue(s string, minVal, maxVal int, allowSevenAsSunday bool) (int, error) {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", s)
	}
	if allowSevenAsSunday && v == 7 {
		return 0, nil
	}
	if v < minVal || v > maxVal {
		return 0, fmt.Errorf("value %d out of range [%d, %d]", v, minVal, maxVal)
	}
	return v, nil
}

// Matches reports whether t satisfies the cron schedule in t's own time zone.
func (s *Schedule) Matches(t time.Time) bool {
	if s == nil {
		return false
	}
	if !s.minutes[t.Minute()] || !s.hours[t.Hour()] || !s.months[int(t.Month())] {
		return false
	}
	return s.matchesDay(t)
}

func (s *Schedule) matchesDay(t time.Time) bool {
	domMatch := s.days[t.Day()]
	dowMatch := s.weekdays[int(t.Weekday())]

	switch {
	case s.domWildcard && s.dowWildcard:
		return true
	case s.domWildcard:
		return dowMatch
	case s.dowWildcard:
		return domMatch
	default:
		return domMatch || dowMatch
	}
}

// Next returns the earliest time strictly after after (with seconds and
// nanoseconds zeroed, in after's location) that matches the schedule.
// If no match exists within 8 years (for example, February 31), it returns the zero time.
func (s *Schedule) Next(after time.Time) time.Time {
	if s == nil {
		return time.Time{}
	}

	loc := after.Location()
	if loc == nil {
		loc = time.UTC
	}

	// Start at the next whole minute strictly after after.
	candidate := time.Date(
		after.Year(),
		after.Month(),
		after.Day(),
		after.Hour(),
		after.Minute(),
		0, 0, loc,
	).Add(time.Minute)

	limitYear := candidate.Year() + maxSearchYears

	for candidate.Year() <= limitYear {
		if !s.months[int(candidate.Month())] {
			candidate = time.Date(candidate.Year(), candidate.Month()+1, 1, 0, 0, 0, 0, loc)
			continue
		}

		if !s.matchesDay(candidate) {
			candidate = time.Date(candidate.Year(), candidate.Month(), candidate.Day()+1, 0, 0, 0, 0, loc)
			continue
		}

		if !s.hours[candidate.Hour()] {
			candidate = time.Date(candidate.Year(), candidate.Month(), candidate.Day(), candidate.Hour()+1, 0, 0, 0, loc)
			continue
		}

		if !s.minutes[candidate.Minute()] {
			candidate = candidate.Add(time.Minute)
			continue
		}

		return candidate
	}

	return time.Time{}
}
