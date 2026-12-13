package operations

// GetStringSameFunc gets the function for judging the string
func GetStringSameFunc() func(string, string) bool {
	return func(b string, a string) bool {
		return a == b
	}
}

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

// ConvertSlice converts type of elements in slice
func ConvertSlice[T any, O any](
	originalList []O,
	convertFunc func(O) T,
) []T {
	result := []T{}
	for _, originalData := range originalList {
		result = append(result, convertFunc(originalData))
	}
	return result
}
