package milvusunstructured

import (
	"testing"
)

// TestSimpleSentence tests simple searching sentence generation
func TestSimpleSentence(t *testing.T) {
	t.Parallel()
	expectedSentence1 := "status == \"active\""
	sentence1 := NewFilterSentence(
		"status",
		Eq,
		"active",
	)
	generatedSentence1 := sentence1.Generate()
	if generatedSentence1 != expectedSentence1 {
		t.Fatalf(
			"expected %s, got %s",
			expectedSentence1,
			generatedSentence1,
		)
	}
	expectedSentence2 := "age > 30"
	sentence2 := NewFilterSentence(
		"age",
		Larger,
		30,
	)
	generatedSentence2 := sentence2.Generate()
	if generatedSentence2 != expectedSentence2 {
		t.Fatalf(
			"expected %s, got %s",
			expectedSentence2,
			generatedSentence2,
		)
	}
}
