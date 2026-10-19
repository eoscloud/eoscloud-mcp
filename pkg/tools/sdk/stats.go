package sdk

import (
	"context"

	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
)

// StatsFetcher is satisfied by any resource client that exposes a Stats
// method returning usage statistics for a given resource ID.
type StatsFetcher interface {
	Stats(ctx context.Context, id *string) (*commonmodel.Statistics, error)
}
