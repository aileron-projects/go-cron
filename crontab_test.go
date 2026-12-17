package cron

import (
	"testing"
	"time"
	_ "time/tzdata" // Embed the timezone database so that DST tests run anywhere.

	"github.com/aileron-projects/go-tester"
)

func TestCrontab(t *testing.T) {
	t.Parallel()
	t.Run("nil time func", func(t *testing.T) {
		ct, err := Parse("* * * * *")
		tester.AssertEqual(t, nil, err)
		ct.WithTimeFunc(nil)
		ct.Next() // No panic.
	})
	t.Run("non nil time func", func(t *testing.T) {
		ct, err := Parse("* * * * *")
		tester.AssertEqual(t, nil, err)
		now := time.Now().Add(time.Hour)
		ct.WithTimeFunc(func() time.Time { return now })
		got := ct.Now()
		tester.AssertEqual(t, 0, now.Compare(got))
	})
}

func TestCrontab_NextAfter(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		cron string
		t    time.Time
		want time.Time
	}{
		"case01":             {"TZ=Local */1 * * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 1, 1, 0, 0, 1, 0, time.Local)},
		"case02":             {"TZ=UTC   */1 * * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 0, 1, 0, time.UTC)},
		"case03":             {"TZ=UTC   */1 * * * * *", time.Date(2000, 1, 1, 0, 0, 59, 0, time.UTC), time.Date(2000, 1, 1, 0, 1, 0, 0, time.UTC)},     // Increment min.
		"case04":             {"TZ=UTC   */1 * * * * *", time.Date(2000, 1, 1, 0, 59, 59, 0, time.UTC), time.Date(2000, 1, 1, 1, 0, 0, 0, time.UTC)},    // Increment hour.
		"case05":             {"TZ=UTC   */1 * * * * *", time.Date(2000, 1, 1, 23, 59, 59, 0, time.UTC), time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)},   // Increment day.
		"case06":             {"TZ=UTC   */1 * * * * *", time.Date(2000, 1, 31, 23, 59, 59, 0, time.UTC), time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC)},  // Increment month.
		"case07":             {"TZ=UTC   */1 * * * * *", time.Date(2000, 12, 31, 23, 59, 59, 0, time.UTC), time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}, // Increment year.
		"case08":             {"TZ=Local 0 */1 * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 1, 1, 0, 1, 0, 0, time.Local)},
		"case09":             {"TZ=UTC   0 */1 * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 1, 0, 0, time.UTC)},
		"case10":             {"TZ=UTC   0 */1 * * * *", time.Date(2000, 1, 1, 0, 59, 59, 0, time.UTC), time.Date(2000, 1, 1, 1, 0, 0, 0, time.UTC)},    // Increment hour.
		"case11":             {"TZ=UTC   0 */1 * * * *", time.Date(2000, 1, 1, 23, 59, 59, 0, time.UTC), time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)},   // Increment day.
		"case12":             {"TZ=UTC   0 */1 * * * *", time.Date(2000, 1, 31, 23, 59, 59, 0, time.UTC), time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC)},  // Increment month.
		"case13":             {"TZ=UTC   0 */1 * * * *", time.Date(2000, 12, 31, 23, 59, 59, 0, time.UTC), time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}, // Increment year.
		"case14":             {"TZ=Local 0 0 */1 * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 1, 1, 1, 0, 0, 0, time.Local)},
		"case15":             {"TZ=UTC   0 0 */1 * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 1, 0, 0, 0, time.UTC)},
		"case16":             {"TZ=UTC   0 0 */1 * * *", time.Date(2000, 1, 1, 23, 59, 59, 0, time.UTC), time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)},   // Increment day.
		"case17":             {"TZ=UTC   0 0 */1 * * *", time.Date(2000, 1, 31, 23, 59, 59, 0, time.UTC), time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC)},  // Increment month.
		"case18":             {"TZ=UTC   0 0 */1 * * *", time.Date(2000, 12, 31, 23, 59, 59, 0, time.UTC), time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}, // Increment year.
		"case19":             {"TZ=Local 0 0 0 */1 * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 1, 2, 0, 0, 0, 0, time.Local)},
		"case20":             {"TZ=UTC   0 0 0 */1 * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)},
		"case21":             {"TZ=UTC   0 0 0 */1 * *", time.Date(2000, 1, 31, 23, 59, 59, 0, time.UTC), time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC)},  // Increment month.
		"case22":             {"TZ=UTC   0 0 0 */1 * *", time.Date(2000, 12, 31, 23, 59, 59, 0, time.UTC), time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}, // Increment year.
		"case23":             {"TZ=Local 0 0 0 1 */1 *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 2, 1, 0, 0, 0, 0, time.Local)},
		"case24":             {"TZ=UTC   0 0 0 1 */1 *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC)},
		"case25":             {"TZ=UTC   0 0 0 1 */1 *", time.Date(2000, 12, 31, 23, 59, 59, 0, time.UTC), time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}, // Increment year.
		"case26":             {"TZ=Local */5 * * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 1, 1, 0, 0, 5, 0, time.Local)},
		"case27":             {"TZ=UTC   */5 * * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 0, 5, 0, time.UTC)},
		"case28":             {"TZ=UTC   */5 * * * * *", time.Date(2000, 1, 1, 0, 0, 59, 0, time.UTC), time.Date(2000, 1, 1, 0, 1, 0, 0, time.UTC)},     // Increment min.
		"case29":             {"TZ=UTC   */5 * * * * *", time.Date(2000, 1, 1, 0, 59, 59, 0, time.UTC), time.Date(2000, 1, 1, 1, 0, 0, 0, time.UTC)},    // Increment hour.
		"case30":             {"TZ=UTC   */5 * * * * *", time.Date(2000, 1, 1, 23, 59, 59, 0, time.UTC), time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)},   // Increment day.
		"case31":             {"TZ=UTC   */5 * * * * *", time.Date(2000, 1, 31, 23, 59, 59, 0, time.UTC), time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC)},  // Increment month.
		"case32":             {"TZ=UTC   */5 * * * * *", time.Date(2000, 12, 31, 23, 59, 59, 0, time.UTC), time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}, // Increment year.
		"case33":             {"TZ=Local 0 */5 * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 1, 1, 0, 5, 0, 0, time.Local)},
		"case34":             {"TZ=UTC   0 */5 * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 5, 0, 0, time.UTC)},
		"case35":             {"TZ=UTC   0 */5 * * * *", time.Date(2000, 1, 1, 0, 59, 59, 0, time.UTC), time.Date(2000, 1, 1, 1, 0, 0, 0, time.UTC)},    // Increment hour.
		"case36":             {"TZ=UTC   0 */5 * * * *", time.Date(2000, 1, 1, 23, 59, 59, 0, time.UTC), time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)},   // Increment day.
		"case37":             {"TZ=UTC   0 */5 * * * *", time.Date(2000, 1, 31, 23, 59, 59, 0, time.UTC), time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC)},  // Increment month.
		"case38":             {"TZ=UTC   0 */5 * * * *", time.Date(2000, 12, 31, 23, 59, 59, 0, time.UTC), time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}, // Increment year.
		"case39":             {"TZ=Local 0 0 */5 * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 1, 1, 5, 0, 0, 0, time.Local)},
		"case40":             {"TZ=UTC   0 0 */5 * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 5, 0, 0, 0, time.UTC)},
		"case41":             {"TZ=UTC   0 0 */5 * * *", time.Date(2000, 1, 1, 23, 59, 59, 0, time.UTC), time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)},   // Increment day.
		"case42":             {"TZ=UTC   0 0 */5 * * *", time.Date(2000, 1, 31, 23, 59, 59, 0, time.UTC), time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC)},  // Increment month.
		"case43":             {"TZ=UTC   0 0 */5 * * *", time.Date(2000, 12, 31, 23, 59, 59, 0, time.UTC), time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}, // Increment year.
		"case44":             {"TZ=Local 0 0 0 */5 * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 1, 6, 0, 0, 0, 0, time.Local)},
		"case45":             {"TZ=UTC   0 0 0 */5 * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 6, 0, 0, 0, 0, time.UTC)},
		"case46":             {"TZ=UTC   0 0 0 */5 * *", time.Date(2000, 1, 31, 23, 59, 59, 0, time.UTC), time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC)},  // Increment month.
		"case47":             {"TZ=UTC   0 0 0 */5 * *", time.Date(2000, 12, 31, 23, 59, 59, 0, time.UTC), time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}, // Increment year.
		"case48":             {"TZ=Local 0 0 0 1 */5 *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 6, 1, 0, 0, 0, 0, time.Local)},
		"case49":             {"TZ=UTC   0 0 0 1 */5 *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 6, 1, 0, 0, 0, 0, time.UTC)},
		"case50":             {"TZ=UTC   0 0 0 1 */5 *", time.Date(2000, 12, 31, 23, 59, 59, 0, time.UTC), time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}, // Increment year.
		"case51":             {"TZ=Local 0 0 0 * * SUN", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 1, 2, 0, 0, 0, 0, time.Local)},  // 2000/01/01=SAT > 2000/01/02=SUN
		"case52":             {"TZ=UTC   0 0 0 * * SUN", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)},      // 2000/01/01=SAT > 2000/01/02=SUN
		"case53":             {"TZ=Local 0 0 0 * * FRI", time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local), time.Date(2000, 1, 7, 0, 0, 0, 0, time.Local)},  // 2000/01/01=SAT > 2000/01/07=FRI
		"case54":             {"TZ=UTC   0 0 0 * * FRI", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 7, 0, 0, 0, 0, time.UTC)},      // 2000/01/01=SAT > 2000/01/07=FRI
		"Day31_01":           {"TZ=UTC 0 0 0 31 * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 31, 0, 0, 0, 0, time.UTC)},        // 1/1 > 1/31
		"Day31_02":           {"TZ=UTC 0 0 0 31 * *", time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 3, 31, 0, 0, 0, 0, time.UTC)},        // 2/1 > 3/31
		"Day31_03":           {"TZ=UTC 0 0 0 31 * *", time.Date(2000, 12, 31, 0, 0, 0, 0, time.UTC), time.Date(2001, 1, 31, 0, 0, 0, 0, time.UTC)},      // 12/31 > 1/31
		"LeapYear_01":        {"TZ=UTC 0 0 0 29 2 *", time.Date(2000, 2, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC)},        // 2000/02/01 > 2000/02/29
		"LeapYear_02":        {"TZ=UTC 0 0 0 29 2 *", time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC), time.Date(2004, 2, 29, 0, 0, 0, 0, time.UTC)},       // 2000/02/29 > 2004/02/29
		"LeapYear_03":        {"TZ=UTC 0 0 0 29 2 *", time.Date(2000, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2004, 2, 29, 0, 0, 0, 0, time.UTC)},        // 2000/03/01 > 2004/02/29
		"Day&WeekDay_01":     {"TZ=UTC 0 0 0 23 * SUN", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 23, 0, 0, 0, 0, time.UTC)},      // 2000/01/01=SAT > 2000/01/23=SUN
		"Day&WeekDay_02":     {"TZ=UTC 0 0 0 23 * SUN", time.Date(2000, 1, 23, 0, 0, 0, 0, time.UTC), time.Date(2000, 4, 23, 0, 0, 0, 0, time.UTC)},     // 2000/01/23=SUN > 2000/04/23=SUN
		"At 1sec":            {"TZ=UTC 1 * * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 0, 1, 0, time.UTC)},
		"At 1min":            {"TZ=UTC 1 1 * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 1, 1, 0, time.UTC)},
		"At 1o'clock":        {"TZ=UTC 1 1 1 * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 1, 1, 1, 0, time.UTC)},
		"range sec 01":       {"TZ=UTC 10-30,45 * * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 0, 10, 0, time.UTC)},      // 00:00:00 > 00:00:10
		"range sec 02":       {"TZ=UTC 10-30,45 * * * * *", time.Date(2000, 1, 1, 0, 0, 10, 0, time.UTC), time.Date(2000, 1, 1, 0, 0, 11, 0, time.UTC)},     // 00:00:10 > 00:00:11
		"range sec 03":       {"TZ=UTC 10-30,45 * * * * *", time.Date(2000, 1, 1, 0, 0, 30, 0, time.UTC), time.Date(2000, 1, 1, 0, 0, 45, 0, time.UTC)},     // 00:00:30 > 00:00:45
		"range min 01":       {"TZ=UTC 0 10-30,45 * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 10, 0, 0, time.UTC)},      // 00:00:00 > 00:10:00
		"range min 02":       {"TZ=UTC 0 10-30,45 * * * *", time.Date(2000, 1, 1, 0, 10, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 11, 00, 0, time.UTC)},    // 00:10:00 > 00:11:00
		"range min 03":       {"TZ=UTC 0 10-30,45 * * * *", time.Date(2000, 1, 1, 0, 30, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 45, 00, 0, time.UTC)},    // 00:30:00 > 00:45:00
		"range hour 01":      {"TZ=UTC 0 0 15-20,23 * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 15, 0, 0, 0, time.UTC)},      // 00:00:00 > 15:00:00
		"range hour 02":      {"TZ=UTC 0 0 15-20,23 * * *", time.Date(2000, 1, 1, 15, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 16, 00, 00, 0, time.UTC)},   // 15:00:00 > 16:00:00
		"range hour 03":      {"TZ=UTC 0 0 15-20,23 * * *", time.Date(2000, 1, 1, 20, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 23, 00, 00, 0, time.UTC)},   // 20:00:00 > 23:00:00
		"range step sec 01":  {"TZ=UTC 10-30/3,45 * * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 0, 10, 0, time.UTC)},    // 00:00:00 > 00:00:10
		"range step sec 02":  {"TZ=UTC 10-30/3,45 * * * * *", time.Date(2000, 1, 1, 0, 0, 10, 0, time.UTC), time.Date(2000, 1, 1, 0, 0, 13, 0, time.UTC)},   // 00:00:10 > 00:00:13
		"range step sec 03":  {"TZ=UTC 10-30/3,45 * * * * *", time.Date(2000, 1, 1, 0, 0, 30, 0, time.UTC), time.Date(2000, 1, 1, 0, 0, 45, 0, time.UTC)},   // 00:00:30 > 00:00:45
		"range step min 01":  {"TZ=UTC 0 10-30/3,45 * * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 10, 0, 0, time.UTC)},    // 00:00:00 > 00:10:00
		"range step min 02":  {"TZ=UTC 0 10-30/3,45 * * * *", time.Date(2000, 1, 1, 0, 10, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 13, 00, 0, time.UTC)},  // 00:10:00 > 00:13:00
		"range step min 03":  {"TZ=UTC 0 10-30/3,45 * * * *", time.Date(2000, 1, 1, 0, 30, 0, 0, time.UTC), time.Date(2000, 1, 1, 0, 45, 00, 0, time.UTC)},  // 00:30:00 > 00:45:00
		"range step hour 01": {"TZ=UTC 0 0 15-20/3,23 * * *", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 15, 0, 0, 0, time.UTC)},    // 00:00:00 > 15:00:00
		"range step hour 02": {"TZ=UTC 0 0 15-20/3,23 * * *", time.Date(2000, 1, 1, 15, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 18, 00, 00, 0, time.UTC)}, // 15:00:00 > 18:00:00
		"range step hour 03": {"TZ=UTC 0 0 15-20/3,23 * * *", time.Date(2000, 1, 1, 20, 0, 0, 0, time.UTC), time.Date(2000, 1, 1, 23, 00, 00, 0, time.UTC)}, // 20:00:00 > 23:00:00
		// Regression: lower fields must be reset to their minimum when an upper field advances.
		"reset sec on min carry":      {"TZ=UTC 0,30 5 * * * *", time.Date(2000, 1, 1, 10, 3, 10, 0, time.UTC), time.Date(2000, 1, 1, 10, 5, 0, 0, time.UTC)},      // 10:03:10 > 10:05:00
		"reset sec on wildcard":       {"TZ=UTC * 5 * * * *", time.Date(2000, 1, 1, 10, 3, 10, 0, time.UTC), time.Date(2000, 1, 1, 10, 5, 0, 0, time.UTC)},         // 10:03:10 > 10:05:00
		"reset sec on min step":       {"TZ=UTC 0,30 */5 * * * *", time.Date(2000, 1, 1, 10, 3, 10, 0, time.UTC), time.Date(2000, 1, 1, 10, 5, 0, 0, time.UTC)},    // 10:03:10 > 10:05:00
		"reset min on hour carry":     {"TZ=UTC 0 0,30 9-17 * * *", time.Date(2000, 1, 1, 8, 15, 0, 0, time.UTC), time.Date(2000, 1, 1, 9, 0, 0, 0, time.UTC)},     // 08:15:00 > 09:00:00
		"reset min on hour step":      {"TZ=UTC 0 */15 9-17 * * *", time.Date(2000, 1, 1, 8, 20, 0, 0, time.UTC), time.Date(2000, 1, 1, 9, 0, 0, 0, time.UTC)},     // 08:20:00 > 09:00:00
		"reset min/sec on hour carry": {"TZ=UTC 0,30 0,30 9-17 * * *", time.Date(2000, 1, 1, 8, 30, 10, 0, time.UTC), time.Date(2000, 1, 1, 9, 0, 0, 0, time.UTC)}, // 08:30:10 > 09:00:00
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			ct, err := Parse(tc.cron)
			tester.AssertEqual(t, nil, err)
			got := ct.NextAfter(tc.t)
			tester.AssertEqual(t, 0, tc.want.Compare(got))
			t.Log(tc.want, got)
		})
	}
}

func TestCrontab_NextAfter_DST(t *testing.T) {
	t.Parallel()

	load := func(name string) *time.Location {
		loc, err := time.LoadLocation(name)
		tester.AssertEqual(t, nil, err)
		return loc
	}
	ny := load("America/New_York")        // 2026-03-08 02:00 EST -> 03:00 EDT, 2026-11-01 02:00 EDT -> 01:00 EST.
	scl := load("America/Santiago")       // 2026-09-06 00:00 -04 -> 01:00 -03, 2026-04-05 00:00 -03 -> 2026-04-04 23:00 -04.
	lhi := load("Australia/Lord_Howe")    // 2026-10-04 02:00 +1030 -> 02:30 +11 (30 minutes shift).
	est := time.FixedZone("EST", -5*3600) // To specify the second 01:00-02:00 in New York.

	testCases := map[string]struct {
		cron string
		t    time.Time
		want time.Time
	}{
		// DST ends in New York. 01:00-02:00 occurs twice.
		"end: next day of 25h day":       {"0 0 0 * * *", time.Date(2026, 11, 1, 0, 30, 0, 0, ny), time.Date(2026, 11, 2, 0, 0, 0, 0, ny)},
		"end: first occurrence":          {"0 45 1 * * *", time.Date(2026, 11, 1, 1, 0, 0, 0, ny), time.Date(2026, 11, 1, 1, 45, 0, 0, ny)}, // 01:45 EDT.
		"end: second occurrence skipped": {"0 45 1 * * *", time.Date(2026, 11, 1, 1, 30, 0, 0, est).In(ny), time.Date(2026, 11, 2, 1, 45, 0, 0, ny)},
		"end: every second in second":    {"* * * * * *", time.Date(2026, 11, 1, 1, 30, 0, 0, est).In(ny), time.Date(2026, 11, 1, 2, 0, 0, 0, ny)},
		"end: every second at boundary":  {"* * * * * *", time.Date(2026, 11, 1, 1, 59, 59, 0, ny), time.Date(2026, 11, 1, 2, 0, 0, 0, ny)}, // 01:59:59 EDT > 02:00:00 EST.
		// DST starts in New York. 02:00-03:00 does not exist.
		"start: skipped":             {"0 30 2 * * *", time.Date(2026, 3, 8, 1, 0, 0, 0, ny), time.Date(2026, 3, 9, 2, 30, 0, 0, ny)},
		"start: other times":         {"0 0,30 2,3 * * *", time.Date(2026, 3, 8, 1, 0, 0, 0, ny), time.Date(2026, 3, 8, 3, 0, 0, 0, ny)},
		"start: hourly":              {"0 0 * * * *", time.Date(2026, 3, 8, 1, 30, 0, 0, ny), time.Date(2026, 3, 8, 3, 0, 0, 0, ny)},
		"start: next day of 23h day": {"0 0 0 * * *", time.Date(2026, 3, 8, 0, 30, 0, 0, ny), time.Date(2026, 3, 9, 0, 0, 0, 0, ny)},
		// DST starts at midnight in Santiago. 00:00 does not exist on 2026-09-06.
		"midnight: skipped":      {"0 0 0 * * *", time.Date(2026, 9, 5, 12, 0, 0, 0, scl), time.Date(2026, 9, 7, 0, 0, 0, 0, scl)},
		"midnight: other times":  {"0 0 0,1 * * *", time.Date(2026, 9, 5, 12, 0, 0, 0, scl), time.Date(2026, 9, 6, 1, 0, 0, 0, scl)},
		"midnight: skip a month": {"0 0 1 6 9 *", time.Date(2026, 8, 15, 0, 0, 0, 0, scl), time.Date(2026, 9, 6, 1, 0, 0, 0, scl)},
		// DST shifts 30 minutes in Lord Howe.
		"30min: skipped":     {"0 15 2 * * *", time.Date(2026, 10, 4, 1, 0, 0, 0, lhi), time.Date(2026, 10, 5, 2, 15, 0, 0, lhi)},
		"30min: other times": {"0 15,45 2 * * *", time.Date(2026, 10, 4, 1, 0, 0, 0, lhi), time.Date(2026, 10, 4, 2, 45, 0, 0, lhi)},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			ct, err := Parse("TZ=" + tc.t.Location().String() + " " + tc.cron)
			tester.AssertEqual(t, nil, err)
			got := ct.NextAfter(tc.t)
			// Compare as strings to check the UTC offset (e.g. EDT or EST) and
			// to show readable times on failure.
			tester.AssertEqual(t, tc.want.Format(time.RFC3339), got.Format(time.RFC3339))
		})
	}
}

// TestCrontab_NextAfter_Location checks that schedules are evaluated in
// the timezone of the crontab regardless of the location of the given time,
// and that the returned time has the same location as the given time.
func TestCrontab_NextAfter_Location(t *testing.T) {
	t.Parallel()

	jst, err := time.LoadLocation("Asia/Tokyo") // UTC+9 without DST.
	tester.AssertEqual(t, nil, err)
	ny, err := time.LoadLocation("America/New_York")
	tester.AssertEqual(t, nil, err)

	testCases := map[string]struct {
		cron string
		t    time.Time
		want time.Time
	}{
		"utc input":          {"TZ=Asia/Tokyo 0 0 9 * * *", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)}, // 09:00 JST = 00:00 UTC.
		"utc input same day": {"TZ=Asia/Tokyo 0 0 9 * * *", time.Date(2025, 12, 31, 23, 0, 0, 0, time.UTC), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		"jst input":          {"TZ=Asia/Tokyo 0 0 9 * * *", time.Date(2026, 1, 1, 0, 0, 0, 0, jst), time.Date(2026, 1, 1, 9, 0, 0, 0, jst)},
		"ny input":           {"TZ=Asia/Tokyo 0 0 9 * * *", time.Date(2026, 1, 1, 0, 0, 0, 0, ny), time.Date(2026, 1, 1, 19, 0, 0, 0, ny)},                 // 09:00 JST = 19:00 EST.
		"day differs":        {"TZ=Asia/Tokyo 0 0 0 1 * *", time.Date(2026, 1, 31, 16, 0, 0, 0, time.UTC), time.Date(2026, 2, 28, 15, 0, 0, 0, time.UTC)},  // t is 02-01 01:00 JST, so 02-01 00:00 JST has passed. 03-01 00:00 JST = 02-28 15:00 UTC.
		"weekday differs":    {"TZ=Asia/Tokyo 0 0 0 * * MON", time.Date(2026, 1, 4, 16, 0, 0, 0, time.UTC), time.Date(2026, 1, 11, 15, 0, 0, 0, time.UTC)}, // t is 01-05 (Mon) 01:00 JST. 01-12 (Mon) 00:00 JST = 01-11 15:00 UTC.
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			ct, err := Parse(tc.cron)
			tester.AssertEqual(t, nil, err)
			got := ct.NextAfter(tc.t)
			tester.AssertEqual(t, tc.want.Format(time.RFC3339), got.Format(time.RFC3339))
			tester.AssertEqual(t, tc.t.Location(), got.Location()) // Same location as the given time.
		})
	}

	t.Run("nil location", func(t *testing.T) {
		// A Crontab not created by Parse is evaluated in time.Local,
		// the same as Parse without "TZ=". The location of t is not used.
		local, err := Parse("0 0 9 * * *")
		tester.AssertEqual(t, nil, err)
		ct := *local
		ct.loc = nil
		in := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		tester.AssertEqual(t, local.NextAfter(in).Format(time.RFC3339), ct.NextAfter(in).Format(time.RFC3339))
	})
	t.Run("time func in utc", func(t *testing.T) {
		// The timezone of the crontab is used even if the internal clock returns UTC.
		ct, err := Parse("TZ=Asia/Tokyo 0 0 9 * * *")
		tester.AssertEqual(t, nil, err)
		ct.WithTimeFunc(func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) })
		tester.AssertEqual(t, "2026-01-02T00:00:00Z", ct.Next().Format(time.RFC3339))
	})
}

