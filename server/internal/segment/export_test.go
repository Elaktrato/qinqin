package segment

// Unbatched is s segmenting without the up-front prefetch: every position
// reads the store on its own, the way Segment did before it.
func Unbatched(s Service) Service {
	s.unbatched = true
	return s
}
