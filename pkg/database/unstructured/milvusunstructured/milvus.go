package milvusunstructured

import (
	"context"

	"github.com/1Vewton/MemoryServer/pkg/database/unstructured"
	"github.com/milvus-io/milvus/client/v3/milvusclient"
)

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

// Close closes the database
func (db *MilvusDB) Close(
	ctx context.Context,
) error {
	return db.client.Close(
		ctx,
	)
}
