package safety

import "slices"

// RegisterTestKind reserves and registers a content kind for this package's
// tests under a name no feature uses: the features' own kinds (rules.json
// "kinds") are registered in the same test binary, so a test must not borrow
// one of their names. undo unregisters it and drops the reservation again.
func RegisterTestKind(k ContentKind) (undo func()) {
	kindsMu.Lock()
	saved := reservedKinds
	reservedKinds = append(slices.Clone(reservedKinds), k.Name)
	kindsMu.Unlock()
	unregister := RegisterKind(k)
	return func() {
		unregister()
		kindsMu.Lock()
		reservedKinds = saved
		kindsMu.Unlock()
	}
}