// TestCrontab_NextAfter_DSTYear calls NextAfter repeatedly over a year
// in locations with DST and checks the number of scheduled times.
// It also checks that the scheduled times are strictly increasing,
// which prevents [Cron.Start] from running jobs in a busy loop.
func TestCrontab_NextAfter_DSTYear(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		loc  string
		cron string
		want int
	}{
		// A daily job runs once a day, even on the day DST ends.
		// It does not run on the day DST starts if the time does not exist.
		{"America/New_York", "0 30 2 * * *", 364},
		{"America/New_York", "0 30 1 * * *", 365},
		{"America/Santiago", "0 0 0 * * *", 364},
		{"America/Santiago", "0 30 23 * * *", 365},
		{"Australia/Lord_Howe", "0 45 1 * * *", 365},
		{"Australia/Lord_Howe", "0 15 2 * * *", 364},
		// An hourly job runs once for each existing wall clock hour.
		// The day DST starts has 23 hours, and the repeated hour runs once.
		{"America/New_York", "0 0 * * * *", 365*24 - 1},
		{"UTC", "0 0 * * * *", 365 * 24},
	}
	for _, tc := range testCases {
		t.Run(tc.loc+" "+tc.cron, func(t *testing.T) {
			loc, err := time.LoadLocation(tc.loc)
			tester.AssertEqual(t, nil, err)
			ct, err := Parse("TZ=" + tc.loc + " " + tc.cron)
			tester.AssertEqual(t, nil, err)

			start := time.Date(2026, 1, 1, 0, 0, 0, 0, loc).Add(-time.Second)
			end := time.Date(2027, 1, 1, 0, 0, 0, 0, loc).Add(-time.Second)
			count := 0
			for cur := ct.NextAfter(start); !cur.After(end); count++ {
				next := ct.NextAfter(cur)
				if !tester.AssertEqual(t, true, next.After(cur)) {
					return // Avoid an infinite loop.
				}
				cur = next
			}
			tester.AssertEqual(t, tc.want, count)
		})
	}
}

