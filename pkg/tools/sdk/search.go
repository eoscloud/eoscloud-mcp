package sdk

import (
	"context"

	"go.eoscloud.io/go-eoscloud/eoscloud/search"
)

// SearchClient is the interface used by search tool handlers.
type SearchClient interface {
	Search(ctx context.Context, query *search.Query) (*search.Response, error)
}
