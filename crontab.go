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
	second  uint64
	minute  uint64
	hour    uint64
	day     uint64
	month   uint64
	week    uint64
	timeNow func() time.Time
}

// schedulableIn10years reports whether the crontab has at least
// one scheduled day within the next 10 years.
// There is no particular reason for 10 years; 1 year may be enough.
func (c *Crontab) schedulableIn10years() bool {
	y, m, d := c.timeNow().Date()
	for i := range 10 * 366 { // Up to 10 years.
		// Move by calendar days, not by 24 hours, because a day is
		// 23 or 25 hours long when DST starts or ends.
		// time.Date normalizes overflowed days, e.g. Jan 32 becomes Feb 1.
		day := time.Date(y, m, d+i+1, 0, 0, 0, 0, time.UTC)
		if c.day&(1<<day.Day()) > 0 && c.week&(1<<day.Weekday()) > 0 && c.month&(1<<day.Month()) > 0 {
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
// Schedules are evaluated in the wall clock time of the location.
// When DST starts or ends, it behaves as follows.
//   - A scheduled time that does not exist is skipped,
//     e.g. 02:30 when the clock jumps from 02:00 to 03:00.
//   - A scheduled time that occurs twice is scheduled only once,
//     e.g. 01:30 when the clock goes back from 02:00 to 01:00.
func (c *Crontab) NextAfter(t time.Time) time.Time {
	now := t
	loc := now.Location()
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
		return next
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
// with AND, unlike standard cron, which uses OR.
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
// In addition, the "@every <duration>" expression can be used.
// The duration must be in the format accepted by [time.ParseDuration].
//
// Examples of the "@every" expression:
//
//	Duration  | Resolved Cron        | Notes                 |
//	--------- | -------------------- | --------------------- |
//	-1s       | ERROR                | Duration must be >0s  |
//	0s        | ERROR                | Duration must be >0s  |
//	1s        | */1 * * * * *        |                       |
//	1m        | 0 */1 * * * *        |                       |
//	1h        | 0 0 */1 * * *        |                       |
//	61s       | */1 */1 * * * *      |                       |
//	15m30s    | */30 */15 * * * *    |                       |
//	65m30s    | */30 */5 */1 * * *   |                       |
//	1h30m     | 0 */30 */1 * * *     |                       |
//	23h59m59s | */59 */59 */23 * * * |                       |
//	24h       | ERROR                | Duration must be <24h |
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

	// Parse the timezone before replacing aliases,
	// because replaceAlias uppercases the expression and
	// timezone names are case-sensitive (e.g. "Asia/Tokyo").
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
	fields = strings.Fields(replaceAlias(strings.Join(fields, " ")))

	c := &Crontab{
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
	if !c.schedulableIn10years() {
		return nil, &ParseError{What: "schedule (unschedulable)", Value: crontab}
	}
	return c, nil
}

// replaceAlias replaces aliases with their equivalent cron expressions.
// exp must not contain the timezone field (e.g. "TZ=Asia/Tokyo"),
// because the returned expression may be uppercased.
func replaceAlias(exp string) string {
	if strings.Count(exp, "@") > 1 {
		return exp // Invalid expression. Return as-is.
	}
	val := strings.ToUpper(exp)
	if before, after, found := strings.Cut(val, "@EVERY"); found {
		d, err := time.ParseDuration(strings.TrimSpace(strings.ToLower(after)))
		if err != nil || d <= 0 || d >= 24*time.Hour {
			return exp // Invalid expression. Return as-is.
		}
		s, m, h := "*", "*", "*"
		if hours := int64(d / time.Hour); hours > 0 {
			d -= time.Duration(hours) * time.Hour
			h = "*/" + strconv.FormatInt(hours, 10)
			m = "0"
			s = "0"
		}
		if minutes := int64(d / time.Minute); minutes > 0 {
			d -= time.Duration(minutes) * time.Minute
			m = "*/" + strconv.FormatInt(minutes, 10)
			s = "0"
		}
		if seconds := int64(d / time.Second); seconds > 0 {
			s = "*/" + strconv.FormatInt(seconds, 10)
		}
		return before + fmt.Sprintf("%s %s %s * * *", s, m, h)
	}
	repl := map[string]string{
		"@MONTHLY":   "0 0 1 * *",
		"@WEEKLY":    "0 0 * * 0",
		"@DAILY":     "0 0 * * *",
		"@HOURLY":    "0 * * * *",
		"@SUNDAY":    "0 0 * * 0",
		"@MONDAY":    "0 0 * * 1",
		"@TUESDAY":   "0 0 * * 2",
		"@WEDNESDAY": "0 0 * * 3",
		"@THURSDAY":  "0 0 * * 4",
		"@FRIDAY":    "0 0 * * 5",
		"@SATURDAY":  "0 0 * * 6",
	}
	for k, v := range repl {
		if strings.Contains(val, k) {
			val = strings.ReplaceAll(val, k, v)
			return val
		}
	}
	return exp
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