func TestFirstFrom(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		targets uint64
		from    int
		last    int
		want    int
	}{
		"no targets":       {0, 0, 9, -1},
		"from is target":   {0b_00011, 0, 9, 0},
		"skip to next":     {0b_00101, 1, 9, 2},
		"last is target":   {0b_10000_00001, 1, 9, 9},
		"beyond last":      {0b_00001_00000_00001, 1, 9, -1},
		"negative from":    {0b_00001, -1, 9, 0},
		"from beyond last": {0b_00001, 10, 9, -1},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := firstFrom(tc.targets, tc.from, tc.last)
			tester.AssertEqual(t, tc.want, got)
		})
	}
}

func TestParse(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		exp string
		err error
		ct  *Crontab
	}{
		"case01": {
			"* * * * *", nil,
			&Crontab{
				second: 0b_00001,                                                                   // 0
				minute: 0b_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111, // 0-59
				hour:   0b_01111_11111_11111_11111_11111,                                           // 0-23
				day:    0b_00011_11111_11111_11111_11111_11111_11110,                               // 1-31
				month:  0b_00111_11111_11110,                                                       // 1-12
				week:   0b_00011_11111,                                                             // 0-6
			},
		},
		"case02": {
			"* * * * * *", nil,
			&Crontab{
				second: 0b_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111,
				minute: 0b_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111,
				hour:   0b_01111_11111_11111_11111_11111,
				day:    0b_00011_11111_11111_11111_11111_11111_11110,
				month:  0b_00111_11111_11110,
				week:   0b_00011_11111,
			},
		},
		"case03": {
			"TZ=UTC * * * * *", nil,
			&Crontab{
				second: 0b_00001,                                                                   // 0
				minute: 0b_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111, // 0-59
				hour:   0b_01111_11111_11111_11111_11111,                                           // 0-23
				day:    0b_00011_11111_11111_11111_11111_11111_11110,                               // 1-31
				month:  0b_00111_11111_11110,                                                       // 1-12
				week:   0b_00011_11111,                                                             // 0-6
			},
		},
		"case04": {
			"CRON_TZ=UTC * * * * *", nil,
			&Crontab{
				second: 0b_00001,                                                                   // 0
				minute: 0b_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111, // 0-59
				hour:   0b_01111_11111_11111_11111_11111,                                           // 0-23
				day:    0b_00011_11111_11111_11111_11111_11111_11110,                               // 1-31
				month:  0b_00111_11111_11110,                                                       // 1-12
				week:   0b_00011_11111,                                                             // 0-6
			},
		},
		"case05": {
			"TZ=UTC * * * * * *", nil,
			&Crontab{
				second: 0b_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111,
				minute: 0b_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111,
				hour:   0b_01111_11111_11111_11111_11111,
				day:    0b_00011_11111_11111_11111_11111_11111_11110,
				month:  0b_00111_11111_11110,
				week:   0b_00011_11111,
			},
		},
		"case06": {
			"CRON_TZ=UTC * * * * * *", nil,
			&Crontab{
				second: 0b_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111,
				minute: 0b_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111_11111,
				hour:   0b_01111_11111_11111_11111_11111,
				day:    0b_00011_11111_11111_11111_11111_11111_11110,
				month:  0b_00111_11111_11110,
				week:   0b_00011_11111,
			},
		},
		"case07": {
			"0 0 1 1 *", nil,
			&Crontab{
				second: 0b_00001,
				minute: 0b_00001,
				hour:   0b_00001,
				day:    0b_00010,
				month:  0b_00010,
				week:   0b_00011_11111,
			},
		},
		"case08": {
			"0 0 0 1 1 *", nil,
			&Crontab{
				second: 0b_00001,
				minute: 0b_00001,
				hour:   0b_00001,
				day:    0b_00010,
				month:  0b_00010,
				week:   0b_00011_11111,
			},
		},
		"invalid second": {
			"x * * * * *",
			&ParseError{What: "second"},
			nil,
		},
		"invalid minute": {
			"* x * * * *",
			&ParseError{What: "minute"},
			nil,
		},
		"invalid hour": {
			"* * x * * *",
			&ParseError{What: "hour"},
			nil,
		},
		"invalid day of month": {
			"* * * x * *",
			&ParseError{What: "day of month"},
			nil,
		},
		"invalid month": {
			"* * * * x *",
			&ParseError{What: "month"},
			nil,
		},
		"invalid day of week": {
			"* * * * * x",
			&ParseError{What: "day of week"},
			nil,
		},
		"invalid number of fields": {
			"* * * * * * *",
			&ParseError{What: "number of fields"},
			nil,
		},
		"invalid location": {
			"TZ=NotExists * * * * *",
			&ParseError{What: "timezone"},
			nil,
		},
		"unschedulable": {
			"* * 30 2 *", // Feb 30th
			&ParseError{What: "schedule (unschedulable)"},
			nil,
		},
		"empty cron": {
			"",
			&ParseError{What: "cron expression"},
			nil,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			ct, err := Parse(tc.exp)
			tester.AssertEqualErr(t, tc.err, err)
			if tc.err != nil {
				tester.AssertEqual(t, nil, ct)
				return
			}
			tester.AssertEqual(t, tc.ct.second, ct.second)
			tester.AssertEqual(t, tc.ct.minute, ct.minute)
			tester.AssertEqual(t, tc.ct.hour, ct.hour)
			tester.AssertEqual(t, tc.ct.day, ct.day)
			tester.AssertEqual(t, tc.ct.month, ct.month)
			tester.AssertEqual(t, tc.ct.week, ct.week)
		})
	}
}

