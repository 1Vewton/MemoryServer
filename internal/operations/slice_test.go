package operations

import (
	"testing"
)

// TestInSlice tests the function that checks if an element is inside a slice
func TestInSlice(t *testing.T) {
	t.Parallel()
	testSlice1 := []string{
		"abc",
		"cdf",
		"efg",
	}
	testElement1 := "efg"
	elementExists1 := InSlice(
		testElement1,
		testSlice1,
		func(b string, a string) bool {
			return a == b
		},
	)
	if !elementExists1 {
		t.Fatalf(
			"expected element %s to exist",
			testElement1,
		)
	}
	testSlice2 := []string{
		"abc",
		"cdf",
		"efg",
	}
	testElement2 := "efgccc"
	elementExists2 := InSlice(
		testElement2,
		testSlice2,
		func(b string, a string) bool {
			return a == b
		},
	)
	if elementExists2 {
		t.Fatalf(
			"expected element %s not to exist",
			testElement2,
		)
	}
}
