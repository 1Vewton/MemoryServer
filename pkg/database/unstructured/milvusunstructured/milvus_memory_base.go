package milvusunstructured

import (
	"context"

	"github.com/1Vewton/MemoryServer/internal/operations"
	"github.com/1Vewton/MemoryServer/pkg/memory"
	"github.com/milvus-io/milvus/client/v3/entity"
	"github.com/milvus-io/milvus/client/v3/index"
	"github.com/milvus-io/milvus/client/v3/milvusclient"
)

// MilvusMemoryBase defines the database for storing mivlus memory
type MilvusMemoryBase struct {
	client         *milvusclient.Client
	collectionName string
}

// CreateMemoryBaseSchema creates schema for memory base
func CreateMemoryBaseSchema(
	collectionName string,
) (string, *entity.Schema, []milvusclient.CreateIndexOption) {
	primaryField := "memory_id"
	function := entity.NewFunction().
		WithName("text_bm25_emb").
		WithInputFields("content").
		WithOutputFields("text_sparse").
		WithType(entity.FunctionTypeBM25)
	schema := entity.NewSchema().WithField(
		entity.NewField().
			WithName(primaryField).
			WithDataType(entity.FieldTypeVarChar).
			WithMaxLength(1024),
	).WithField(
		entity.NewField().
			WithName("group_id").
			WithDataType(entity.FieldTypeVarChar).
			WithMaxLength(1024),
	).WithField(
		entity.NewField().
			WithName("time").
			WithDataType(entity.FieldTypeInt64),
	).WithField(
		entity.NewField().
			WithName("shared").
			WithDataType(entity.FieldTypeBool),
	).WithField(
		entity.NewField().
			WithName("content").
			WithDataType(entity.FieldTypeVarChar).
			WithMaxLength(3096),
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
	return primaryField, schema, indexOptions
}

// NewMilvusMemoryBase creates new milvus memory database
func NewMilvusMemoryBase(
	ctx context.Context,
	client *milvusclient.Client,
) (*MilvusMemoryBase, error) {
	collectionName := "memory_collection"
	collections, err := client.ListCollections(
		ctx,
		milvusclient.NewListCollectionOption(),
	)
	if err != nil {
		return nil, err
	}
	collectionExists := operations.InSlice(
		collectionName,
		collections,
		operations.GetStringSameFunc(),
	)
	if !collectionExists {
		_, schema, _ := CreateMemoryBaseSchema(
			collectionName,
		)
		err := client.CreateCollection(
			ctx,
			milvusclient.NewCreateCollectionOption(
				collectionName,
				schema,
			),
		)
		if err != nil {
			return nil, err
		}
	}
	return &MilvusMemoryBase{
		client:         client,
		collectionName: collectionName,
	}, nil
}

// NewMessage inserts a single message to the memory
func (memoryBase *MilvusMemoryBase) NewMessage(
	ctx context.Context,
	msg *memory.MessageMemory,
) error {
	return nil
}
