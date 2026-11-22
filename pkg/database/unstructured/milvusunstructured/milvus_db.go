package milvusunstructured

import (
	"context"

	"github.com/1Vewton/MemoryServer/internal/operations"
	"github.com/1Vewton/MemoryServer/pkg/database/unstructured"
	"github.com/milvus-io/milvus/client/v3/milvusclient"
)

const databaseName = "memory_base"

// MilvusDB defines the manager for milvus db
type MilvusDB struct {
	url    string
	client *milvusclient.Client
}

// NewMilvusDB creates new milvus db
func NewMilvusDB(
	url string,
) *MilvusDB {
	return &MilvusDB{
		url: url,
	}
}

// Connect connects to the database
func (db *MilvusDB) Connect(
	ctx context.Context,
	configs any,
) error {
	client, err := milvusclient.New(
		ctx,
		&milvusclient.ClientConfig{
			Address: db.url,
		},
	)
	if err != nil {
		return err
	}
	db.client = client
	databaseNames, err := client.ListDatabase(
		ctx,
		milvusclient.NewListDatabaseOption(),
	)
	if err != nil {
		return err
	}
	isDatabaseExists := operations.InSlice(
		databaseName,
		databaseNames,
		operations.GetStringSameFunc(),
	)
	if !isDatabaseExists {
		err := client.CreateDatabase(
			ctx,
			milvusclient.NewCreateDatabaseOption(
				databaseName,
			),
		)
		if err != nil {
			return err
		}
	}
	err = client.UseDatabase(
		ctx,
		milvusclient.NewUseDatabaseOption(
			databaseName,
		),
	)
	if err != nil {
		return err
	}
	return nil
}

// CreateKnowledgeDB creates knowledge base
func (db *MilvusDB) CreateKnowledgeDB(
	ctx context.Context,
) (unstructured.KnowledgeDB, error) {
	return NewMilvusKnowledgeBase(
		ctx,
		db.client,
	)
}

// CreateMemoryDB creates memory base
func (db *MilvusDB) CreateMemoryDB(
	ctx context.Context,
) (unstructured.MemoryDB, error) {
	return NewMilvusMemoryBase(
		ctx,
		db.client,
	)
}

// Close closes the database
func (db *MilvusDB) Close(
	ctx context.Context,
) error {
	return db.client.Close(
		ctx,
	)
}
