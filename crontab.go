package cron

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Crontab is a parsed cron expression.
// Use [Parse] to create a Crontab.
type Crontab struct {
	second uint64
	minute uint64
	hour   uint64
	day    uint64
	month  uint64
	week   uint64
	// loc is the timezone that the schedule is evaluated in.
	// It is given by "TZ=" or time.Local by default.
	loc     *time.Location
	timeNow func() time.Time
}

// schedulable reports whether the crontab has at least one scheduled day.
// Every existing date, including Feb 29th, falls on every day of week
// in some year because the Gregorian calendar repeats every 400 years.
// So it is enough to check that at least one day of month exists
// in at least one month. Day of week does not need to be checked.
// Note that a schedule can be very rare.
// For example, "0 0 29 2 MON" (Monday, Feb 29th) runs only once every 12 to 40 years.
func (c *Crontab) schedulable() bool {
	// maxDays is the maximum number of days in each month.
	// February has 29 days in leap years.
	maxDays := [13]int{0, 31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	for m := 1; m <= 12; m++ {
		if c.month&(1<<m) > 0 && firstFrom(c.day, 1, maxDays[m]) >= 0 {
			return true
		}
	}
	return false
}

// WithTimeFunc replaces the internal clock.
// A nil timeNow is ignored.
func (c *Crontab) WithTimeFunc(timeNow func() time.Time) {
	if timeNow == nil {
		return
	}
	c.timeNow = timeNow
}

// Now returns the current time from the internal clock.
// Use [Crontab.WithTimeFunc] to replace the internal clock.
func (c *Crontab) Now() time.Time {
	return c.timeNow()
}

// Next returns the next scheduled time.
// It calls [Crontab.NextAfter] with the current time
// from the internal clock.
func (c *Crontab) Next() time.Time {
	return c.NextAfter(c.timeNow())
}

// NextAfter returns the next scheduled time after t.
// The returned time has the same location as t.
//
// Schedules are evaluated in the wall clock time of the timezone
// of the crontab ("TZ=" or time.Local by default), regardless of the location of t.
// For example, "TZ=Asia/Tokyo 0 0 9 * * *" returns 00:00 UTC (09:00 JST)
// for t in UTC.
// When DST starts or ends, it behaves as follows.
//   - A scheduled time that does not exist is skipped,
//     e.g. 02:30 when the clock jumps from 02:00 to 03:00.
//   - A scheduled time that occurs twice is scheduled only once,
//     e.g. 01:30 when the clock goes back from 02:00 to 01:00.
func (c *Crontab) NextAfter(t time.Time) time.Time {
	loc := c.loc
	if loc == nil {
		loc = time.Local // Crontab is not created by Parse. Use the same default as Parse.
	}
	now := t.In(loc) // Evaluate the schedule in the timezone of the crontab.
	hour, min, sec := now.Clock()

	var year, day, week int
	var month time.Month

	for {
		year, month, day = now.Date()
		week = int(now.Weekday())

		if c.month&(1<<month) == 0 { // No schedule this month.
			month += 1 // Move to the next month.
			if month > 12 {
				month = 1
				year += 1
			}
			now = time.Date(year, month, 1, 12, 0, 0, 0, loc) // See nextDay for 12:00.
			hour, min, sec = -1, -1, -1
			continue
		}
		if c.day&(1<<day) == 0 || c.week&(1<<week) == 0 { // No schedule on this day of month or day of week.
			now = nextDay(year, month, day, loc)
			hour, min, sec = -1, -1, -1
			continue
		}

		h, m, s, ok := c.nextClock(hour, min, sec)
		if !ok { // No schedule left on this day.
			now = nextDay(year, month, day, loc)
			hour, min, sec = -1, -1, -1
			continue
		}

		next := time.Date(year, month, day, h, m, s, 0, loc)
		if nh, nm, ns := next.Clock(); nh != h || nm != m || ns != s || !next.After(t) {
			// Skip the time and search the next scheduled time on the same day if
			//   - the time does not exist because DST starts (time.Date normalizes it), or
			//   - the time occurs twice because DST ends and time.Date returned
			//     the occurrence that has already passed.
			hour, min, sec = h, m, s
			continue
		}
		// next was calculated in the timezone of the crontab.
		// Convert it back to the location of t. The instant does not change.
		return next.In(t.Location())
	}
}

// nextDay returns a time on the next calendar day of the given date.
// It moves by calendar days instead of adding 24 hours,
// because a day is 23 or 25 hours long when DST starts or ends.
// The returned time is at 12:00 because 00:00 does not exist
// in some locations where DST starts at midnight.
// Only the date of the returned time should be used.
func nextDay(year int, month time.Month, day int, loc *time.Location) time.Time {
	// time.Date normalizes overflowed days, e.g. Jan 32 becomes Feb 1.
	return time.Date(year, month, day+1, 12, 0, 0, 0, loc)
}

// nextClock returns the earliest scheduled time of day
// that is strictly after hour:min:sec on the same day.
// Use -1 for all of hour, min and sec to search from the start of the day
// (00:00:00 is included).
// ok is false if there is no scheduled time left on the day.
func (c *Crontab) nextClock(hour, min, sec int) (h, m, s int, ok bool) {
	if hour < 0 {
		hour, min, sec = 0, 0, -1 // Include 00:00:00.
	}
	for h = firstFrom(c.hour, hour, 23); h >= 0; h = firstFrom(c.hour, h+1, 23) {
		if h > hour { // The hour has advanced. Use the earliest minute and second.
			return h, firstFrom(c.minute, 0, 59), firstFrom(c.second, 0, 59), true
		}
		for m = firstFrom(c.minute, min, 59); m >= 0; m = firstFrom(c.minute, m+1, 59) {
			if m > min { // The minute has advanced. Use the earliest second.
				return h, m, firstFrom(c.second, 0, 59), true
			}
			if s = firstFrom(c.second, sec+1, 59); s >= 0 {
				return h, m, s, true
			}
		}
	}
	return 0, 0, 0, false
}

// firstFrom returns the smallest value in [from, last]
// whose bit is set in targets. It returns -1 if there is none.
// last should be
//   - 23 for hours
//   - 59 for minutes
//   - 59 for seconds
func firstFrom(targets uint64, from int, last int) int {
	for i := max(from, 0); i <= last; i++ {
		if targets&(1<<i) > 0 {
			return i
		}
	}
	return -1
}

// Parse parses the given cron expression and returns a Crontab.
// The syntax is as follows.
//
//	TZ=UTC * * * * * *
//	|      | | | | | |
//	|      | | | | | |- Day of week
//	|      | | | | |--- Month
//	|      | | | |----- Day of month
//	|      | | |------- Hour
//	|      | |--------- Minute
//	|      |----------- Second (Optional)
//	|------------------ Timezone (Optional)
//
//	Field name   | Required | Values          | Special characters
//	------------ | -------- | --------------- | ------------------
//	Timezone     | No       | Timezone name   |
//	Second       | No       | 0-59            | * / , -
//	Minute       | Yes      | 0-59            | * / , -
//	Hour         | Yes      | 0-23            | * / , -
//	Day of month | Yes      | 1-31            | * / , -
//	Month        | Yes      | 1-12 or JAN-DEC | * / , -
//	Day of week  | Yes      | 0-6 or SUN-SAT  | * / , -
//
// Note that "Day of month" and "Day of week" are combined
// with AND, unlike standard cron, which uses OR when both fields are restricted.
// For example, "0 0 9 1-7 * MON" means 09:00:00 on the first Monday of every month,
// while standard cron runs it on day 1-7 of every month and on every Monday.
// If one of the fields is "*", the result is the same as standard cron.
// To get the OR behavior, use two schedules, e.g. "0 0 0 1 * *" and "0 0 0 * * MON".
//
// The following aliases are defined for convenience.
//
//	Alias name | Alias value | Usage example         |
//	---------- | ----------- | --------------------- |
//	CRON_TZ    | TZ          | CRON_TZ=UTC 0 0 * * * |
//	@monthly   | 0 0 1 * *   | TZ=UTC @monthly       |
//	@weekly    | 0 0 * * 0   | TZ=UTC @weekly        |
//	@daily     | 0 0 * * *   | TZ=UTC @daily         |
//	@hourly    | 0 * * * *   | TZ=UTC @hourly        |
//	@sunday    | 0 0 * * 0   | TZ=UTC @sunday        |
//	@monday    | 0 0 * * 1   | TZ=UTC @monday        |
//	@tuesday   | 0 0 * * 2   | TZ=UTC @tuesday       |
//	@wednesday | 0 0 * * 3   | TZ=UTC @wednesday     |
//	@thursday  | 0 0 * * 4   | TZ=UTC @thursday      |
//	@friday    | 0 0 * * 5   | TZ=UTC @friday        |
//	@saturday  | 0 0 * * 6   | TZ=UTC @saturday      |
//
// Aliases are case-insensitive and must be the whole expression except the timezone.
// For example, "@daily 5" is invalid.
//
// References:
//   - https://en.wikipedia.org/wiki/Cron
//   - https://crontab.guru/
//   - https://crontab.cronhub.io/
func Parse(crontab string) (*Crontab, error) {
	crontab = strings.Trim(crontab, " \n\r\t\f,")
	fields := strings.Fields(crontab)
	if len(fields) == 0 {
		return nil, &ParseError{What: "cron expression", Value: crontab}
	}

	loc := time.Local // Default location.
	// CRON_TZ is an alias of TZ.
	fields[0] = strings.Replace(fields[0], "CRON_TZ=", "TZ=", 1)
	if location, found := strings.CutPrefix(fields[0], "TZ="); found {
		parsedLoc, err := time.LoadLocation(location)
		if err != nil {
			return nil, &ParseError{Inner: err, What: "timezone", Value: location}
		}
		loc = parsedLoc
		fields = fields[1:]
	}
	if len(fields) == 1 { // An alias must be the whole expression except the timezone.
		if exp, found := aliases[strings.ToLower(fields[0])]; found {
			fields = strings.Fields(exp)
		}
	}

	c := &Crontab{
		loc:     loc,
		timeNow: func() time.Time { return time.Now().In(loc) },
	}
	switch len(fields) {
	case 5:
		// Valid number of fields.
		fields = append([]string{"0"}, fields...) // Add the "second" field.
	case 6:
		// Valid number of fields.
	default:
		return nil, &ParseError{What: "number of fields", Value: crontab}
	}
	var err error
	if c.second, err = parseValue(fields[0], 0, 59); err != nil {
		return nil, &ParseError{Inner: err, What: "second", Value: fields[0]}
	}
	if c.minute, err = parseValue(fields[1], 0, 59); err != nil {
		return nil, &ParseError{Inner: err, What: "minute", Value: fields[1]}
	}
	if c.hour, err = parseValue(fields[2], 0, 23); err != nil {
		return nil, &ParseError{Inner: err, What: "hour", Value: fields[2]}
	}
	if c.day, err = parseValue(fields[3], 1, 31); err != nil {
		return nil, &ParseError{Inner: err, What: "day of month", Value: fields[3]}
	}
	if c.month, err = parseValue(normalizeMonth(fields[4]), 1, 12); err != nil {
		return nil, &ParseError{Inner: err, What: "month", Value: fields[4]}
	}
	if c.week, err = parseValue(normalizeWeek(fields[5]), 0, 6); err != nil {
		return nil, &ParseError{Inner: err, What: "day of week", Value: fields[5]}
	}
	if !c.schedulable() {
		return nil, &ParseError{What: "schedule (unschedulable)", Value: crontab}
	}
	return c, nil
}

// aliases are the aliases of cron expressions.
// The keys must be lowercase.
var aliases = map[string]string{
	"@monthly":   "0 0 1 * *",
	"@weekly":    "0 0 * * 0",
	"@daily":     "0 0 * * *",
	"@hourly":    "0 * * * *",
	"@sunday":    "0 0 * * 0",
	"@monday":    "0 0 * * 1",
	"@tuesday":   "0 0 * * 2",
	"@wednesday": "0 0 * * 3",
	"@thursday":  "0 0 * * 4",
	"@friday":    "0 0 * * 5",
	"@saturday":  "0 0 * * 6",
}

// normalizeMonth returns the normalized month expression
// by replacing "JAN"-"DEC" with "1"-"12".
// Letters are matched case-insensitively.
func normalizeMonth(exp string) string {
	if regexp.MustCompile(`[a-zA-Z]{4,}`).MatchString(exp) {
		return exp // Invalid expression. Return as-is.
	}
	val := strings.ToUpper(exp)
	repl := map[string]string{
		"JAN": "1",
		"FEB": "2",
		"MAR": "3",
		"APR": "4",
		"MAY": "5",
		"JUN": "6",
		"JUL": "7",
		"AUG": "8",
		"SEP": "9",
		"OCT": "10",
		"NOV": "11",
		"DEC": "12",
	}
	for k, v := range repl {
		val = strings.ReplaceAll(val, k, v)
	}
	if regexp.MustCompile(`[a-zA-Z]`).MatchString(val) {
		return exp // Invalid expression. Return as-is.
	}
	return val
}

// normalizeWeek returns the normalized day-of-week expression
// by replacing "SUN"-"SAT" with "0"-"6".
// Letters are matched case-insensitively.
func normalizeWeek(exp string) string {
	if regexp.MustCompile(`[a-zA-Z]{4,}`).MatchString(exp) {
		return exp // Invalid expression. Return as-is.
	}
	val := strings.ToUpper(exp)
	repl := map[string]string{
		"SUN": "0",
		"MON": "1",
		"TUE": "2",
		"WED": "3",
		"THU": "4",
		"FRI": "5",
		"SAT": "6",
	}
	for k, v := range repl {
		val = strings.ReplaceAll(val, k, v)
	}
	if regexp.MustCompile(`[a-zA-Z]`).MatchString(val) {
		return exp // Invalid expression. Return as-is.
	}
	return val
}

// parseValue parses a field of a cron expression.
// Allowed expressions are listed below.
// Any other expression results in an error.
// It always fails if min > max.
// Both min and max MUST be zero or greater.
//
//   - Wildcard           : "*"
//   - Number             : "5"
//   - Range              : "10-20"
//   - Wildcard with step : "*/3"
//   - Number with step   : "5/3"
//   - Range with step    : "10-20/3"
func parseValue(exp string, min, max int) (cron uint64, err error) {
	if min > max || min < 0 || max < 0 { // This is not allowed.
		return 0, fmt.Errorf("require 0 <= min <= max")
	}

	result := uint64(0)
	for e := range strings.SplitSeq(exp, ",") {
		fields := strings.Split(e, "/")
		switch len(fields) {
		case 1: // Format 'wildcard', 'number' or 'range'.
			start, end, err := parseRange(fields[0], min, max)
			if err != nil {
				return 0, err
			}
			result |= toBitArray(start, end, 1)

		case 2: // Format 'wildcard with step', 'number with step' or 'range with step'.
			step, err := strconv.Atoi(fields[1]) // Parse step.
			if err != nil {
				return 0, fmt.Errorf("not an integer: `%s`", fields[1])
			}
			if step <= 0 || step > max+1 { // Allow max+1 as step. Zero or negative is not allowed.
				return 0, fmt.Errorf("step should be 1<=step<=%d: `%d`", max+1, step)
			}
			start, end, err := parseRange(fields[0], min, max)
			if err != nil {
				return 0, err
			}
			if start == end {
				end = max
			}
			result |= toBitArray(start, end, step)

		default: // Unsupported format.
			return 0, fmt.Errorf("invalid expression: %s", exp)
		}
	}
	return result, nil
}

// toBitArray returns a bit array that represents
// a value range. The returned value has bits set from
// min to max at intervals of step.
func toBitArray(min, max, step int) uint64 {
	v := uint64(0)
	for i := min; i <= max; i += step {
		v |= 1 << i
	}
	return v
}

// parseRange returns the value range of the given expression.
// Allowed formats are wildcard, number, and range.
// It always fails if min > max.
// Both min and max MUST be zero or greater.
//
//   - Wildcard : "*"      returns min, max and nil
//   - Number   : "5"      returns 5, 5 and nil
//   - Range    : "10-20"  returns 10, 20 and nil
//   - Others   :          returns 0, 0 and an error
func parseRange(exp string, min, max int) (int, int, error) {
	if min > max || min < 0 || max < 0 { // This is not allowed.
		return 0, 0, fmt.Errorf("require 0 <= min <= max")
	}

	if exp == "*" {
		return min, max, nil
	}

	if !strings.Contains(exp, "-") {
		val, err := strconv.Atoi(exp) // exp is just a number.
		if err != nil {
			return 0, 0, fmt.Errorf("not an integer: `%s`", exp)
		}
		if val < min {
			return 0, 0, fmt.Errorf("value should be >=%d: `%d`", min, val)
		}
		if val > max {
			return 0, 0, fmt.Errorf("value should be <=%d: `%d`", max, val)
		}
		return val, val, nil
	}

	fields := strings.Split(exp, "-")
	if len(fields) != 2 {
		return 0, 0, fmt.Errorf("invalid expression: %s", exp)
	}
	start, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0, 0, fmt.Errorf("not an integer: `%s`", fields[0])
	}
	end, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, 0, fmt.Errorf("not an integer: `%s`", fields[1])
	}
	if start > end || start < min || end > max {
		return 0, 0, fmt.Errorf("range should be %d<=start<=end<=%d: %s", min, max, exp)
	}

	return start, end, nil
}