// TestParse_Schedulable checks that only expressions
// without any existing date are rejected.
// Rare but existing dates must be accepted.
func TestParse_Schedulable(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	testCases := map[string]struct {
		exp  string
		want time.Time // Next scheduled time after start. Zero if unschedulable.
	}{
		"feb 29th":                   {"TZ=UTC 0 0 29 2 *", time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC)},
		"monday feb 29th":            {"TZ=UTC 0 0 29 2 MON", time.Date(2044, 2, 29, 0, 0, 0, 0, time.UTC)},
		"friday 13th":                {"TZ=UTC 0 0 13 * FRI", time.Date(2026, 2, 13, 0, 0, 0, 0, time.UTC)},
		"apr 30th":                   {"TZ=UTC 0 0 30 4 *", time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)},
		"31st in feb or mar":         {"TZ=UTC 0 0 31 2,3 *", time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC)},
		"30th or 31st in feb or apr": {"TZ=UTC 0 0 30,31 2,4 *", time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)},
		"feb 30th":                   {"TZ=UTC 0 0 30 2 *", time.Time{}},
		"feb 31st":                   {"TZ=UTC 0 0 31 2 *", time.Time{}},
		"apr 31st":                   {"TZ=UTC 0 0 31 4 *", time.Time{}},
		"31st in short months":       {"TZ=UTC 0 0 31 2,4,6,9,11 *", time.Time{}},
		"feb 30th on monday":         {"TZ=UTC 0 0 30 2 MON", time.Time{}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			ct, err := Parse(tc.exp)
			if tc.want.IsZero() {
				tester.AssertEqualErr(t, &ParseError{What: "schedule (unschedulable)"}, err)
				return
			}
			tester.AssertEqual(t, nil, err)
			tester.AssertEqual(t, tc.want.Format(time.RFC3339), ct.NextAfter(start).Format(time.RFC3339))
		})
	}
}

