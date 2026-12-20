package requester

import (
	"context"
)

// WikiTextResponse defines the response for wiki text
type WikiTextResponse struct {
	Content string
}

// WikiReferencesResponse defines the response for wiki references
type WikiReferencesResponse struct {
	References []string
}

// MediaWikiRequester defines the requester to media wiki
type MediaWikiRequester interface {
	GetWikiTexts(
		ctx context.Context,
		topic string,
	) (*WikiTextResponse, error)
}
