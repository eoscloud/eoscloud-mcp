package sdk

import (
	"context"
	"net/url"

	commonmodel "go.eoscloud.io/go-eoscloud/eoscloud/common/model"
	"go.eoscloud.io/go-eoscloud/eoscloud/compute/model"
	"go.eoscloud.io/go-eoscloud/pkg/api"
)

// NetworkClient is the interface used by network.go tool handlers.
type NetworkClient interface {
	List(ctx context.Context, filter url.Values) (*api.Page[model.Network], error)
	Get(ctx context.Context, id string, filter url.Values) (*model.Network, error)
	Create(ctx context.Context, object *model.NetworkRequest) (*model.Network, error)
	Update(ctx context.Context, id string, object *model.PatchedNetworkRequest) (*model.Network, error)
	UpdatePartial(ctx context.Context, id string, object *model.PatchedNetworkRequest) (*model.Network, error)
	Delete(ctx context.Context, id string) error
	Actions(ctx context.Context, id string) (*commonmodel.ObjectOptionsResponse, error)
	Stats(ctx context.Context, id *string) (*commonmodel.Statistics, error)
}
