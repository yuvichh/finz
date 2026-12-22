package clock

import "time"

const Timezone = "Asia/Kolkata"

func Location() *time.Location {
	loc, err := time.LoadLocation(Timezone)
	if err != nil {
		return time.FixedZone("IST", 5*3600+30*60)
	}
	return loc
}

func Now() time.Time {
	return time.Now().In(Location())
}

func Today() time.Time {
	n := Now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, Location())
}

func Date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, Location())
}

func ParseDate(s string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", s, Location())
}

func FormatDate(t time.Time) string {
	return t.In(Location()).Format("2006-01-02")
}

func FormatMonth(t time.Time) string {
	return t.In(Location()).Format("2006-01")
}

func ParseMonth(s string) (time.Time, error) {
	return time.ParseInLocation("2006-01", s, Location())
}

func MonthStart(t time.Time) time.Time {
	t = t.In(Location())
	return Date(t.Year(), t.Month(), 1)
}

func MonthEnd(t time.Time) time.Time {
	start := MonthStart(t)
	return start.AddDate(0, 1, -1)
}

func ClampDay(year int, month time.Month, day int) time.Time {
	last := Date(year, month+1, 0).Day()
	if day > last {
		day = last
	}
	if day < 1 {
		day = 1
	}
	return Date(year, month, day)
}
