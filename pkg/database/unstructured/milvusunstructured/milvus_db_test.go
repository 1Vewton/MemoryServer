package milvusunstructured

import (
	"testing"

	"github.com/1Vewton/MemoryServer/pkg/database/unstructured"
)

// TestInterfaceImplement tests whether the milvus db implements interface
func TestInterfaceImplement(t *testing.T) {
	t.Parallel()
	var testDB any = NewMilvusDB(
		"",
	)
	_, ok := testDB.(unstructured.UnstructuredDB)
	if !ok {
		t.Fatal(
			"cannot implement unstrctured database interface",
		)
	}
}
