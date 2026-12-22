package offsite

import (
	"errors"
	"regexp"
	"strconv"
	"time"
)

// Frequency of scheduled backups.
type Frequency string

// Backups run every day, or once a week on the schedule's weekday.
const (
	Daily  Frequency = "daily"
	Weekly Frequency = "weekly"
)

// Schedule is when scheduled backups run: every day, or on one weekday, at
// a minute of the day in a time zone.
type Schedule struct {
	Frequency Frequency
	Weekday   time.Weekday // Weekly only
	Minute    int          // 0..1439
	Location  *time.Location
}

// ErrSchedule means a schedule field is invalid.
var ErrSchedule = errors.New("offsite: invalid schedule")

var clock = regexp.MustCompile(`^([01]\d|2[0-3]):([0-5]\d)$`)

// ParseSchedule reads the stored or submitted fields: frequency "daily" or
// "weekly", weekday 0 (Sunday) to 6, time "HH:MM", an IANA time zone
// ("UTC" included; "Local" and "" are refused: the server's own zone is not
// something an admin can see).
func ParseSchedule(freq string, weekday int, at, zone string) (Schedule, error) {
	f := Frequency(freq)
	if f != Daily && f != Weekly {
		return Schedule{}, ErrSchedule
	}
	if weekday < 0 || weekday > 6 {
		return Schedule{}, ErrSchedule
	}
	m := clock.FindStringSubmatch(at)
	if m == nil {
		return Schedule{}, ErrSchedule
	}
	if zone == "" || zone == "Local" {
		return Schedule{}, ErrSchedule
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return Schedule{}, ErrSchedule
	}
	h, _ := strconv.Atoi(m[1])
	mi, _ := strconv.Atoi(m[2])
	return Schedule{Frequency: f, Weekday: time.Weekday(weekday), Minute: h*60 + mi, Location: loc}, nil
}

// Clock is the "HH:MM" of the schedule's minute.
func (s Schedule) Clock() string {
	return time.Date(2000, 1, 1, s.Minute/60, s.Minute%60, 0, 0, time.UTC).Format("15:04")
}

// Next is the first scheduled time strictly after t. A wall time that does
// not exist on a day (a daylight-saving gap) is normalised by time.Date.
func (s Schedule) Next(t time.Time) time.Time {
	loc := s.Location
	if loc == nil {
		loc = time.UTC
	}
	local := t.In(loc)
	for d := 0; d <= 8; d++ {
		day := time.Date(local.Year(), local.Month(), local.Day()+d, s.Minute/60, s.Minute%60, 0, 0, loc)
		if s.Frequency == Weekly && day.Weekday() != s.Weekday {
			continue
		}
		if day.After(t) {
			return day
		}
	}
	return t.Add(7 * 24 * time.Hour) // unreachable for a valid schedule
}
