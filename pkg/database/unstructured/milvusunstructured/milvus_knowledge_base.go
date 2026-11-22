package milvusunstructured

import (
	"context"

	"github.com/1Vewton/MemoryServer/internal/operations"
	"github.com/1Vewton/MemoryServer/pkg/knowledge"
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

// MilvusKnowledgeBase defines the knowledge base for milvus
type MilvusKnowledgeBase struct {
	client               *milvusclient.Client
	databaseName         string
	publicCollectionName string
}

// NewMilvusKnowledgeBase creates new milvus knowledgebase
func NewMilvusKnowledgeBase(
	ctx context.Context,
	client *milvusclient.Client,
) (*MilvusKnowledgeBase, error) {
	databaseName := "knowledge_base"
	publicCollectionName := "public_collection"
	databaseNames, err := client.ListDatabase(
		ctx,
		milvusclient.NewListDatabaseOption(),
	)
	if err != nil {
		return nil, err
	}
	isDatabaseExists := operations.InSlice(
		databaseName,
		databaseNames,
		func(a string, b string) bool {
			return a == b
		},
	)
	if !isDatabaseExists {
		err := client.CreateDatabase(
			ctx,
			milvusclient.NewCreateDatabaseOption(
				databaseName,
			),
		)
		if err != nil {
			return nil, err
		}
	}
	err = client.UseDatabase(
		ctx,
		milvusclient.NewUseDatabaseOption(
			databaseName,
		),
	)
	if err != nil {
		return nil, err
	}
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
		func(a string, b string) bool {
			return a == b
		},
	)
	if !collectionExists {
		_, schema, indexOption := GetKnowledgeBaseSchema(
			publicCollectionName,
		)
		err := client.CreateCollection(
			ctx,
			milvusclient.NewCreateCollectionOption(
				publicCollectionName,
				schema,
			).WithIndexOptions(
				indexOption...,
			),
		)
		if err != nil {
			return nil, err
		}
	}
	return &MilvusKnowledgeBase{
		client:               client,
		databaseName:         databaseName,
		publicCollectionName: publicCollectionName,
	}, nil
}

// NewKnowledge creates new knowledge for milvus knowledge base
func (knowledgeBase *MilvusKnowledgeBase) NewKnowledge(
	ctx context.Context,
	msg *knowledge.Piece,
) error {
	return nil
}
