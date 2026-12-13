package cron

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrInvalidExpression indicates a malformed cron or @every expression.
	ErrInvalidExpression = errors.New("invalid cron expression")
	// ErrInvalidTimezone indicates an unknown or invalid IANA timezone name.
	ErrInvalidTimezone = errors.New("invalid timezone")
	// ErrNoNextRun indicates no matching run exists within the search horizon.
	ErrNoNextRun = errors.New("no next scheduled run within search window")
)

const (
	minEveryInterval = time.Minute
	maxSearchYears   = 4
)

// Schedule represents a parsed cron or fixed-interval schedule.
type Schedule struct {
	raw      string
	every    time.Duration
	minutes  uint64
	hours    uint32
	days     uint32
	months   uint16
	weekdays uint8
	domWild  bool
	dowWild  bool
}

// Parse parses a standard 5-field cron expression or a preset (@hourly,
// @daily, @weekly, @monthly, @yearly, @every <duration>).
func Parse(expr string) (*Schedule, error) {
	trimmed := strings.TrimSpace(expr)
	if trimmed == "" {
		return nil, fmt.Errorf("%w: empty expression", ErrInvalidExpression)
	}

	if strings.HasPrefix(trimmed, "@") {
		return parsePreset(trimmed)
	}

	fields := strings.Fields(trimmed)
	if len(fields) != 5 {
		return nil, fmt.Errorf("%w: expected 5 fields, got %d", ErrInvalidExpression, len(fields))
	}

	minutes, _, err := parseField(fields[0], 0, 59, false)
	if err != nil {
		return nil, fmt.Errorf("%w: minute: %w", ErrInvalidExpression, err)
	}
	hours, _, err := parseField(fields[1], 0, 23, false)
	if err != nil {
		return nil, fmt.Errorf("%w: hour: %w", ErrInvalidExpression, err)
	}
	days, domWild, err := parseField(fields[2], 1, 31, false)
	if err != nil {
		return nil, fmt.Errorf("%w: day-of-month: %w", ErrInvalidExpression, err)
	}
	months, _, err := parseField(fields[3], 1, 12, false)
	if err != nil {
		return nil, fmt.Errorf("%w: month: %w", ErrInvalidExpression, err)
	}
	weekdays, dowWild, err := parseField(fields[4], 0, 7, true)
	if err != nil {
		return nil, fmt.Errorf("%w: day-of-week: %w", ErrInvalidExpression, err)
	}

	return &Schedule{
		raw:      trimmed,
		minutes:  minutes,
		hours:    uint32(hours),
		days:     uint32(days),
		months:   uint16(months),
		weekdays: uint8(weekdays),
		domWild:  domWild,
		dowWild:  dowWild,
	}, nil
}

// LoadLocation resolves an IANA timezone name, defaulting empty input to UTC.
func LoadLocation(tz string) (*time.Location, error) {
	trimmed := strings.TrimSpace(tz)
	if trimmed == "" || strings.EqualFold(trimmed, "UTC") {
		return time.UTC, nil
	}

	loc, err := time.LoadLocation(trimmed)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidTimezone, err)
	}
	return loc, nil
}

// NextUTC returns the next scheduled instant strictly after from, evaluated in
// loc and normalized to UTC.
func (s *Schedule) NextUTC(from time.Time, loc *time.Location) (time.Time, error) {
	if s == nil {
		return time.Time{}, fmt.Errorf("%w: nil schedule", ErrInvalidExpression)
	}
	if loc == nil {
		loc = time.UTC
	}

	if s.every > 0 {
		return from.UTC().Truncate(time.Minute).Add(s.every), nil
	}

	candidate := from.In(loc).Truncate(time.Minute).Add(time.Minute)
	limit := candidate.AddDate(maxSearchYears, 0, 0)

	for candidate.Before(limit) {
		if !s.matchesMonth(candidate.Month()) {
			candidate = time.Date(candidate.Year(), candidate.Month()+1, 1, 0, 0, 0, 0, loc)
			continue
		}
		if !s.matchesDay(candidate) {
			candidate = time.Date(candidate.Year(), candidate.Month(), candidate.Day()+1, 0, 0, 0, 0, loc)
			continue
		}
		if !s.matchesHour(candidate.Hour()) {
			candidate = time.Date(candidate.Year(), candidate.Month(), candidate.Day(), candidate.Hour()+1, 0, 0, 0, loc)
			continue
		}
		if !s.matchesMinute(candidate.Minute()) {
			candidate = candidate.Add(time.Minute)
			continue
		}
		return candidate.UTC(), nil
	}

	return time.Time{}, fmt.Errorf("%w: %q", ErrNoNextRun, s.raw)
}

