package milvusunstructured

import (
	"fmt"
)

// RelationOperation defines the operation symbol for relationship
type RelationOperation string

const (
	// Eq defines the relationship equals
	Eq RelationOperation = "=="
	// Lesser defines the relationship less
	Lesser RelationOperation = "<"
	// Larger defines the relationship larger
	Larger RelationOperation = ">"
	// Neq defines the relationship unequal
	Neq RelationOperation = "!="
	// Leq defines the relationship less and equals
	Leq RelationOperation = "<="
	// Geq defines the relationship larger and equals
	Geq RelationOperation = ">="
)

// FilterSentence defines the sentence for filtering
type FilterSentence struct {
	Field        string
	Relationship RelationOperation
	Value        any
}

// NewFilterSentence creates new filtering sentence for filtering
func NewFilterSentence(
	field string,
	relationship RelationOperation,
	value any,
) *FilterSentence {
	return &FilterSentence{
		Field:        field,
		Relationship: relationship,
		Value:        value,
	}
}

// Generate generates the sentence for filtering
func (sentence *FilterSentence) Generate() string {
	if sentence == nil {
		return ""
	}
	var convertVal string = ""
	converted, ok := sentence.Value.(string)
	if ok {
		convertVal = fmt.Sprintf(
			"\"%s\"",
			converted,
		)
	} else {
		convertVal = fmt.Sprintf(
			"%v",
			sentence.Value,
		)
	}
	return fmt.Sprintf(
		"%s %s %s",
		sentence.Field,
		sentence.Relationship,
		convertVal,
	)
}
