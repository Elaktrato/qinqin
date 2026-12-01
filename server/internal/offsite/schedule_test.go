package offsite

import (
	"testing"
	"time"
)

func TestScheduleNext(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip("no tzdata")
	}
	utc := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	cases := []struct {
		name  string
		s     Schedule
		after string
		want  string
	}{
		{"daily later today", Schedule{Frequency: Daily, Minute: 3*60 + 15, Location: time.UTC}, "2026-12-01T01:00:00Z", "2026-12-01T03:15:00Z"},
		{"daily exactly at is not after", Schedule{Frequency: Daily, Minute: 3*60 + 15, Location: time.UTC}, "2026-12-01T03:15:00Z", "2026-12-02T03:15:00Z"},
		{"daily tomorrow", Schedule{Frequency: Daily, Minute: 3*60 + 15, Location: time.UTC}, "2026-12-01T05:00:00Z", "2026-12-02T03:15:00Z"},
		{"weekly next monday", Schedule{Frequency: Weekly, Weekday: time.Monday, Minute: 60, Location: time.UTC}, "2026-12-01T00:00:00Z", "2026-12-07T01:00:00Z"},
		{"weekly same day later", Schedule{Frequency: Weekly, Weekday: time.Tuesday, Minute: 60, Location: time.UTC}, "2026-12-01T00:00:00Z", "2026-12-01T01:00:00Z"},
		{"time zone", Schedule{Frequency: Daily, Minute: 3 * 60, Location: berlin}, "2026-12-01T00:00:00Z", "2026-12-01T02:00:00Z"},
		{"summer time", Schedule{Frequency: Daily, Minute: 3 * 60, Location: berlin}, "2026-07-01T00:00:00Z", "2026-07-01T01:00:00Z"},
		// 02:30 does not exist on 2027-03-28 in Berlin: Go normalises it forward to 03:30 CEST.
		{"spring gap", Schedule{Frequency: Daily, Minute: 2*60 + 30, Location: berlin}, "2027-03-27T02:00:00Z", "2027-03-28T01:30:00Z"},
	}
	for _, c := range cases {
		if got := c.s.Next(utc(c.after)); !got.Equal(utc(c.want)) {
			t.Errorf("%s: Next = %s, want %s", c.name, got.UTC().Format(time.RFC3339), c.want)
		}
	}
}

func TestParseSchedule(t *testing.T) {
	s, err := ParseSchedule("weekly", 3, "04:30", "Europe/Berlin")
	if err != nil || s.Frequency != Weekly || s.Weekday != time.Wednesday || s.Minute != 270 || s.Location.String() != "Europe/Berlin" {
		t.Fatalf("ParseSchedule = %+v, %v", s, err)
	}
	for _, bad := range [][4]any{
		{"hourly", 0, "04:30", "UTC"}, {"daily", 0, "24:00", "UTC"}, {"daily", 0, "4:30", "UTC"}, {"daily", 0, "04:60", "UTC"},
		{"weekly", 7, "04:30", "UTC"}, {"daily", 0, "04:30", "Mars/Olympus"}, {"daily", 0, "04:30", ""}, {"daily", 0, "04:30", "Local"},
	} {
		if _, err := ParseSchedule(bad[0].(string), bad[1].(int), bad[2].(string), bad[3].(string)); err == nil {
			t.Errorf("ParseSchedule(%v) accepted", bad)
		}
	}
}