func parsePreset(expr string) (*Schedule, error) {
	if strings.HasPrefix(expr, "@every") {
		rest := strings.TrimSpace(strings.TrimPrefix(expr, "@every"))
		if rest == "" {
			return nil, fmt.Errorf("%w: @every requires a duration", ErrInvalidExpression)
		}
		d, err := time.ParseDuration(rest)
		if err != nil {
			return nil, fmt.Errorf("%w: @every: %w", ErrInvalidExpression, err)
		}
		if d < minEveryInterval || d%time.Minute != 0 {
			return nil, fmt.Errorf("%w: @every must be a positive multiple of %s", ErrInvalidExpression, minEveryInterval)
		}
		return &Schedule{raw: expr, every: d}, nil
	}

	switch expr {
	case "@yearly", "@annually":
		return Parse("0 0 1 1 *")
	case "@monthly":
		return Parse("0 0 1 * *")
	case "@weekly":
		return Parse("0 0 * * 0")
	case "@daily", "@midnight":
		return Parse("0 0 * * *")
	case "@hourly":
		return Parse("0 * * * *")
	default:
		return nil, fmt.Errorf("%w: unknown preset %q", ErrInvalidExpression, expr)
	}
}

func parseField(field string, minVal, maxVal int, wrapSunday bool) (uint64, bool, error) {
	if field == "*" {
		var bits uint64
		for i := minVal; i <= maxVal; i++ {
			v := i
			if wrapSunday && v == 7 {
				v = 0
			}
			bits |= 1 << uint(v)
		}
		return bits, true, nil
	}

	var bits uint64
	parts := strings.Split(field, ",")
	for _, part := range parts {
		if part == "" {
			return 0, false, errors.New("empty list item")
		}
		partBits, err := parsePart(part, minVal, maxVal, wrapSunday)
		if err != nil {
			return 0, false, err
		}
		bits |= partBits
	}
	return bits, false, nil
}

func parsePart(part string, minVal, maxVal int, wrapSunday bool) (uint64, error) {
	step := 1
	rangeExpr := part
	if strings.Contains(part, "/") {
		segments := strings.Split(part, "/")
		if len(segments) != 2 || segments[0] == "" || segments[1] == "" {
			return 0, fmt.Errorf("malformed step %q", part)
		}
		parsedStep, err := strconv.Atoi(segments[1])
		if err != nil || parsedStep <= 0 {
			return 0, fmt.Errorf("invalid step %q", segments[1])
		}
		step = parsedStep
		rangeExpr = segments[0]
	}

	var start, end int
	if rangeExpr == "*" {
		start, end = minVal, maxVal
	} else if strings.Contains(rangeExpr, "-") {
		bounds := strings.Split(rangeExpr, "-")
		if len(bounds) != 2 || bounds[0] == "" || bounds[1] == "" {
			return 0, fmt.Errorf("malformed range %q", rangeExpr)
		}
		var err error
		start, err = strconv.Atoi(bounds[0])
		if err != nil {
			return 0, fmt.Errorf("invalid range start %q", bounds[0])
		}
		end, err = strconv.Atoi(bounds[1])
		if err != nil {
			return 0, fmt.Errorf("invalid range end %q", bounds[1])
		}
		if start > end {
			return 0, fmt.Errorf("range start %d exceeds end %d", start, end)
		}
	} else {
		val, err := strconv.Atoi(rangeExpr)
		if err != nil {
			return 0, fmt.Errorf("invalid value %q", rangeExpr)
		}
		start, end = val, val
	}

	if start < minVal || end > maxVal {
		return 0, fmt.Errorf("value out of bounds [%d,%d]", minVal, maxVal)
	}

	var bits uint64
	for i := start; i <= end; i += step {
		v := i
		if wrapSunday && v == 7 {
			v = 0
		}
		bits |= 1 << uint(v)
	}
	return bits, nil
}

func (s *Schedule) matchesMonth(m time.Month) bool {
	return s.months&(1<<uint(m)) != 0
}

func (s *Schedule) matchesDay(t time.Time) bool {
	domMatch := s.days&(1<<uint(t.Day())) != 0
	dowMatch := s.weekdays&(1<<uint(t.Weekday())) != 0
	if !s.domWild && !s.dowWild {
		return domMatch || dowMatch
	}
	return domMatch && dowMatch
}

func (s *Schedule) matchesHour(h int) bool {
	return s.hours&(1<<uint(h)) != 0
}

func (s *Schedule) matchesMinute(m int) bool {
	return s.minutes&(1<<uint(m)) != 0
}
