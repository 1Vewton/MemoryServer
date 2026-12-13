package embedders

import (
	"context"
	"errors"

	"github.com/1Vewton/MemoryServer/internal/operations"
	"github.com/1Vewton/MemoryServer/pkg/tools"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"golang.org/x/sync/errgroup"
)

// OpenAIEmbedder defines the embedder for embedding
type OpenAIEmbedder struct {
	client openai.Client
	model  string
}

// NewOpenAIEmbedder creates new openai embedder
func NewOpenAIEmbedder(
	apiKey string,
	baseURL string,
) *OpenAIEmbedder {
	return &OpenAIEmbedder{
		client: openai.NewClient(
			option.WithAPIKey(apiKey),
			option.WithBaseURL(baseURL),
		),
	}
}

// UseModel selects model for embedding
func (embedder *OpenAIEmbedder) UseModel(
	modelName string,
) *OpenAIEmbedder {
	embedder.model = modelName
	return embedder
}

// EmbedText embeds new text
func (embedder *OpenAIEmbedder) EmbedText(
	ctx context.Context,
	text string,
	dim int64,
) (*tools.EmbedResult, error) {
	embeddedResult, err := embedder.client.Embeddings.New(
		ctx,
		openai.EmbeddingNewParams{
			Input: openai.EmbeddingNewParamsInputUnion{
				OfString: openai.String(text),
			},
			Model:          embedder.model,
			Dimensions:     openai.Int(dim),
			EncodingFormat: openai.EmbeddingNewParamsEncodingFormatFloat,
		},
	)
	if err != nil {
		return nil, err
	}
	if len(embeddedResult.Data) < 1 {
		return nil, errors.New(
			"the data embedded is empty",
		)
	}
	f32Vector := operations.ConvertSlice(
		embeddedResult.Data[0].Embedding,
		func(a float64) float32 {
			return float32(a)
		},
	)
	result := &tools.EmbedResult{
		Vector:       f32Vector,
		OriginalText: text,
	}
	return result, nil
}

// EmbedAll embeds multiple texts
func (embedder *OpenAIEmbedder) EmbedAll(
	ctx context.Context,
	texts []string,
	dim int64,
) ([]*tools.EmbedResult, error) {
	resultChannel := make(chan *tools.EmbedResult)
	group, ctx := errgroup.WithContext(ctx)
	for _, text := range texts {
		tmpText := text
		group.Go(
			func() error {
				embeddedResult, err := embedder.EmbedText(
					ctx,
					tmpText,
					dim,
				)
				if err != nil {
					return err
				}
				resultChannel <- embeddedResult
				return nil
			},
		)
	}
	close(resultChannel)
	result := []*tools.EmbedResult{}
	for singleResult := range resultChannel {
		result = append(result, singleResult)
	}
	return result, nil
}
