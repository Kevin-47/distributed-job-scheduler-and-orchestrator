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
	hours    uint64
	days     uint64
	months   uint64
	weekdays uint64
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
		hours:    hours,
		days:     days,
		months:   months,
		weekdays: weekdays,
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
	if rest, ok := strings.CutPrefix(expr, "@every"); ok {
		rest = strings.TrimSpace(rest)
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
		return bitRange(minVal, maxVal, 1, wrapSunday), true, nil
	}

	var bits uint64
	for part := range strings.SplitSeq(field, ",") {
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
	if left, right, ok := strings.Cut(part, "/"); ok {
		if left == "" || right == "" {
			return 0, fmt.Errorf("malformed step %q", part)
		}
		parsedStep, err := strconv.Atoi(right)
		if err != nil || parsedStep <= 0 {
			return 0, fmt.Errorf("invalid step %q", right)
		}
		step = parsedStep
		rangeExpr = left
	}

	start, end, err := parseRange(rangeExpr, minVal, maxVal)
	if err != nil {
		return 0, err
	}
	if start < minVal || end > maxVal {
		return 0, fmt.Errorf("value out of bounds [%d,%d]", minVal, maxVal)
	}

	return bitRange(start, end, step, wrapSunday), nil
}

func parseRange(rangeExpr string, minVal, maxVal int) (int, int, error) {
	if rangeExpr == "*" {
		return minVal, maxVal, nil
	}

	if left, right, ok := strings.Cut(rangeExpr, "-"); ok {
		if left == "" || right == "" {
			return 0, 0, fmt.Errorf("malformed range %q", rangeExpr)
		}
		start, err := strconv.Atoi(left)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid range start %q", left)
		}
		end, err := strconv.Atoi(right)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid range end %q", right)
		}
		if start > end {
			return 0, 0, fmt.Errorf("range start %d exceeds end %d", start, end)
		}
		return start, end, nil
	}

	val, err := strconv.Atoi(rangeExpr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid value %q", rangeExpr)
	}
	return val, val, nil
}

func bitRange(start, end, step int, wrapSunday bool) uint64 {
	var bits uint64
	for i := start; i <= end; i += step {
		v := i
		if wrapSunday && v == 7 {
			v = 0
		}
		if v >= 0 && v < 64 {
			bits |= uint64(1) << v
		}
	}
	return bits
}

func (s *Schedule) matchesMonth(m time.Month) bool {
	return m >= time.January && m <= time.December && s.months&(uint64(1)<<m) != 0
}

func (s *Schedule) matchesDay(t time.Time) bool {
	day := t.Day()
	wd := t.Weekday()
	domMatch := day >= 1 && day <= 31 && s.days&(uint64(1)<<day) != 0
	dowMatch := wd >= time.Sunday && wd <= time.Saturday && s.weekdays&(uint64(1)<<wd) != 0
	if !s.domWild && !s.dowWild {
		return domMatch || dowMatch
	}
	return domMatch && dowMatch
}

func (s *Schedule) matchesHour(h int) bool {
	return h >= 0 && h < 24 && s.hours&(uint64(1)<<h) != 0
}

func (s *Schedule) matchesMinute(m int) bool {
	return m >= 0 && m < 60 && s.minutes&(uint64(1)<<m) != 0
}
