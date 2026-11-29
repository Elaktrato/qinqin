package pack

import "context"

type progressKey struct{}

// WithProgress returns ctx carrying fn, which an import calls with the
// units it has done of its total (the Yomitan import: banks read of the
// banks it reads), so a long import can show how far it is.
func WithProgress(ctx context.Context, fn func(done, total int)) context.Context {
	return context.WithValue(ctx, progressKey{}, fn)
}

// Progress reports done of total to ctx's WithProgress function, if any.
func Progress(ctx context.Context, done, total int) {
	if fn, ok := ctx.Value(progressKey{}).(func(done, total int)); ok && fn != nil {
		fn(done, total)
	}
}
