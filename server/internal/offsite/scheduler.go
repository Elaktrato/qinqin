package offsite

import (
	"context"
	"errors"
	"time"

	"qinqin/internal/periodic"
)

// NextRun is when the next scheduled backup is due: the first scheduled
// time after the later of the last scheduled start and the last settings
// change. nil when scheduled backups are off or cannot run (no key).
func (r *Runner) NextRun(ctx context.Context) (*time.Time, error) {
	s, err := r.Store.Load(ctx)
	if err != nil || !s.Enabled || s.Key == nil {
		return nil, err
	}
	sched, err := s.Schedule()
	if err != nil {
		return nil, nil
	}
	base, err := r.Store.lastScheduledStart(ctx)
	if err != nil {
		return nil, err
	}
	if u, err := time.Parse(time.RFC3339, s.UpdatedAt); err == nil && u.After(base) {
		base = u
	}
	next := sched.Next(base)
	return &next, nil
}

// Tick starts the scheduled backup when it is due and runs it to the end.
// A job already running (a manual run, a restore test, a server backup
// download) defers it to a later tick.
func (r *Runner) Tick(ctx context.Context) {
	next, err := r.NextRun(ctx)
	if err != nil {
		r.logf("off-site backup: schedule: %v", err)
		return
	}
	if next == nil || r.now().Before(*next) {
		return
	}
	job, err := r.Begin(ctx, KindBackup, TriggerSchedule, 0)
	if errors.Is(err, ErrRunning) || err != nil {
		return
	}
	_ = job.Backup(ctx) // the run log holds the outcome
}

// Run checks the schedule every interval until ctx ends.
func (r *Runner) Run(ctx context.Context, every time.Duration) {
	if every <= 0 {
		every = time.Minute
	}
	periodic.Job{Name: "off-site backup schedule", Every: every, Delay: true, Logf: r.logf, Pass: r.Tick}.Run(ctx)
}
