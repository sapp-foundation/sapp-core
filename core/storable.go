package core

import "context"

// Storable defines the interface for persistence and memory.
type Storable interface {
    // Save persists data into a specific collection/bucket.
    Save(ctx context.Context, collection string, data interface{}) error
    // Find retrieves data by a simple key or ID.
    Find(ctx context.Context, collection string, id string) (interface{}, error)
    // Search performs a vector or semantic search (for RAG).
    Search(ctx context.Context, collection string, query string, limit int) ([]interface{}, error)
}