// TestParse_Timezone checks that the timezone name is kept as-is,
// including when it is combined with an alias.
// Timezone names are case-sensitive on Linux, e.g. "ASIA/TOKYO" is an unknown timezone.
// The location name is checked because "ASIA/TOKYO" can be loaded
// on case-insensitive file systems such as macOS.
func TestParse_Timezone(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		exp     string
		want    string // Equivalent expression without alias.
		locName string
	}{
		"plain":            {"TZ=Asia/Tokyo 0 0 * * *", "0 0 * * *", "Asia/Tokyo"},
		"alias":            {"TZ=Asia/Tokyo @daily", "0 0 * * *", "Asia/Tokyo"},
		"alias upper":      {"TZ=America/New_York @MONDAY", "0 0 * * 1", "America/New_York"},
		"cron_tz":          {"CRON_TZ=Europe/London 0 0 * * *", "0 0 * * *", "Europe/London"},
		"cron_tz alias":    {"CRON_TZ=Europe/London @hourly", "0 * * * *", "Europe/London"},
		"lowercase months": {"TZ=Asia/Tokyo 0 0 1 jan,jul mon-fri", "0 0 1 JAN,JUL MON-FRI", "Asia/Tokyo"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			ct, err := Parse(tc.exp)
			tester.AssertEqual(t, nil, err)
			tester.AssertEqual(t, tc.locName, ct.Now().Location().String())

			want, err := Parse("TZ=UTC " + tc.want)
			tester.AssertEqual(t, nil, err)
			tester.AssertEqual(t, want.second, ct.second)
			tester.AssertEqual(t, want.minute, ct.minute)
			tester.AssertEqual(t, want.hour, ct.hour)
			tester.AssertEqual(t, want.day, ct.day)
			tester.AssertEqual(t, want.month, ct.month)
			tester.AssertEqual(t, want.week, ct.week)
		})
	}
}

