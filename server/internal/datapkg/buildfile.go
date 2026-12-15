package datapkg

import (
	"context"
	"os"
	"time"

	"qinqin/internal/periodic"
)

// buildHook runs before every package build (tests count builds and inject
// failures); a non-nil error fails the build.
var buildHook func(id string) error

// buildFile builds one package file. A panic in the build is the build's
// error, so the row records a failure (and seed reports it) instead of
// staying 'building' while the server runs on (#596).
func (r Registry) buildFile(ctx context.Context, spec Spec, revision int, now time.Time) (built Built, err error) {
	err = periodic.Call("packages: build "+spec.ID, nil, func() (err error) {
		built, err = r.buildFileUnsafe(ctx, spec, revision, now)
		return err
	})
	return built, err
}

func (r Registry) buildFileUnsafe(ctx context.Context, spec Spec, revision int, now time.Time) (Built, error) {
	if buildHook != nil {
		if err := buildHook(spec.ID); err != nil {
			return Built{}, err
		}
	}
	instance, err := InstanceID(ctx, r.DB)
	if err != nil {
		return Built{}, err
	}
	if err := os.MkdirAll(r.Dir, 0o755); err != nil {
		return Built{}, err
	}
	return Build(ctx, r.DB, spec, BuildMeta{InstanceID: instance, Revision: revision, Now: now, AudioDir: r.AudioDir}, r.Dir)
}
