package knowledge

import (
	"github.com/google/uuid"
)

// Piece defines single piece of knowledge for agent
type Piece struct {
	Content     string
	BaseID      string
	SourceURL   string
	Uploader    string
	KnowledgeID string
}

// NewKnowledgePiece creates new knowledge
func NewKnowledgePiece(
	content string,
	baseID string,
	sourceURL string,
	uploader string,
) *Piece {
	knowledgeID := uuid.NewString()
	return &Piece{
		Content:     content,
		BaseID:      baseID,
		SourceURL:   sourceURL,
		Uploader:    uploader,
		KnowledgeID: knowledgeID,
	}
}