func TestParse_Alias(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		exp  string
		want string // Equivalent expression. Empty for an error.
		err  error
	}{
		"monthly":         {"@monthly", "0 0 1 * *", nil},
		"weekly":          {"@weekly", "0 0 * * 0", nil},
		"daily":           {"@daily", "0 0 * * *", nil},
		"hourly":          {"@hourly", "0 * * * *", nil},
		"sunday":          {"@sunday", "0 0 * * 0", nil},
		"monday":          {"@monday", "0 0 * * 1", nil},
		"tuesday":         {"@tuesday", "0 0 * * 2", nil},
		"wednesday":       {"@wednesday", "0 0 * * 3", nil},
		"thursday":        {"@thursday", "0 0 * * 4", nil},
		"friday":          {"@friday", "0 0 * * 5", nil},
		"saturday":        {"@saturday", "0 0 * * 6", nil},
		"uppercase":       {"@DAILY", "0 0 * * *", nil},
		"mixed case":      {"@Daily", "0 0 * * *", nil},
		"with timezone":   {"TZ=UTC @daily", "0 0 * * *", nil},
		"unknown alias":   {"@foo", "", &ParseError{What: "number of fields"}},
		"double at":       {"@@", "", &ParseError{What: "number of fields"}},
		"with a field":    {"@daily 5", "", &ParseError{What: "number of fields"}}, // An alias must be the whole expression.
		"after a field":   {"0 @daily", "", &ParseError{What: "number of fields"}},
		"in a field":      {"0 0 * * @monday", "", &ParseError{What: "day of week"}},
		"two aliases":     {"@daily @hourly", "", &ParseError{What: "number of fields"}},
		"without at mark": {"daily", "", &ParseError{What: "number of fields"}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			ct, err := Parse(tc.exp)
			tester.AssertEqualErr(t, tc.err, err)
			if tc.err != nil {
				return
			}
			want, err := Parse(tc.want)
			tester.AssertEqual(t, nil, err)
			tester.AssertEqual(t, want.second, ct.second)
			tester.AssertEqual(t, want.minute, ct.minute)
			tester.AssertEqual(t, want.hour, ct.hour)
			tester.AssertEqual(t, want.day, ct.day)
			tester.AssertEqual(t, want.month, ct.month)
			tester.AssertEqual(t, want.week, ct.week)
		})
	}
}

