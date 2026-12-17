package cron

import (
	"math/rand/v2"
	"testing"
	"time"
)

// bruteForceNextTime returns the next scheduled time after t by checking every second.
// It is a reference implementation of [Crontab.NextAfter] that is slow
// but simple enough to be obviously correct.
// It gives up after limit and returns the zero time.
//
// Sub-second part of t is ignored, the same as [Crontab.NextAfter].
// For example, both 10:00:00 and 10:00:00.5 start the search from 10:00:01.
func bruteForceNextTime(c *Crontab, t time.Time, limit time.Duration) time.Time {
	start := t.Truncate(time.Second).Add(time.Second) // The first candidate strictly after t.
	for cur := start; cur.Sub(start) <= limit; cur = cur.Add(time.Second) {
		// Each field of Crontab is a bit array where the n-th bit is set
		// if the value n is scheduled. cur matches when all fields match.
		h, m, s := cur.Clock()
		if c.second&(1<<s) > 0 && c.minute&(1<<m) > 0 && c.hour&(1<<h) > 0 &&
			c.day&(1<<cur.Day()) > 0 && c.month&(1<<cur.Month()) > 0 && c.week&(1<<cur.Weekday()) > 0 {
			return cur
		}
	}
	return time.Time{}
}

// bruteForceNextDay returns the midnight of the first matching day after t
// by checking the following days one by one.
// It is a reference implementation of [Crontab.NextAfter]
// for crontabs whose time of day is 00:00:00 ("0 0 0 ...").
// It checks only the day of month, month and day-of-week fields and
// gives up after 400 years and returns the zero time.
// 400 years is enough because the Gregorian calendar repeats every 400 years.
func bruteForceNextDay(c *Crontab, t time.Time) time.Time {
	y, m, d := t.Date()
	for i := 1; i <= 400*366; i++ { // Up to 400 years.
		// time.Date normalizes overflowed days, e.g. Jan 32 becomes Feb 1.
		day := time.Date(y, m, d+i, 0, 0, 0, 0, time.UTC)
		if c.day&(1<<day.Day()) > 0 && c.month&(1<<day.Month()) > 0 && c.week&(1<<day.Weekday()) > 0 {
			return day
		}
	}
	return time.Time{}
}

// TestNextAfterBruteForceTime compares [Crontab.NextAfter] with [bruteForceNextTime]
// for many combinations of the second, minute and hour fields.
//
// This test mainly targets the carry from a lower field to an upper field,
// e.g. the minute advances because no scheduled second is left in the current minute.
// When an upper field advances, the lower fields must restart from their minimum values.
// Such bugs appear only when a lower field has multiple values and
// the given time is between them, which hand-written test cases tend to miss.
//
// Only UTC is used and the day, month and day-of-week fields are always "*"
// so that the result depends only on the time of day. DST is out of scope.
func TestNextAfterBruteForceTime(t *testing.T) {
	t.Parallel()

	// Candidate values of each field.
	// They include a single value, the minimum and maximum values,
	// lists, ranges, steps, start/step values ("3/5") and wildcards,
	// so that combinations of them cover the carry from second to minute
	// and from minute to hour.
	// Lists of ranges such as "0-5,50-55" leave a large gap between the values.
	secs := []string{"*", "0", "30", "0,30", "15-20", "*/7", "59", "10-50/20", "3/5", "10-30,45", "0-5,50-55"}
	mins := []string{"*", "0", "5", "*/15", "10-20", "59", "0,30", "3-7/2", "3/5", "10-30,45", "0-5,50-55"}
	hours := []string{"*", "0", "5", "*/6", "9-17", "23", "0,12", "3/5", "0-2,20-23"}

	// A fixed seed makes failures reproducible.
	rng := rand.New(rand.NewPCG(1, 2))
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// 11 x 11 x 9 = 1089 expressions are tested.
	for _, s := range secs {
		for _, m := range mins {
			for _, h := range hours {
				exp := "TZ=UTC " + s + " " + m + " " + h + " * * *"
				ct, err := Parse(exp)
				if err != nil {
					t.Fatalf("%s: %v", exp, err)
				}
				// Try random times within 2 days from base.
				// The times have nanoseconds, so they are rarely on a scheduled time exactly.
				for range 5 {
					in := base.Add(time.Duration(rng.Int64N(int64(2 * 24 * time.Hour))))
					// Every expression above is scheduled at least once a day,
					// so the next time must be found within 25 hours.
					want := bruteForceNextTime(ct, in, 25*time.Hour)
					got := ct.NextAfter(in)
					if !got.Equal(want) {
						t.Errorf("%s: NextAfter(%s) = %s, want %s", exp, in.Format(time.DateTime), got.Format(time.DateTime), want.Format(time.DateTime))
					}
				}
			}
		}
	}
}

// TestNextAfterBruteForceDay compares [Crontab.NextAfter] with [bruteForceNextDay]
// for many combinations of the day of month, month and day-of-week fields.
//
// The time of day is fixed to 00:00:00, so the next time is always
// the midnight of the first matching day after the given time.
//
// This test targets skipping days and months that are not scheduled,
// such as month ends, leap years and the AND condition of
// day of month and day-of-week. Only UTC is used. DST is out of scope.
func TestNextAfterBruteForceDay(t *testing.T) {
	t.Parallel()

	// Candidate values of each field.
	// "29", "30" and "31" do not exist in some months.
	days := []string{"*", "1", "15", "29", "30", "31", "1-7", "*/10", "1,15"}
	months := []string{"*", "2", "4", "12", "JAN,JUL", "*/3"}
	weeks := []string{"*", "SUN", "6", "MON-FRI", "0,3"}

	// A fixed seed makes failures reproducible.
	rng := rand.New(rand.NewPCG(3, 4))
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	// 9 x 6 x 5 = 270 expressions are tested.
	for _, d := range days {
		for _, m := range months {
			for _, w := range weeks {
				exp := "TZ=UTC 0 0 0 " + d + " " + m + " " + w
				ct, err := Parse(exp)
				if err != nil {
					continue // Unschedulable such as "30 2 *". Parse is tested elsewhere.
				}
				// Try random times within 5 years from base, which include leap years 2024 and 2028.
				for range 5 {
					in := base.Add(time.Duration(rng.Int64N(int64(5 * 365 * 24 * time.Hour))))
					want := bruteForceNextDay(ct, in)
					got := ct.NextAfter(in)
					if !got.Equal(want) {
						t.Errorf("%s: NextAfter(%s) = %s, want %s", exp, in.Format(time.DateTime), got.Format(time.DateTime), want.Format(time.DateTime))
					}
				}
			}
		}
	}
}
