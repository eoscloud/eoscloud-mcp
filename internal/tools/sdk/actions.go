package sdk

import (
	"context"

	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
)

// ActionsFetcher is satisfied by any resource client that exposes an Actions
// method returning the available server-side actions for a given resource ID.
type ActionsFetcher interface {
	Actions(ctx context.Context, id string) (*commonmodel.ObjectOptionsResponse, error)
}