func TestNormalizeMonth(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		exp  string
		want string
	}{
		"case01": {"JAN,FEB,MAR,APR,MAY,JUN,JUL,AUG,SEP,OCT,NOV,DEC", "1,2,3,4,5,6,7,8,9,10,11,12"},
		"case02": {"jan,feb,mar,apr,may,jun,jul,aug,sep,oct,nov,dec", "1,2,3,4,5,6,7,8,9,10,11,12"},
		"case03": {"Jan,Feb,Mar,Apr,May,Jun,Jul,Aug,Sep,Oct,Nov,Dec", "1,2,3,4,5,6,7,8,9,10,11,12"},
		"case04": {"JAN-DEC", "1-12"},
		"case05": {"JANFEB", "JANFEB"},
		"case06": {"FOO", "FOO"},
		"case07": {"foo", "foo"},
		"case08": {"x", "x"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := normalizeMonth(tc.exp)
			tester.AssertEqual(t, tc.want, got)
		})
	}
}

func TestNormalizeWeek(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		exp  string
		want string
	}{
		"case01": {"SUN,MON,TUE,WED,THU,FRI,SAT", "0,1,2,3,4,5,6"},
		"case02": {"sun,mon,tue,wed,thu,fri,sat", "0,1,2,3,4,5,6"},
		"case03": {"Sun,Mon,Tue,Wed,Thu,Fri,Sat", "0,1,2,3,4,5,6"},
		"case04": {"SUN-SAT", "0-6"},
		"case05": {"SUNMON", "SUNMON"},
		"case06": {"FOO", "FOO"},
		"case07": {"foo", "foo"},
		"case08": {"x", "x"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := normalizeWeek(tc.exp)
			tester.AssertEqual(t, tc.want, got)
		})
	}
}

