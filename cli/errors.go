package cli

// isNotFound is a placeholder; netease163 API does not distinguish not-found
// from other errors at the HTTP level, so this always returns false.
func isNotFound(_ error) bool {
	return false
}
