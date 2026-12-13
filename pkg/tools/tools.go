package tools

import (
	"context"
)

// EmbedResult defines the result for embedding
type EmbedResult struct {
	Vector       []float32
	OriginalText string
}

// Embedder defines the tool for embedding
type Embedder interface {
	EmbedText(
		ctx context.Context,
		text string,
		dim int64,
	) (*EmbedResult, error)
	EmbedAll(
		ctx context.Context,
		texts []string,
		dim int64,
	) ([]*EmbedResult, error)
	UseModel(
		modelName string,
	) Embedder
}
