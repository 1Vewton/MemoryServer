package unstructured

import (
	"context"

	"github.com/1Vewton/MemoryServer/pkg/knowledge"
	"github.com/1Vewton/MemoryServer/pkg/memory"
	"github.com/1Vewton/MemoryServer/pkg/tools"
)

// UnstructuredDB defines the connection for unstructured db
type UnstructuredDB interface {
	Connect(
		ctx context.Context,
		configs any,
	) error
	CreateMemoryDB(
		ctx context.Context,
	) (MemoryDB, error)
	CreateKnowledgeDB(
		ctx context.Context,
	) (KnowledgeDB, error)
	Close(
		ctx context.Context,
	) error
}

// MemoryDB defines the interface of database for storing unstructured message memory
type MemoryDB interface {
	NewMessage(
		ctx context.Context,
		msg *memory.MessageMemory,
	) error
}

// KnowledgeDB defines the interface of database for storing knowledge
type KnowledgeDB interface {
	NewKnowledge(
		ctx context.Context,
		knowledgePiece *knowledge.Piece,
		embedder tools.Embedder,
	) error
	NewMBatchOfKnowledge(
		ctx context.Context,
		knowledgeBatch []*knowledge.Piece,
		embedder tools.Embedder,
	) error
}
