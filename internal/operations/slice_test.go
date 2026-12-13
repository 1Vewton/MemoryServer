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
		GetStringSameFunc(),
	)
	if elementExists2 {
		t.Fatalf(
			"expected element %s not to exist",
			testElement2,
		)
	}
}

// TestSliceConvertion tests the converting of slices
func TestSliceConvertion(t *testing.T) {
	t.Parallel()
	data := []int{1, 1, 4, 5, 1, 4}
	expectedData := []float64{1.0, 1.0, 4.0, 5.0, 1.0, 4.0}
	convertedData := ConvertSlice(
		data,
		func(a int) float64 {
			return float64(a)
		},
	)
	if len(convertedData) != len(expectedData) {
		t.Fatalf(
			"expected length of the data to be %d, got %d",
			len(expectedData),
			len(convertedData),
		)
	}
	for i, singleElement := range convertedData {
		if expectedData[i] != singleElement {
			t.Fatalf(
				"on part %d, the data %f is different to expected data %f",
				i,
				singleElement,
				expectedData[i],
			)
		}
	}
}
