package operations

// InSlice checks if certain element is inside a slice
func InSlice[T any](
	element T,
	slice []T,
	sameFunc func(T, T) bool,
) bool {
	for _, data := range slice {
		if sameFunc(element, data) {
			return true
		}
	}
	return false
}
