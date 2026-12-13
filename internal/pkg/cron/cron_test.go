package cron_test

import (
	"errors"
	"testing"
	"time"

	"github.com/hitesh22rana/chronoverse/internal/pkg/cron"
)

func TestParseErrors(t *testing.T) {
	t.Parallel()

	invalid := []struct {
		name string
		expr string
	}{
		{name: "empty", expr: ""},
		{name: "whitespace only", expr: "   "},
		{name: "too few fields", expr: "* * * *"},
		{name: "too many fields", expr: "* * * * * *"},
		{name: "minute out of bounds", expr: "60 * * * *"},
		{name: "hour out of bounds", expr: "0 24 * * *"},
		{name: "dom zero", expr: "0 0 0 * *"},
		{name: "dom out of bounds", expr: "0 0 32 * *"},
		{name: "month zero", expr: "0 0 * 0 *"},
		{name: "month out of bounds", expr: "0 0 * 13 *"},
		{name: "dow out of bounds", expr: "0 0 * * 8"},
		{name: "inverted range", expr: "10-5 * * * *"},
		{name: "zero step", expr: "*/0 * * * *"},
		{name: "empty list item", expr: "1,,2 * * * *"},
		{name: "unknown preset", expr: "@quarterly"},
		{name: "every missing duration", expr: "@every"},
		{name: "every sub-minute", expr: "@every 30s"},
		{name: "every non-minute multiple", expr: "@every 90s"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := cron.Parse(tc.expr)
			if !errors.Is(err, cron.ErrInvalidExpression) {
				t.Fatalf("Parse(%q) err = %v, want ErrInvalidExpression", tc.expr, err)
			}
		})
	}
}

func TestLoadLocation(t *testing.T) {
	t.Parallel()

	loc, err := cron.LoadLocation("")
	if err != nil || loc != time.UTC {
		t.Fatalf("LoadLocation(\"\") = (%v, %v), want (UTC, nil)", loc, err)
	}

	loc, err = cron.LoadLocation("utc")
	if err != nil || loc != time.UTC {
		t.Fatalf("LoadLocation(\"utc\") = (%v, %v), want (UTC, nil)", loc, err)
	}

	loc, err = cron.LoadLocation("Asia/Kolkata")
	if err != nil || loc.String() != "Asia/Kolkata" {
		t.Fatalf("LoadLocation(\"Asia/Kolkata\") = (%v, %v)", loc, err)
	}

	_, err = cron.LoadLocation("Mars/Olympus_Mons")
	if !errors.Is(err, cron.ErrInvalidTimezone) {
		t.Fatalf("LoadLocation(invalid) err = %v, want ErrInvalidTimezone", err)
	}
}

func TestNextUTC(t *testing.T) {
	t.Parallel()

	kolkata, err := cron.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}
	newYork, err := cron.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}

	tests := []struct {
		name string
		expr string
		loc  *time.Location
		from time.Time
		want time.Time
	}{
		{
			name: "every 15 minutes",
			expr: "*/15 * * * *",
			loc:  time.UTC,
			from: time.Date(2026, 6, 1, 10, 14, 45, 0, time.UTC),
			want: time.Date(2026, 6, 1, 10, 15, 0, 0, time.UTC),
		},
		{
			name: "strictly after current matching minute",
			expr: "15 10 * * *",
			loc:  time.UTC,
			from: time.Date(2026, 6, 1, 10, 15, 0, 0, time.UTC),
			want: time.Date(2026, 6, 2, 10, 15, 0, 0, time.UTC),
		},
		{
			name: "list and range",
			expr: "0,30 9-11 * * 1-5",
			loc:  time.UTC,
			from: time.Date(2026, 6, 5, 11, 30, 0, 0, time.UTC), // Friday
			want: time.Date(2026, 6, 8, 9, 0, 0, 0, time.UTC),   // Monday
		},
		{
			name: "sunday as 7",
			expr: "0 0 * * 7",
			loc:  time.UTC,
			from: time.Date(2026, 6, 6, 12, 0, 0, 0, time.UTC), // Saturday
			want: time.Date(2026, 6, 7, 0, 0, 0, 0, time.UTC),  // Sunday
		},
		{
			name: "dom and dow both restricted uses OR semantics",
			expr: "0 0 15 * 1",
			loc:  time.UTC,
			from: time.Date(2026, 6, 7, 0, 0, 0, 0, time.UTC),
			want: time.Date(2026, 6, 8, 0, 0, 0, 0, time.UTC), // Monday June 8 matches DOW=1
		},
		{
			name: "iana timezone normalized to UTC (Asia/Kolkata)",
			expr: "30 9 * * *",
			loc:  kolkata,
			from: time.Date(2026, 6, 1, 3, 0, 0, 0, time.UTC), // 08:30 IST
			want: time.Date(2026, 6, 1, 4, 0, 0, 0, time.UTC), // 09:30 IST == 04:00 UTC
		},
		{
			name: "dst winter to summer transition (America/New_York)",
			expr: "0 9 * * *",
			loc:  newYork,
			from: time.Date(2026, 3, 8, 12, 0, 0, 0, time.UTC), // 2026-03-08 is US DST start
			want: time.Date(2026, 3, 8, 13, 0, 0, 0, time.UTC), // 09:00 EDT == 13:00 UTC
		},
		{
			name: "leap day feb 29",
			expr: "0 0 29 2 *",
			loc:  time.UTC,
			from: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			want: time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "preset hourly",
			expr: "@hourly",
			loc:  time.UTC,
			from: time.Date(2026, 6, 1, 10, 59, 0, 0, time.UTC),
			want: time.Date(2026, 6, 1, 11, 0, 0, 0, time.UTC),
		},
		{
			name: "preset every 5m",
			expr: "@every 5m",
			loc:  time.UTC,
			from: time.Date(2026, 6, 1, 10, 12, 30, 0, time.UTC),
			want: time.Date(2026, 6, 1, 10, 17, 0, 0, time.UTC),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sched, err := cron.Parse(tc.expr)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tc.expr, err)
			}
			got, err := sched.NextUTC(tc.from, tc.loc)
			if err != nil {
				t.Fatalf("NextUTC(): %v", err)
			}
			if !got.Equal(tc.want) || got.Location() != time.UTC {
				t.Fatalf("NextUTC() = %v (%s), want %v (UTC)", got, got.Location(), tc.want)
			}
		})
	}
}

func TestNextUTCImpossibleDate(t *testing.T) {
	t.Parallel()

	sched, err := cron.Parse("0 0 31 2 *")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	_, err = sched.NextUTC(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.UTC)
	if !errors.Is(err, cron.ErrNoNextRun) {
		t.Fatalf("NextUTC(Feb 31) err = %v, want ErrNoNextRun", err)
	}
}
