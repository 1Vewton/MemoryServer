package milvusunstructured

import (
	"context"
	"errors"
	"fmt"

	"github.com/1Vewton/MemoryServer/internal/operations"
	"github.com/1Vewton/MemoryServer/pkg/knowledge"
	"github.com/1Vewton/MemoryServer/pkg/tools"
	"github.com/milvus-io/milvus/client/v3/entity"
	"github.com/milvus-io/milvus/client/v3/index"
	"github.com/milvus-io/milvus/client/v3/milvusclient"
)

// GetKnowledgeBaseSchema gets the schema for knowledge base
func GetKnowledgeBaseSchema(
	collectionName string,
) (string, *entity.Schema, []milvusclient.CreateIndexOption) {
	function := entity.NewFunction().
		WithName("text_bm25_emb").
		WithInputFields("content").
		WithOutputFields("text_sparse").
		WithType(entity.FunctionTypeBM25)
	// defines schema
	schema := entity.NewSchema().WithField(
		// Knowledge id
		entity.NewField().
			WithName("knowledge_id").
			WithIsAutoID(false).
			WithDataType(entity.FieldTypeVarChar).
			WithIsPrimaryKey(true).
			WithMaxLength(1024),
	).WithField(
		// Content
		entity.NewField().
			WithName("content").
			WithDataType(entity.FieldTypeVarChar).
			WithMaxLength(3096),
	).WithField(
		// Source url
		entity.NewField().
			WithName("source_url").
			WithDataType(entity.FieldTypeVarChar).
			WithMaxLength(1024),
	).WithField(
		// Uploader id
		entity.NewField().
			WithName("uploader_id").
			WithDataType(entity.FieldTypeVarChar).
			WithMaxLength(1024),
	).WithField(
		// Knowledge field
		entity.NewField().
			WithName("base_id").
			WithDataType(entity.FieldTypeVarChar).
			WithMaxLength(1024),
	).WithField(
		// Sparce Vector
		entity.NewField().
			WithName("text_sparse").
			WithDataType(entity.FieldTypeSparseVector),
	).WithField(
		// Dense vector
		entity.NewField().
			WithName("text_dense").
			WithDataType(entity.FieldTypeFloatVector).
			WithDim(1024),
	).WithFunction(
		function,
	)
	// Create index options
	indexOptions := []milvusclient.CreateIndexOption{
		milvusclient.NewCreateIndexOption(
			collectionName,
			"text_dense",
			index.NewAutoIndex(
				index.MetricType(entity.IP),
			),
		),
		milvusclient.NewCreateIndexOption(
			collectionName,
			"text_sparse",
			index.NewSparseInvertedIndex(
				entity.BM25,
				0.2,
			),
		),
	}
	return "knowledge_id", schema, indexOptions
}

// InsertEntity inserts entity to the knowledge base
func InsertEntity(
	ctx context.Context,
	client *milvusclient.Client,
	partitionName string,
	columnName string,
	knowledgePieces []*knowledge.Piece,
	embedder tools.Embedder,
) error {
	if knowledgePieces == nil {
		return errors.New(
			"you cannot give a nil knowledge list",
		)
	}
	// Append datas
	knowledgeIDs := []string{}
	contents := []string{}
	sourceURLs := []string{}
	uploaderIDs := []string{}
	baseIDs := []string{}
	for i, piece := range knowledgePieces {
		if piece == nil {
			return fmt.Errorf(
				"there is a nil in position %d",
				i,
			)
		}
		knowledgeIDs = append(
			knowledgeIDs,
			piece.KnowledgeID,
		)
		contents = append(
			contents,
			piece.Content,
		)
		sourceURLs = append(
			sourceURLs,
			piece.SourceURL,
		)
		uploaderIDs = append(
			uploaderIDs,
			piece.Uploader,
		)
		baseIDs = append(
			baseIDs,
			piece.BaseID,
		)
	}
	// Embedd strings
	embedResults, err := embedder.EmbedAll(
		ctx,
		contents,
		1024,
	)
	if err != nil {
		return err
	}
	denseVectors := [][]float32{}
	for _, result := range embedResults {
		denseVectors = append(
			denseVectors,
			result.Vector,
		)
	}
	// Insert data
	_, err = client.Insert(
		ctx,
		milvusclient.NewColumnBasedInsertOption(columnName).
			WithPartition(partitionName).
			WithVarcharColumn(
				"knowledge_id",
				knowledgeIDs,
			).
			WithVarcharColumn(
				"content",
				contents,
			).
			WithVarcharColumn(
				"source_url",
				sourceURLs,
			).
			WithVarcharColumn(
				"uploader_id",
				uploaderIDs,
			).
			WithVarcharColumn(
				"base_id",
				baseIDs,
			).
			WithFloatVectorColumn(
				"text_dense",
				1024,
				denseVectors,
			),
	)
	return err
}

// MilvusKnowledgeBase defines the knowledge base for milvus
type MilvusKnowledgeBase struct {
	client         *milvusclient.Client
	collectionName string
}

// NewMilvusKnowledgeBase creates new milvus knowledgebase
func NewMilvusKnowledgeBase(
	ctx context.Context,
	client *milvusclient.Client,
) (*MilvusKnowledgeBase, error) {
	publicCollectionName := "knowledge_collection"
	collections, err := client.ListCollections(
		ctx,
		milvusclient.NewListCollectionOption(),
	)
	if err != nil {
		return nil, err
	}
	collectionExists := operations.InSlice(
		publicCollectionName,
		collections,
		operations.GetStringSameFunc(),
	)
	if !collectionExists {
		_, schema, indexOptions := GetKnowledgeBaseSchema(
			publicCollectionName,
		)
		err := client.CreateCollection(
			ctx,
			milvusclient.NewCreateCollectionOption(
				publicCollectionName,
				schema,
			).WithIndexOptions(
				indexOptions...,
			),
		)
		if err != nil {
			return nil, err
		}
	}
	return &MilvusKnowledgeBase{
		client:         client,
		collectionName: publicCollectionName,
	}, nil
}

// NewKnowledge creates new knowledge for milvus knowledge base
func (knowledgeBase *MilvusKnowledgeBase) NewKnowledge(
	ctx context.Context,
	knowledgePiece *knowledge.Piece,
	embedder tools.Embedder,
) error {
	pieces := []*knowledge.Piece{
		knowledgePiece,
	}
	err := InsertEntity(
		ctx,
		knowledgeBase.client,
		"public",
		"quick_setup",
		pieces,
		embedder,
	)
	return err
}

// NewBatchOfKnowledge creates new batch of knowledge
func (knowledgeBase *MilvusKnowledgeBase) NewMBatchOfKnowledge(
	ctx context.Context,
	knowledgeBatch []*knowledge.Piece,
	embedder tools.Embedder,
) error {
	err := InsertEntity(
		ctx,
		knowledgeBase.client,
		"public",
		"quick_setup",
		knowledgeBatch,
		embedder,
	)
	return err
}