func TestParseValue(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		exp      string // args
		min, max int    // args
		cron     uint64 // want
		err      string // want
	}{
		"case01": {"*", -1, -1, 0, "require 0 <= min <= max"},
		"case02": {"*", -1, 1, 0, "require 0 <= min <= max"},
		"case03": {"*", 1, -1, 0, "require 0 <= min <= max"},
		"case04": {"*", 2, 1, 0, "require 0 <= min <= max"},
		"case05": {"*", 0, 9, 0b_11111_11111, ""},
		"case06": {"*", 3, 9, 0b_11111_11000, ""},
		"case07": {"5", 0, 9, 0b_00001_00000, ""},
		"case08": {"5", 3, 9, 0b_00001_00000, ""},
		"case09": {"5", 6, 9, 0, "value should be >=6: `5`"},
		"case10": {"5", 3, 4, 0, "value should be <=4: `5`"},
		"case11": {"5-7", 0, 9, 0b_00111_00000, ""},
		"case12": {"5-7", 5, 9, 0b_00111_00000, ""},
		"case13": {"5-7", 6, 9, 0, "range should be 6<=start<=end<=9: 5-7"},
		"case14": {"5-7", 0, 6, 0, "range should be 0<=start<=end<=6: 5-7"},
		"case15": {"*/2", 0, 9, 0b_01010_10101, ""},
		"case16": {"*/3", 0, 9, 0b_10010_01001, ""},
		"case17": {"1/3", 0, 9, 0b_00100_10010, ""},
		"case18": {"10/3", 0, 9, 0, "value should be <=9: `10`"}, // Out of range.
		"case19": {"1-6/2", 0, 9, 0b_00001_01010, ""},
		"case20": {"6-1/2", 0, 9, 0, "range should be 0<=start<=end<=9: 6-1"},
		"case21": {"x-6/2", 0, 9, 0, "not an integer: `x`"},
		"case22": {"1-x/2", 0, 9, 0, "not an integer: `x`"},
		"case23": {"1-5/x", 0, 9, 0, "not an integer: `x`"},
		"case24": {"1-5/0", 0, 9, 0, "step should be 1<=step<=10: `0`"},
		"case25": {"5/99", 0, 9, 0, "step should be 1<=step<=10: `99`"},
		"case26": {"5/1", 0, 9, 0b_11111_00000, ""},
		"case27": {"5/9", 0, 9, 0b_00001_00000, ""},
		"case28": {"5/10", 0, 9, 0b_00001_00000, ""},
		"case29": {"1,2,5", 0, 9, 0b_00001_00110, ""},
		"case2:": {"1,2,5,*", 0, 9, 0b_11111_11111, ""},
		"case2;": {"1,2,5-7", 0, 9, 0b_00111_00110, ""},
		"case2<": {"*/2,5-7", 0, 9, 0b_01111_10101, ""},
		"case2=": {"*/2,5-7,9", 0, 9, 0b_11111_10101, ""},
		"case2>": {"1/2/3", 0, 9, 0, "invalid expression: 1/2/3"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			cron, err := parseValue(tc.exp, tc.min, tc.max)
			tester.AssertEqual(t, tc.cron, cron)
			if err != nil {
				tester.AssertEqual(t, tc.err, err.Error())
			} else {
				tester.AssertEqual(t, "", tc.err)
			}
		})
	}
}

func TestParseRange(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		exp          string // args
		min, max     int    // args
		under, upper int    // want
		err          string // want
	}{
		"case01": {"*", -1, -1, 0, 0, "require 0 <= min <= max"},
		"case02": {"*", -1, 1, 0, 0, "require 0 <= min <= max"},
		"case03": {"*", 1, -1, 0, 0, "require 0 <= min <= max"},
		"case04": {"*", 2, 1, 0, 0, "require 0 <= min <= max"},
		"case05": {"*", 1, 2, 1, 2, ""},
		"case06": {"*", 1, 10, 1, 10, ""},
		"case07": {"**", 1, 10, 0, 0, "not an integer: `**`"}, // Invalid wildcard.
		"case08": {"5", 1, 10, 5, 5, ""},
		"case09": {"5", 5, 10, 5, 5, ""},
		"case10": {"5", 1, 5, 5, 5, ""},
		"case11": {"5", 8, 10, 0, 0, "value should be >=8: `5`"}, // Out of range.
		"case12": {"5x", 1, 10, 0, 0, "not an integer: `5x`"},    // Invalid number.
		"case13": {"x", 1, 10, 0, 0, "not an integer: `x`"},      // Not a number.
		"case14": {"2-8", 1, 10, 2, 8, ""},
		"case15": {"2-8", 1, 8, 2, 8, ""},  // Boundary value check.
		"case16": {"2-8", 2, 10, 2, 8, ""}, // Boundary value check.
		"case17": {"5-5", 1, 10, 5, 5, ""},
		"case18": {"2-8", 3, 10, 0, 0, "range should be 3<=start<=end<=10: 2-8"}, // Min out of range.
		"case19": {"2-8", 1, 5, 0, 0, "range should be 1<=start<=end<=5: 2-8"},   // Max out of range.
		"case20": {"8-2", 1, 10, 0, 0, "range should be 1<=start<=end<=10: 8-2"}, // Min>Max.
		"case21": {"2x-8", 1, 10, 0, 0, "not an integer: `2x`"},                  // Invalid range expression.
		"case22": {"2-5-8", 1, 10, 0, 0, "invalid expression: 2-5-8"},            // Invalid range expression.
		"case23": {"2-", 1, 10, 0, 0, "not an integer: ``"},                      // Invalid range expression.
		"case24": {"-8", 1, 10, 0, 0, "not an integer: ``"},                      // Invalid range expression.
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			under, upper, err := parseRange(tc.exp, tc.min, tc.max)
			tester.AssertEqual(t, tc.under, under)
			tester.AssertEqual(t, tc.upper, upper)
			if err != nil {
				tester.AssertEqual(t, tc.err, err.Error())
			} else {
				tester.AssertEqual(t, "", tc.err)
			}
		})
	}
}
